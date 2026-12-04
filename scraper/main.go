package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"
	_ "time/tzdata"
)

type Config struct {
	API           string
	Claude        Claude
	Geocoder      string
	BatchSize     int
	Parallel      int
	Timeout       time.Duration
	MinConfidence float64
	Months        int
	RecheckAll    bool
	JSON          bool
	Today         string
	Submit        bool
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func parseFlags(args []string, stderr io.Writer) (Config, error) {
	var cfg Config
	fs := flag.NewFlagSet("scraper", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&cfg.API, "api", envOr("BEER_API_URL", "https://api.festival-biere.fr"), "festival API base URL")
	fs.StringVar(&cfg.Claude.Binary, "claude", envOr("CLAUDE_BIN", "claude"), "Claude Code binary")
	fs.StringVar(&cfg.Claude.Model, "model", envOr("CLAUDE_MODEL", "sonnet"), "Claude model")
	fs.Float64Var(&cfg.Claude.Budget, "budget", 0, "maximum USD per Claude run, 0 for no limit")
	fs.StringVar(&cfg.Geocoder, "geocoder", defaultGeocoder, "French geocoder base URL")
	fs.IntVar(&cfg.BatchSize, "batch", 4, "known festivals per Claude run")
	fs.IntVar(&cfg.Parallel, "parallel", 3, "Claude runs at the same time")
	fs.DurationVar(&cfg.Timeout, "timeout", 20*time.Minute, "time limit per Claude run")
	fs.Float64Var(&cfg.MinConfidence, "min-confidence", 0.6, "reject festivals below this confidence")
	fs.IntVar(&cfg.Months, "months", 15, "how many months ahead to look")
	fs.BoolVar(&cfg.RecheckAll, "recheck-all", false, "also recheck festivals whose dates are still upcoming")
	fs.BoolVar(&cfg.JSON, "json", false, "print the report as JSON")
	fs.StringVar(&cfg.Today, "today", "", "override today's date (YYYY-MM-DD)")
	fs.BoolVar(&cfg.Submit, "submit", false, "send new festivals and updates to the review queue (needs SCRAPER_TOKEN)")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	if cfg.BatchSize < 1 || cfg.Parallel < 1 || cfg.Months < 1 || cfg.Timeout <= 0 {
		return cfg, fmt.Errorf("batch, parallel, months and timeout must be positive")
	}
	return cfg, nil
}

func today(override string) (time.Time, error) {
	if override != "" {
		return time.Parse(dateLayout, override)
	}
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		return time.Time{}, err
	}
	now := time.Now().In(paris)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC), nil
}

func fetchExisting(ctx context.Context, client *http.Client, base string) ([]Existing, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(base, "/")+"/api/festivals", nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("festival API: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("festival API returned %s", resp.Status)
	}
	var festivals []Existing
	if err := json.NewDecoder(io.LimitReader(resp.Body, 10<<20)).Decode(&festivals); err != nil {
		return nil, fmt.Errorf("festival API returned invalid JSON: %w", err)
	}
	return festivals, nil
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer, runner func(Claude) Runner) int {
	cfg, err := parseFlags(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	day, err := today(cfg.Today)
	if err != nil {
		fmt.Fprintln(stderr, "invalid date:", err)
		return 2
	}
	client := &http.Client{Timeout: 30 * time.Second}
	existing, err := fetchExisting(ctx, client, cfg.API)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	pipeline := Pipeline{
		Runner:     runner(cfg.Claude),
		Geocoder:   &Geocoder{Client: client, BaseURL: cfg.Geocoder, MinScore: 0.5},
		Limits:     Limits{Today: day, Horizon: day.AddDate(0, cfg.Months, 0), MinConfidence: cfg.MinConfidence},
		BatchSize:  cfg.BatchSize,
		Parallel:   cfg.Parallel,
		JobTimeout: cfg.Timeout,
		RecheckAll: cfg.RecheckAll,
	}
	report := pipeline.Run(ctx, existing)
	submitFailed := false
	if cfg.Submit {
		proposals := append(append([]Proposal{}, report.New...), report.Updates...)
		submitted, err := submit(ctx, client, cfg.API, os.Getenv("SCRAPER_TOKEN"), proposals)
		report.Submitted = &submitted
		if err != nil {
			report.Errors = append(report.Errors, err.Error())
			submitFailed = true
		}
	}
	if cfg.JSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		encoder.SetEscapeHTML(false)
		encoder.Encode(report)
	} else {
		printReport(stdout, report)
	}
	if submitFailed || len(report.Errors) >= report.Jobs {
		return 1
	}
	return 0
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr, func(c Claude) Runner { return c }))
}
