package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

const testSiteURL = "https://festival-biere.fr"

const testIndex = `<!doctype html>
<html lang="fr">
  <head>
    <meta charset="UTF-8" />
    <meta
      name="description"
      content="Default description"
    />
    <title>Default title</title>
    <script type="module" crossorigin src="/assets/index-abc.js"></script>
  </head>
  <body>
    <div id="app"></div>
  </body>
</html>
`

var errAPIDown = errors.New("api down")

type fakeAPI struct {
	festivals         []Festival
	breweries         []Brewery
	festivalBreweries map[int64][]Brewery
	err               error
	breweriesErr      error
}

func (f *fakeAPI) Festivals(context.Context) ([]Festival, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.festivals, nil
}

func (f *fakeAPI) Breweries(context.Context) ([]Brewery, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.breweries, nil
}

func (f *fakeAPI) FestivalBreweries(_ context.Context, id int64) ([]Brewery, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.breweriesErr != nil {
		return nil, f.breweriesErr
	}
	return f.festivalBreweries[id], nil
}

func day(year, month, dayOfMonth int) time.Time {
	return time.Date(year, time.Month(month), dayOfMonth, 0, 0, 0, 0, time.UTC)
}

var (
	pastFestival = Festival{
		ID:          7,
		Name:        "Lille Bière Festival",
		Slug:        "lille-biere-festival",
		Description: "Le rendez-vous des brasseurs du Nord.",
		StartDate:   day(2026, 10, 1),
		EndDate:     day(2026, 10, 3),
		City:        "Lille",
		Region:      "Hauts-de-France",
		Location:    Location{Latitude: 50.63, Longitude: 3.06},
	}
	upcomingFestival = Festival{
		ID:          8,
		Name:        "Brest Beer Fest",
		Slug:        "brest-beer-fest",
		Description: "Bières bretonnes au bord de la mer.",
		StartDate:   day(2027, 5, 1),
		EndDate:     day(2027, 5, 3),
		City:        "Brest",
		Region:      "Bretagne",
		Location:    Location{Latitude: 48.39, Longitude: -4.49},
		Image:       "https://example.com/brest.jpg",
		Website:     "https://brest-beer-fest.example",
	}
	festivalBrewery = Brewery{
		ID:          1,
		Name:        "Brasserie du Ponant",
		Description: "Bières iodées",
		City:        "Brest",
		Website:     "https://ponant.example",
	}
)

func defaultAPI() *fakeAPI {
	return &fakeAPI{
		festivals: []Festival{pastFestival, upcomingFestival},
		breweries: []Brewery{festivalBrewery, {ID: 2, Name: "Brasserie Sans Site", Website: "javascript:alert(1)"}},
		festivalBreweries: map[int64][]Brewery{
			8: {festivalBrewery},
		},
	}
}

func newTestSite(t *testing.T, api dataSource) *site {
	t.Helper()
	dist := fstest.MapFS{
		"index.html":              {Data: []byte(testIndex)},
		"assets/index-abc.js":     {Data: []byte("console.log('app')")},
		"logo-festival-biere.png": {Data: []byte("png")},
	}
	now := func() time.Time { return time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC) }
	s, err := newSite(testSiteURL, dist, api, now)
	if err != nil {
		t.Fatalf("newSite: %v", err)
	}
	return s
}

func request(t *testing.T, handler http.Handler, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(method, target, nil))
	return recorder
}

func get(t *testing.T, handler http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	return request(t, handler, http.MethodGet, target)
}

var jsonLDPattern = regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)

func jsonLDBlocks(t *testing.T, body string) []map[string]any {
	t.Helper()
	var blocks []map[string]any
	for _, match := range jsonLDPattern.FindAllStringSubmatch(body, -1) {
		var block map[string]any
		if err := json.Unmarshal([]byte(match[1]), &block); err != nil {
			t.Fatalf("invalid JSON-LD %q: %v", match[1], err)
		}
		blocks = append(blocks, block)
	}
	return blocks
}

func jsonLDOfType(t *testing.T, body, schemaType string) map[string]any {
	t.Helper()
	for _, block := range jsonLDBlocks(t, body) {
		if block["@type"] == schemaType {
			return block
		}
	}
	t.Fatalf("no JSON-LD block of type %s in %s", schemaType, body)
	return nil
}

func assertStatus(t *testing.T, recorder *httptest.ResponseRecorder, expected int) {
	t.Helper()
	if recorder.Code != expected {
		t.Fatalf("expected status %d, got %d: %s", expected, recorder.Code, recorder.Body.String())
	}
}

func assertContains(t *testing.T, body string, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if !strings.Contains(body, fragment) {
			t.Errorf("expected body to contain %q\n%s", fragment, body)
		}
	}
}

func assertNotContains(t *testing.T, body string, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if strings.Contains(body, fragment) {
			t.Errorf("expected body not to contain %q", fragment)
		}
	}
}
