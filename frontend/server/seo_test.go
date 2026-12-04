package main

import (
	"strings"
	"testing"
	"time"
)

func lyonFestival() Festival {
	return Festival{
		ID:          12,
		Name:        "Lyon Beer Festival",
		Slug:        "lyon-beer-festival",
		Description: "Trois jours de dégustation au cœur de Lyon.",
		StartDate:   day(2027, 5, 12),
		EndDate:     day(2027, 5, 14),
		City:        "Lyon",
		Region:      "Auvergne-Rhône-Alpes",
	}
}

func TestFestivalPath(t *testing.T) {
	festival := lyonFestival()
	if got := festivalPath(festival); got != "/festival/12-lyon-beer-festival" {
		t.Errorf("unexpected path %q", got)
	}

	festival.Slug = ""
	if got := festivalPath(festival); got != "/festival/12" {
		t.Errorf("unexpected path without slug %q", got)
	}
}

func TestParseFestivalID(t *testing.T) {
	valid := map[string]int64{"12-lyon-beer-festival": 12, "12": 12, "007-x": 7}
	for segment, expected := range valid {
		if id, ok := parseFestivalID(segment); !ok || id != expected {
			t.Errorf("parseFestivalID(%q) = %d, %v", segment, id, ok)
		}
	}

	for _, segment := range []string{"lyon-12", "12abc", "", "99999999999999999999"} {
		if _, ok := parseFestivalID(segment); ok {
			t.Errorf("expected %q to be rejected", segment)
		}
	}
}

func TestFormatDateRangeMatchesTheFrontend(t *testing.T) {
	cases := []struct {
		start, end time.Time
		expected   string
	}{
		{day(2027, 5, 5), day(2027, 5, 5), "05 mai 2027"},
		{day(2027, 5, 12), day(2027, 5, 14), "12 - 14 mai 2027"},
		{day(2027, 4, 30), day(2027, 5, 2), "30 avril - 02 mai 2027"},
		{day(2026, 5, 30), day(2027, 5, 2), "30 mai - 02 mai 2027"},
	}

	for _, tc := range cases {
		if got := formatDateRange(tc.start, tc.end); got != tc.expected {
			t.Errorf("formatDateRange(%s, %s) = %q, want %q", tc.start, tc.end, got, tc.expected)
		}
	}
}

func TestFormatDateRangeProseMatchesTheFrontend(t *testing.T) {
	cases := []struct {
		start, end time.Time
		expected   string
	}{
		{day(2027, 5, 12), day(2027, 5, 12), "le 12 mai 2027"},
		{day(2027, 5, 12), day(2027, 5, 14), "du 12 au 14 mai 2027"},
		{day(2027, 5, 1), day(2027, 5, 3), "du 1er au 3 mai 2027"},
		{day(2027, 4, 30), day(2027, 5, 2), "du 30 avril au 2 mai 2027"},
		{day(2026, 12, 31), day(2027, 1, 1), "du 31 décembre 2026 au 1er janvier 2027"},
	}

	for _, tc := range cases {
		if got := formatDateRangeProse(tc.start, tc.end); got != tc.expected {
			t.Errorf("formatDateRangeProse(%s, %s) = %q, want %q", tc.start, tc.end, got, tc.expected)
		}
	}
}

func TestDatesUseTheCalendarDayFromTheAPI(t *testing.T) {
	start := time.Date(2027, 5, 12, 0, 0, 0, 0, time.UTC).In(time.FixedZone("UTC-5", -5*3600))
	if got := formatDateRange(start, start); got != "12 mai 2027" {
		t.Errorf("expected the UTC calendar day, got %q", got)
	}
}

func TestTruncateTextMatchesTheFrontend(t *testing.T) {
	if got := truncateText("Une bière", 20); got != "Une bière" {
		t.Errorf("unexpected short text %q", got)
	}
	if got := truncateText("Une bière fraîche, une autre bière", 20); got != "Une bière fraîche…" {
		t.Errorf("unexpected truncation %q", got)
	}
	if got := truncateText(strings.Repeat("a", 300), 160); len([]rune(got)) != 160 {
		t.Errorf("expected 160 characters, got %d", len([]rune(got)))
	}
}

func TestFestivalTitleAndDescriptionMatchTheFrontend(t *testing.T) {
	festival := lyonFestival()

	if got := festivalPageTitle(festival); got != "Lyon Beer Festival – Lyon – 12 - 14 mai 2027" {
		t.Errorf("unexpected title %q", got)
	}
	if got := festivalPageDescription(festival); got != "Lyon Beer Festival : festival de bière à Lyon (Auvergne-Rhône-Alpes), du 12 au 14 mai 2027. Trois jours de dégustation au cœur de Lyon." {
		t.Errorf("unexpected description %q", got)
	}

	festival.City = ""
	if got := festivalPageTitle(festival); got != "Lyon Beer Festival – 12 - 14 mai 2027" {
		t.Errorf("unexpected title without city %q", got)
	}

	festival.Region = ""
	festival.Description = ""
	if got := festivalPageDescription(festival); got != "Lyon Beer Festival : festival de bière, du 12 au 14 mai 2027." {
		t.Errorf("unexpected description without location %q", got)
	}

	festival.Description = strings.Repeat("Une très longue description. ", 20)
	if got := festivalPageDescription(festival); len([]rune(got)) > maxDescriptionLength || !strings.HasSuffix(got, "…") {
		t.Errorf("expected a truncated description, got %q", got)
	}
}

func TestIsEndedUsesParisTime(t *testing.T) {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	festival := Festival{StartDate: day(2026, 12, 2), EndDate: day(2026, 12, 4)}

	beforeParisMidnight := time.Date(2026, 12, 4, 22, 30, 0, 0, time.UTC)
	if isEnded(festival, todayIn(beforeParisMidnight, paris)) {
		t.Error("expected the festival to still run on its last day")
	}

	afterParisMidnight := time.Date(2026, 12, 4, 23, 30, 0, 0, time.UTC)
	if !isEnded(festival, todayIn(afterParisMidnight, paris)) {
		t.Error("expected the festival to be over after midnight in Paris")
	}
}

func TestURLHelpers(t *testing.T) {
	external := map[string]string{
		"https://example.com/a": "https://example.com/a",
		" http://example.com ":  "http://example.com",
		"javascript:alert(1)":   "",
		"ftp://example.com":     "",
		"/relative":             "",
		"":                      "",
	}
	for input, expected := range external {
		if got := externalURL(input); got != expected {
			t.Errorf("externalURL(%q) = %q, want %q", input, got, expected)
		}
	}

	absolute := map[string]string{
		"https://cdn.example.com/a.jpg": "https://cdn.example.com/a.jpg",
		"/images/a.jpg":                 testSiteURL + "/images/a.jpg",
		"//evil.com/a.jpg":              "",
		"images/a.jpg":                  "",
		"javascript:alert(1)":           "",
	}
	for input, expected := range absolute {
		if got := absoluteURL(testSiteURL, input); got != expected {
			t.Errorf("absoluteURL(%q) = %q, want %q", input, got, expected)
		}
	}
}

func TestFestivalJSONLDOmitsUnknownFields(t *testing.T) {
	festival := Festival{ID: 3, Name: "Petit Fest", Slug: "petit-fest", StartDate: day(2027, 6, 1), EndDate: day(2027, 6, 1)}
	event := festivalEventJSONLD(testSiteURL, festival)

	location := event["location"].(map[string]any)
	if _, hasGeo := location["geo"]; hasGeo {
		t.Error("expected no geo for 0,0 coordinates")
	}
	if location["name"] != "France" {
		t.Errorf("expected a fallback place name, got %v", location["name"])
	}
	if event["description"] != "Petit Fest : festival de bière, le 1er juin 2027." {
		t.Errorf("expected the summary as description, got %v", event["description"])
	}
	for _, key := range []string{"image", "sameAs"} {
		if _, ok := event[key]; ok {
			t.Errorf("expected no %s", key)
		}
	}
}
