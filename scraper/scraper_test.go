package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		panic(err)
	}
	return t
}

func id(n int64) *int64 { return &n }

var known = []Existing{
	{ID: 3, Name: "Chalon Festi Bière", StartDate: day("2025-09-08"), EndDate: day("2025-09-09"), City: "Chalon-sur-Saône", Website: "https://www.facebook.com/chalonfestibiere/?locale=fr_FR"},
	{ID: 4, Name: "Gambrinus Fest", StartDate: day("2025-11-22"), EndDate: day("2025-11-23"), City: "Béthune", Website: "https://www.bethune.fr/gambrinus"},
	{ID: 5, Name: "Lille Beer Fest", StartDate: day("2027-03-01"), EndDate: day("2027-03-02"), City: "Lille", Website: "https://lillebeerfest.fr"},
}

func candidate(overrides func(*Candidate)) Candidate {
	c := Candidate{
		Name:        "Brest Bière Fest",
		Description: "Festival de bières artisanales",
		StartDate:   "2027-05-08",
		EndDate:     "2027-05-09",
		City:        "Brest",
		Website:     "https://brestbierefest.fr",
		SourceURL:   "https://brestbierefest.fr/2027",
		Confidence:  0.9,
	}
	if overrides != nil {
		overrides(&c)
	}
	return c
}

func codexOutput(t *testing.T, candidates []Candidate) []byte {
	t.Helper()
	data, _ := json.Marshal(map[string]any{"festivals": append([]Candidate{}, candidates...)})
	var out bytes.Buffer
	out.WriteString(`{"type":"item.completed","item":{"type":"web_search"}}`)
	json.NewEncoder(&out).Encode(map[string]any{"type": "item.completed", "item": map[string]string{"type": "agent_message", "text": string(data)}})
	out.WriteString(`{"type":"turn.completed","usage":{"input_tokens":8,"output_tokens":2}}`)
	return out.Bytes()
}

type fakeRunner struct {
	mu      sync.Mutex
	prompts []string
	answer  func(prompt string) ([]byte, error)
}

func (f *fakeRunner) Run(ctx context.Context, prompt string) ([]byte, error) {
	f.mu.Lock()
	f.prompts = append(f.prompts, prompt)
	f.mu.Unlock()
	return f.answer(prompt)
}

func geocoderServer(t *testing.T) (*httptest.Server, *int) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		places := map[string]string{
			"Brest":            `{"features":[{"geometry":{"coordinates":[-4.49,48.4]},"properties":{"name":"Brest","context":"29, Finistère, Bretagne","score":0.95}}]}`,
			"Chalon-sur-Saône": `{"features":[{"geometry":{"coordinates":[4.85,46.78]},"properties":{"name":"Chalon-sur-Saône","context":"71, Saône-et-Loire, Bourgogne-Franche-Comté","score":0.96}}]}`,
			"Lille":            `{"features":[{"geometry":{"coordinates":[3.06,50.63]},"properties":{"name":"Lille","context":"59, Nord, Hauts-de-France","score":0.97}}]}`,
			"Brussels":         `{"features":[{"geometry":{"coordinates":[1,1]},"properties":{"name":"Bruxelles","context":"","score":0.2}}]}`,
		}
		body, ok := places[r.URL.Query().Get("q")]
		if !ok {
			body = `{"features":[]}`
		}
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server, &calls
}

func testPipeline(t *testing.T, runner Runner) Pipeline {
	server, _ := geocoderServer(t)
	return Pipeline{
		Runner:     runner,
		Geocoder:   &Geocoder{Client: server.Client(), BaseURL: server.URL, MinScore: 0.5},
		Limits:     Limits{Today: day("2026-12-04"), Horizon: day("2028-03-04"), MinConfidence: 0.6},
		BatchSize:  1,
		JobTimeout: time.Minute,
	}
}

func TestNormalizeFoldsAccentsYearsAndEditions(t *testing.T) {
	cases := map[string]string{
		"Chalon Festi Bière 2027":          "chalon festi biere",
		"  Fête de la Bière — 12e édition": "fete de la biere",
		"Œnologie & Brassage":              "oenologie brassage",
	}
	for input, want := range cases {
		if got := normalize(input); got != want {
			t.Errorf("normalize(%q) = %q, want %q", input, got, want)
		}
	}
	if canonicalURL("https://WWW.Example.fr/Fest/?x=1") != "example.fr/fest" || canonicalURL("not a url") != "" {
		t.Error("canonicalURL did not canonicalise")
	}
}

func TestSeriesMatching(t *testing.T) {
	if !sameSeries(known[1], "GAMBRINUS FEST 2026", "Béthune", "") || !sameSeries(known[1], "Gambrinus", "Bethune", "http://bethune.fr/gambrinus/") {
		t.Fatal("same series missed")
	}
	if sameSeries(known[1], "Different", "Bethune", "") {
		t.Fatal("city alone is insufficient")
	}
}

func TestValidateRejectsUnsafeCandidates(t *testing.T) {
	limits := Limits{Today: day("2026-12-04"), Horizon: day("2028-03-04"), MinConfidence: 0.6}
	if problems := validate(clean(candidate(func(c *Candidate) { c.EndDate = "2027-05-17" })), limits); len(problems) != 0 {
		t.Fatalf("valid candidate rejected: %v", problems)
	}
	cases := map[string]func(*Candidate){
		"already over":          func(c *Candidate) { c.StartDate, c.EndDate = "2026-11-01", "2026-11-02" },
		"ends before it starts": func(c *Candidate) { c.EndDate = "2027-05-01" },
		"lasts more than":       func(c *Candidate) { c.EndDate = "2027-06-30" },
		"too far ahead":         func(c *Candidate) { c.StartDate, c.EndDate = "2028-04-01", "2028-04-02" },
		"invalid dates":         func(c *Candidate) { c.StartDate = "May 2027" },
		"no source page":        func(c *Candidate) { c.SourceURL = "javascript:alert(1)" },
		"low confidence":        func(c *Candidate) { c.Confidence = 0.3 },
		"no city":               func(c *Candidate) { c.City = "  " },
	}
	for want, change := range cases {
		problems := validate(clean(candidate(change)), limits)
		if !slices.ContainsFunc(problems, func(p string) bool { return strings.HasPrefix(p, want) }) {
			t.Errorf("%s: got %v", want, problems)
		}
	}
	cleaned := clean(candidate(func(c *Candidate) { c.Image = "data:image/png;base64,x"; c.Name = " Brest \n Fest " }))
	if cleaned.Image != "" || cleaned.Name != "Brest Fest" {
		t.Errorf("clean did not sanitise: %+v", cleaned)
	}
}

func TestParseCodex(t *testing.T) {
	festivals, cost, err := parseCodex(codexOutput(t, []Candidate{candidate(nil)}))
	if err != nil || len(festivals) != 1 || cost != 10 {
		t.Fatalf("got %v %v %v", festivals, cost, err)
	}
	if _, _, err := parseCodex([]byte(`{"type":"turn.failed"}`)); err == nil || !strings.Contains(err.Error(), "turn failed") {
		t.Fatalf("error result not reported: %v", err)
	}
	if _, _, err := parseCodex([]byte(`not json`)); err == nil {
		t.Fatal("invalid JSON accepted")
	}
}

func TestCodexArgsRestrictToolsAndSettings(t *testing.T) {
	args := Codex{Binary: "codex", Model: "test-model"}.args("prompt")
	joined := strings.Join(args, " ")
	for _, want := range []string{"--search exec", "--sandbox read-only", "--disable shell_tool", "--no-subagents", "--model test-model", "--output-schema"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %v", want, args)
		}
	}
	if i := slices.Index(args, "--ignore-user-config"); i < 0 {
		t.Error("settings must not be loaded")
	}
}

const recheckPrefix = "You keep a French beer festival calendar up to date. For each festival"

func chalon(start, end string) Candidate {
	return candidate(func(c *Candidate) {
		c.Name, c.City, c.ExistingID = "Chalon Festi Bière", "Chalon-sur-Saône", id(3)
		c.StartDate, c.EndDate = start, end
	})
}

func discoveryCandidates() []Candidate {
	return []Candidate{
		candidate(nil),
		candidate(func(c *Candidate) { c.Confidence = 0.95 }),
		candidate(func(c *Candidate) { c.Name, c.City = "Bruxelles Beer", "Brussels" }),
		candidate(func(c *Candidate) { c.City, c.SourceURL = "Lille", "https://other.fr" }),
		candidate(func(c *Candidate) {
			c.Name, c.City, c.StartDate, c.EndDate = "Lille Beer Fest", "Lille", "2027-03-01", "2027-03-02"
		}),
	}
}

func classifiedReport(t *testing.T) (Report, *fakeRunner) {
	runner := &fakeRunner{answer: func(prompt string) ([]byte, error) {
		recheck := strings.HasPrefix(prompt, recheckPrefix)
		switch {
		case recheck && strings.Contains(prompt, "id=3 |"):
			return codexOutput(t, []Candidate{chalon("2027-09-11", "2027-09-12"), chalon("2028-01-08", "2028-01-09")}), nil
		case recheck && strings.Contains(prompt, "id=4 |"):
			return nil, errors.New("codex failed: rate limited")
		default:
			return codexOutput(t, discoveryCandidates()), nil
		}
	}}
	pipeline := testPipeline(t, runner)
	return pipeline.Run(context.Background(), known), runner
}

func TestPipelineRechecksPastFestivalsAndPreservesHistory(t *testing.T) {
	report, runner := classifiedReport(t)
	if report.Checked != 2 || report.Jobs != 2+len(regionGroups) || len(runner.prompts) != report.Jobs {
		t.Fatalf("expected the two past festivals rechecked plus discovery, got %+v", report)
	}
	if len(report.Updates) != 0 {
		t.Fatal(report.Updates)
	}
	if len(report.Unchanged) != 1 || *report.Unchanged[0].ExistingID != 5 {
		t.Fatalf("unchanged: %+v", report.Unchanged)
	}
}

func TestPipelineDedupesNewFestivalsPerCity(t *testing.T) {
	report, _ := classifiedReport(t)
	if len(report.New) != 4 {
		t.Fatalf("same name in another city must stay separate: %+v", report.New)
	}
	brest, lille := report.New[0], report.New[1]
	if brest.City != "Brest" || brest.Confidence != 0.95 || brest.Region != "Bretagne" || brest.Longitude != -4.49 {
		t.Fatalf("the best duplicate must win with geocoded data: %+v", brest)
	}
	if lille.City != "Lille" {
		t.Fatalf("unexpected second festival: %+v", lille)
	}
}

func TestPipelineRejectsAndReportsFailedRuns(t *testing.T) {
	report, _ := classifiedReport(t)
	if len(report.Rejected) != 1 || report.Rejected[0].Reasons[0] != "city not found in France" {
		t.Fatalf("rejected: %+v", report.Rejected)
	}
	if len(report.StillStale) != 0 || len(report.Unchecked) != 1 || report.Unchecked[0].ID != 4 {
		t.Fatalf("a failed run must not mark festivals stale: %+v %+v", report.StillStale, report.Unchecked)
	}
	if len(report.Errors) != 1 || !strings.Contains(report.Errors[0], "rate limited") || report.Tokens != 50 {
		t.Fatalf("errors: %v cost %v", report.Errors, report.Tokens)
	}
}

func TestPrintReport(t *testing.T) {
	report, _ := classifiedReport(t)
	var out bytes.Buffer
	printReport(&out, report)
	for _, want := range []string{"NEW (4)", "Chalon Festi Bière", "NOT CHECKED, CODEX RUN FAILED (1)", "REJECTED (1)", "ERRORS (1)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report missing %q:\n%s", want, out.String())
		}
	}
}

func TestPipelineRecheckAllAndPromptContents(t *testing.T) {
	runner := &fakeRunner{answer: func(string) ([]byte, error) { return codexOutput(t, nil), nil }}
	pipeline := testPipeline(t, runner)
	pipeline.RecheckAll = true
	pipeline.BatchSize = 8
	report := pipeline.Run(context.Background(), known)
	if report.Checked != 3 || report.Jobs != 1+len(regionGroups) {
		t.Fatalf("got %+v", report)
	}
	for _, prompt := range runner.prompts {
		if !strings.Contains(prompt, "Today is 2026-12-04") || !strings.Contains(prompt, "starts before 2028-03-04") || !strings.Contains(prompt, "id=5 | Lille Beer Fest | Lille") {
			t.Errorf("prompt missing context:\n%s", prompt)
		}
	}
}

func TestGeocoderCachesAndRejectsLowScores(t *testing.T) {
	server, calls := geocoderServer(t)
	g := &Geocoder{Client: server.Client(), BaseURL: server.URL, MinScore: 0.5}
	for range 2 {
		place, err := g.Lookup(context.Background(), "Brest")
		if err != nil || place.Region != "Bretagne" || place.Latitude != 48.4 {
			t.Fatalf("got %+v %v", place, err)
		}
	}
	for range 2 {
		if _, err := g.Lookup(context.Background(), "Brussels"); !errors.Is(err, errCityNotFound) {
			t.Fatalf("low score accepted: %v", err)
		}
	}
	if *calls != 2 {
		t.Fatalf("expected cached lookups, got %d calls", *calls)
	}
}

func TestRunEndToEndWithFakeServices(t *testing.T) {
	geocoder, _ := geocoderServer(t)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/festivals" {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(known)
	}))
	t.Cleanup(api.Close)
	runner := &fakeRunner{answer: func(string) ([]byte, error) { return codexOutput(t, []Candidate{candidate(nil)}), nil }}
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), []string{"-api", api.URL, "-geocoder", geocoder.URL, "-today", "2026-12-04", "-json"}, &stdout, &stderr,
		func(Codex) Runner { return runner })
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	var report Report
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil || len(report.New) != 1 {
		t.Fatalf("report %s: %v", stdout.String(), err)
	}
	failing := &fakeRunner{answer: func(string) ([]byte, error) { return nil, errors.New("not logged in") }}
	stdout.Reset()
	if code := run(context.Background(), []string{"-api", api.URL, "-geocoder", geocoder.URL, "-retries", "0"}, &stdout, &stderr, func(Codex) Runner { return failing }); code != 1 {
		t.Fatalf("all runs failing should exit 1, got %d", code)
	}
	if code := run(context.Background(), []string{"-batch", "0"}, &stdout, &stderr, func(Codex) Runner { return failing }); code != 2 {
		t.Fatalf("bad flags should exit 2, got %d", code)
	}
}

func TestRunSubmitsSeparateEditions(t *testing.T) {
	geocoder, _ := geocoderServer(t)
	var posted []map[string]any
	var auth string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/festivals":
			json.NewEncoder(w).Encode(known)
		case r.Method == http.MethodPost && r.URL.Path == "/api/suggestions":
			auth = r.Header.Get("Authorization")
			var body struct {
				Suggestions []map[string]any `json:"suggestions"`
			}
			json.NewDecoder(r.Body).Decode(&body)
			posted = append(posted, body.Suggestions...)
			w.Write([]byte(`{"created":1,"skipped":1}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(api.Close)
	runner := &fakeRunner{answer: func(prompt string) ([]byte, error) {
		return codexOutput(t, []Candidate{
			candidate(nil),
			candidate(func(c *Candidate) {
				c.Name, c.City, c.ExistingID = "Chalon Festi Bière", "Chalon-sur-Saône", id(3)
				c.StartDate, c.EndDate = "2027-09-11", "2027-09-12"
			}),
			candidate(func(c *Candidate) {
				c.Name, c.City, c.StartDate, c.EndDate = "Lille Beer Fest", "Lille", "2027-03-01", "2027-03-02"
			}),
		}), nil
	}}
	args := []string{"-api", api.URL, "-geocoder", geocoder.URL, "-today", "2026-12-04", "-submit"}
	var stdout, stderr bytes.Buffer
	t.Setenv("SCRAPER_TOKEN", "secret-token")
	if code := run(context.Background(), args, &stdout, &stderr, func(Codex) Runner { return runner }); code != 0 {
		t.Fatalf("exit %d: %s %s", code, stdout.String(), stderr.String())
	}
	if auth != "Bearer secret-token" || len(posted) != 2 {
		t.Fatalf("expected new and updated festivals posted with the token, got %q %v", auth, posted)
	}
	if posted[0]["festival_id"] != nil || posted[1]["festival_id"] != nil || posted[1]["region"] != "Bourgogne-Franche-Comté" {
		t.Fatalf("unexpected payload %v", posted)
	}
	if !strings.Contains(stdout.String(), "SUBMITTED: 1 new suggestions, 1 already known") {
		t.Fatalf("report missing submission:\n%s", stdout.String())
	}
	t.Setenv("SCRAPER_TOKEN", "")
	stdout.Reset()
	if code := run(context.Background(), args, &stdout, &stderr, func(Codex) Runner { return runner }); code != 1 || !strings.Contains(stdout.String(), "SCRAPER_TOKEN is not set") {
		t.Fatalf("submitting without a token must fail, got %d:\n%s", code, stdout.String())
	}
}

func TestEditionAndAttendance(t *testing.T) {
	old := Existing{ID: 13, Name: "Saint Malo Craft Beer Expo", City: "Saint Malo", StartDate: day("2026-03-20"), EndDate: day("2026-03-22")}
	current := Existing{ID: 29, Name: "Saint-Malo Craft Beer Expo", City: "Saint-Malo", StartDate: day("2027-03-19"), EndDate: day("2027-03-21")}
	list := []Existing{old, current}
	p := testPipeline(t, nil)
	c := candidate(nil)
	c.Name, c.City, c.ExistingID, c.StartDate, c.EndDate = current.Name, current.City, id(13), "2027-03-19", "2027-03-21"
	if e := edition(c, list, p.Limits.Today); e == nil || e.ID != 29 || dueForRecheck(old, list, p.Limits.Today) {
		t.Fatal(e)
	}
	if edition(c, list[:1], p.Limits.Today) != nil {
		t.Fatal("overwriting history")
	}
	c.EndDate = "2027-03-22"
	if e := edition(c, list, p.Limits.Today); e == nil || e.ID != 29 {
		t.Fatal(e)
	}
	c.EndDate = "2027-03-21"
	c.Name = "Brasserie Écume"
	var r Report
	p.lineup(&r, current, []Candidate{c})
	c.ExistingID = id(29)
	p.lineup(&r, current, []Candidate{c, c})
	if len(r.Errors) != 1 || len(r.Attendance) != 1 || !toSuggestion(r.Attendance[0]).Brewery {
		t.Fatal(r)
	}
}

func TestResearchLimits(t *testing.T) {
	calls := 0
	p := testPipeline(t, &fakeRunner{answer: func(string) ([]byte, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("transient")
		}
		return codexOutput(t, nil), nil
	}})
	p.Retries, p.MaxTokens = 1, 10
	var r Report
	if _, err := p.research(context.Background(), job{}, &r); err != nil {
		t.Fatal(err)
	}
	if _, err := p.research(context.Background(), job{}, &r); !errors.Is(err, errBudget) || calls != 2 {
		t.Fatal(err, calls)
	}
	p.MaxTokens, p.MaxCalls = 100, 2
	if _, err := p.research(context.Background(), job{}, &r); !errors.Is(err, errBudget) || calls != 2 {
		t.Fatal(err, calls)
	}
}
