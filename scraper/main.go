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
	"syscall"
	"time"
)

type Config struct {
	API                          string
	Codex                        Codex
	Geocoder                     string
	BatchSize                    int
	MaxCalls, MaxTokens, Retries int
	Lineups                      bool
	Timeout                      time.Duration
	MinConfidence                float64
	Months                       int
	RecheckAll                   bool
	JSON                         bool
	Today                        string
	Submit                       bool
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
	fs.StringVar(&cfg.Geocoder, "geocoder", defaultGeocoder, "French geocoder base URL")
	fs.StringVar(&cfg.Codex.Binary, "codex", envOr("CODEX_BIN", "codex"), "Codex binary")
	fs.StringVar(&cfg.Codex.Model, "model", envOr("CODEX_MODEL", ""), "Codex model")
	fs.IntVar(&cfg.MaxCalls, "max-calls", 60, "maximum Codex invocations including retries")
	fs.IntVar(&cfg.MaxTokens, "max-tokens", 3000000, "stop launching jobs after this many reported input and output tokens")
	fs.IntVar(&cfg.Retries, "retries", 1, "additional attempts for failed research and lookups")
	fs.BoolVar(&cfg.Lineups, "lineups", false, "research confirmed breweries for upcoming editions")
	fs.IntVar(&cfg.BatchSize, "batch", 4, "known festivals per Codex run")
	fs.DurationVar(&cfg.Timeout, "timeout", 20*time.Minute, "time limit per Codex run")
	fs.Float64Var(&cfg.MinConfidence, "min-confidence", 0.6, "reject festivals below this confidence")
	fs.IntVar(&cfg.Months, "months", 15, "how many months ahead to look")
	fs.BoolVar(&cfg.RecheckAll, "recheck-all", false, "also recheck festivals whose dates are still upcoming")
	fs.BoolVar(&cfg.JSON, "json", false, "print the report as JSON")
	fs.StringVar(&cfg.Today, "today", "", "override today's date (YYYY-MM-DD)")
	fs.BoolVar(&cfg.Submit, "submit", false, "send new festivals and updates to the review queue (needs SCRAPER_TOKEN)")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	if cfg.BatchSize < 1 || cfg.MaxCalls < 1 || cfg.MaxTokens < 1 || cfg.Retries < 0 || cfg.Retries > 5 || !(cfg.MinConfidence >= 0 && cfg.MinConfidence <= 1) || cfg.Months < 1 || cfg.Timeout <= 0 {
		return cfg, fmt.Errorf("positive limits, 0–5 retries and confidence between 0 and 1 required")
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

func run(ctx context.Context, args []string, stdout, stderr io.Writer, runner func(Codex) Runner) int {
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
	research := runner(cfg.Codex)
	if cli, ok := research.(Codex); ok {
		if err := cli.checkLogin(ctx); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	pipeline := Pipeline{
		Runner:    research,
		Geocoder:  &Geocoder{Client: client, BaseURL: cfg.Geocoder, MinScore: 0.5},
		Limits:    Limits{Today: day, Horizon: day.AddDate(0, cfg.Months, 0), MinConfidence: cfg.MinConfidence},
		BatchSize: cfg.BatchSize,
		MaxCalls:  cfg.MaxCalls, MaxTokens: cfg.MaxTokens, Retries: cfg.Retries, Lineups: cfg.Lineups,
		JobTimeout: cfg.Timeout,
		RecheckAll: cfg.RecheckAll,
	}
	report := pipeline.Run(ctx, existing)

	if cfg.Submit {
		proposals := append(append([]Proposal{}, report.New...), report.Updates...)
		proposals = append(proposals, report.Attendance...)
		submitted, err := submit(ctx, client, cfg.API, os.Getenv("SCRAPER_TOKEN"), proposals)
		report.Submitted = &submitted
		if err != nil {
			report.Errors = append(report.Errors, err.Error())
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
	if len(report.Errors) > 0 {
		return 1
	}
	return 0
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr, func(c Codex) Runner { return c }))
}
