package main

import (
	"net/http"
	"strings"
	"testing"
)

func TestHomePage(t *testing.T) {
	recorder := get(t, newTestSite(t, defaultAPI()), "/")
	assertStatus(t, recorder, http.StatusOK)
	body := recorder.Body.String()

	assertContains(t, body,
		"<title>Festivals de bière en France : agenda et carte | Festivals de Bière</title>",
		`<link rel="canonical" href="https://festival-biere.fr/" />`,
		`<a href="/festival/8-brest-beer-fest">Brest Beer Fest</a>`,
		`<script type="module" crossorigin src="/assets/index-abc.js"></script>`,
	)
	assertNotContains(t, body, "Default title", "Default description", "Lille Bière Festival")

	if count := strings.Count(body, "<title>"); count != 1 {
		t.Errorf("expected one <title>, got %d", count)
	}
	if count := strings.Count(body, `name="description"`); count != 1 {
		t.Errorf("expected one meta description, got %d", count)
	}

	graph := jsonLDBlocks(t, body)[0]["@graph"].([]any)
	itemList := graph[1].(map[string]any)
	items := itemList["itemListElement"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["url"] != testSiteURL+"/festival/8-brest-beer-fest" {
		t.Errorf("expected only the upcoming festival in the ItemList, got %v", items)
	}

	if got := recorder.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("unexpected content type %q", got)
	}
}

func TestFestivalPage(t *testing.T) {
	recorder := get(t, newTestSite(t, defaultAPI()), "/festival/8-brest-beer-fest")
	assertStatus(t, recorder, http.StatusOK)
	body := recorder.Body.String()

	assertContains(t, body,
		"<title>Brest Beer Fest – Brest – 01 - 03 mai 2027 | Festivals de Bière</title>",
		`<meta name="description" content="Brest Beer Fest : festival de bière à Brest (Bretagne), du 1er au 3 mai 2027. Bières bretonnes au bord de la mer." />`,
		`<link rel="canonical" href="https://festival-biere.fr/festival/8-brest-beer-fest" />`,
		`<meta property="og:image" content="https://example.com/brest.jpg" />`,
		`<h1 class="text-4xl font-bold mb-2">Brest Beer Fest</h1>`,
		`<a href="https://brest-beer-fest.example" rel="noopener noreferrer">`,
		"Brasseries présentes (1)",
		"<strong>Brasserie du Ponant</strong> (Brest) : Bières iodées",
	)
	assertNotContains(t, body, "Cette édition est terminée.", `name="robots"`)

	event := jsonLDOfType(t, body, "Festival")
	expected := map[string]any{
		"name":        "Brest Beer Fest",
		"startDate":   "2027-05-01",
		"endDate":     "2027-05-03",
		"url":         testSiteURL + "/festival/8-brest-beer-fest",
		"sameAs":      "https://brest-beer-fest.example",
		"eventStatus": "https://schema.org/EventScheduled",
	}
	for key, value := range expected {
		if event[key] != value {
			t.Errorf("expected %s=%v, got %v", key, value, event[key])
		}
	}
	location := event["location"].(map[string]any)
	address := location["address"].(map[string]any)
	if address["addressLocality"] != "Brest" || address["addressRegion"] != "Bretagne" || address["addressCountry"] != "FR" {
		t.Errorf("unexpected address %v", address)
	}
	if geo := location["geo"].(map[string]any); geo["latitude"] != 48.39 {
		t.Errorf("unexpected geo %v", geo)
	}

	breadcrumb := jsonLDOfType(t, body, "BreadcrumbList")
	if items := breadcrumb["itemListElement"].([]any); len(items) != 2 {
		t.Errorf("expected two breadcrumb items, got %v", items)
	}
}

func TestPastFestivalStaysAvailable(t *testing.T) {
	recorder := get(t, newTestSite(t, defaultAPI()), "/festival/7-lille-biere-festival")
	assertStatus(t, recorder, http.StatusOK)

	assertContains(t, recorder.Body.String(),
		"Cette édition est terminée.",
		`<meta property="og:image" content="https://festival-biere.fr/logo-festival-biere.png" />`,
	)
}

func TestFestivalRedirectsToCanonicalPath(t *testing.T) {
	handler := newTestSite(t, defaultAPI())
	cases := map[string]string{
		"/festival/8":                   "/festival/8-brest-beer-fest",
		"/festival/8-old-name?ref=mail": "/festival/8-brest-beer-fest?ref=mail",
		"/festival/008-brest-beer-fest": "/festival/8-brest-beer-fest",
	}

	for target, location := range cases {
		recorder := get(t, handler, target)
		assertStatus(t, recorder, http.StatusMovedPermanently)
		if got := recorder.Header().Get("Location"); got != location {
			t.Errorf("%s: expected redirect to %s, got %s", target, location, got)
		}
	}
}

func TestUnknownFestivalIsNotFound(t *testing.T) {
	handler := newTestSite(t, defaultAPI())

	for _, target := range []string{"/festival/999-inconnu", "/festival/pas-un-id", "/festival/8-brest-beer-fest/extra"} {
		recorder := get(t, handler, target)
		assertStatus(t, recorder, http.StatusNotFound)
		body := recorder.Body.String()
		assertContains(t, body, `<meta name="robots" content="noindex" />`, "<title>Festival introuvable | Festivals de Bière</title>")
		assertNotContains(t, body, `rel="canonical"`)
	}
}

func TestUnknownPathKeepsTheAppShell(t *testing.T) {
	recorder := get(t, newTestSite(t, defaultAPI()), "/nope")
	assertStatus(t, recorder, http.StatusNotFound)

	assertContains(t, recorder.Body.String(),
		`<meta name="robots" content="noindex" />`,
		`<script type="module" crossorigin src="/assets/index-abc.js"></script>`,
		`<div id="app"><main`,
	)
}

func TestPrivatePagesAreNoIndex(t *testing.T) {
	handler := newTestSite(t, defaultAPI())

	for target, title := range map[string]string{"/login": "Connexion", "/admin": "Administration"} {
		recorder := get(t, handler, target)
		assertStatus(t, recorder, http.StatusOK)
		assertContains(t, recorder.Body.String(),
			`<meta name="robots" content="noindex" />`,
			"<title>"+title+" | Festivals de Bière</title>",
			`<div id="app"></div>`,
		)
	}
}

func TestBreweriesPage(t *testing.T) {
	recorder := get(t, newTestSite(t, defaultAPI()), "/brasseries")
	assertStatus(t, recorder, http.StatusOK)
	body := recorder.Body.String()

	assertContains(t, body,
		`<link rel="canonical" href="https://festival-biere.fr/brasseries" />`,
		`<a href="https://ponant.example" rel="noopener noreferrer">Site web de Brasserie du Ponant</a>`,
		"Brasserie Sans Site",
	)
	assertNotContains(t, body, "javascript:")

	items := jsonLDOfType(t, body, "ItemList")["itemListElement"].([]any)
	first := items[0].(map[string]any)["item"].(map[string]any)
	second := items[1].(map[string]any)["item"].(map[string]any)
	if first["@type"] != "Brewery" || first["url"] != "https://ponant.example" {
		t.Errorf("unexpected brewery item %v", first)
	}
	if _, hasURL := second["url"]; hasURL {
		t.Errorf("expected unsafe website to be dropped, got %v", second)
	}
}

func TestSitemapListsEveryFestival(t *testing.T) {
	recorder := get(t, newTestSite(t, defaultAPI()), "/sitemap.xml")
	assertStatus(t, recorder, http.StatusOK)

	if got := recorder.Header().Get("Content-Type"); got != "application/xml; charset=utf-8" {
		t.Errorf("unexpected content type %q", got)
	}
	assertContains(t, recorder.Body.String(),
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`,
		"<loc>https://festival-biere.fr/</loc>",
		"<loc>https://festival-biere.fr/brasseries</loc>",
		"<loc>https://festival-biere.fr/festival/7-lille-biere-festival</loc>",
		"<loc>https://festival-biere.fr/festival/8-brest-beer-fest</loc>",
	)
}

func TestRobotsReferencesTheSitemap(t *testing.T) {
	recorder := get(t, newTestSite(t, defaultAPI()), "/robots.txt")
	assertStatus(t, recorder, http.StatusOK)

	if got := recorder.Body.String(); got != "User-agent: *\nAllow: /\n\nSitemap: https://festival-biere.fr/sitemap.xml\n" {
		t.Errorf("unexpected robots.txt %q", got)
	}
}

func TestStaticFiles(t *testing.T) {
	handler := newTestSite(t, defaultAPI())

	asset := get(t, handler, "/assets/index-abc.js")
	assertStatus(t, asset, http.StatusOK)
	if got := asset.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Errorf("unexpected asset cache control %q", got)
	}
	if asset.Body.String() != "console.log('app')" {
		t.Errorf("unexpected asset body %q", asset.Body.String())
	}

	logo := get(t, handler, "/logo-festival-biere.png")
	assertStatus(t, logo, http.StatusOK)
	if got := logo.Header().Get("Cache-Control"); got != "public, max-age=3600" {
		t.Errorf("unexpected public file cache control %q", got)
	}

	assertStatus(t, get(t, handler, "/index.html"), http.StatusNotFound)
	assertStatus(t, get(t, handler, "/assets"), http.StatusNotFound)
	assertStatus(t, get(t, handler, "/assets/missing.js"), http.StatusNotFound)
}

func TestPathNormalizationStaysOnSite(t *testing.T) {
	handler := newTestSite(t, defaultAPI())
	cases := map[string]string{
		"/brasseries/":     "/brasseries",
		"//evil.com/":      "/evil.com",
		"/%5Cevil.com/":    "/%5Cevil.com",
		"/a/../brasseries": "/brasseries",
		"/brasseries/?x=1": "/brasseries?x=1",
	}

	for target, location := range cases {
		recorder := get(t, handler, target)
		assertStatus(t, recorder, http.StatusMovedPermanently)
		if got := recorder.Header().Get("Location"); got != location {
			t.Errorf("%s: expected redirect to %s, got %s", target, location, got)
		}
	}
}

func TestOnlyGetAndHeadAreAllowed(t *testing.T) {
	handler := newTestSite(t, defaultAPI())

	recorder := request(t, handler, http.MethodPost, "/")
	assertStatus(t, recorder, http.StatusMethodNotAllowed)
	if got := recorder.Header().Get("Allow"); got != "GET, HEAD" {
		t.Errorf("unexpected Allow header %q", got)
	}

	assertStatus(t, request(t, handler, http.MethodHead, "/"), http.StatusOK)
}

func TestAPIUnavailableReturns503WithTheAppShell(t *testing.T) {
	handler := newTestSite(t, &fakeAPI{err: errAPIDown})

	for _, target := range []string{"/", "/brasseries", "/festival/8-brest-beer-fest"} {
		recorder := get(t, handler, target)
		assertStatus(t, recorder, http.StatusServiceUnavailable)
		if got := recorder.Header().Get("Retry-After"); got != "120" {
			t.Errorf("%s: unexpected Retry-After %q", target, got)
		}
		assertContains(t, recorder.Body.String(), `<script type="module" crossorigin src="/assets/index-abc.js"></script>`)
		assertNotContains(t, recorder.Body.String(), `name="robots"`)
	}

	assertStatus(t, get(t, handler, "/sitemap.xml"), http.StatusServiceUnavailable)
}

func TestFestivalPageRendersWhenBreweriesFail(t *testing.T) {
	api := defaultAPI()
	api.breweriesErr = errAPIDown

	recorder := get(t, newTestSite(t, api), "/festival/8-brest-beer-fest")
	assertStatus(t, recorder, http.StatusOK)
	assertContains(t, recorder.Body.String(), `<h1 class="text-4xl font-bold mb-2">Brest Beer Fest</h1>`)
	assertNotContains(t, recorder.Body.String(), "Brasseries présentes")
}

func TestUserContentIsEscaped(t *testing.T) {
	hostile := upcomingFestival
	hostile.Name = `Fest </script><img src=x onerror=alert(1)>`
	hostile.Slug = "fest-script-img-src-x-onerror-alert-1"
	hostile.Description = `"quoted" & <b>bold</b>`
	hostile.Website = "javascript:alert(1)"
	hostile.Image = "javascript:alert(1)"
	api := &fakeAPI{festivals: []Festival{hostile}}

	recorder := get(t, newTestSite(t, api), festivalPath(hostile))
	assertStatus(t, recorder, http.StatusOK)
	body := recorder.Body.String()

	assertNotContains(t, body, "<img src=x", "<b>bold</b>", "javascript:")
	assertContains(t, body, `</script>`, "&lt;/script&gt;")

	event := jsonLDOfType(t, body, "Festival")
	if event["name"] != hostile.Name {
		t.Errorf("expected JSON-LD to round-trip the name, got %v", event["name"])
	}
	if _, hasImage := event["image"]; hasImage {
		t.Errorf("expected unsafe image to be dropped")
	}
}

func TestNewSiteRejectsAnUnexpectedIndex(t *testing.T) {
	if _, err := parseShell("<html><body></body></html>"); err == nil {
		t.Error("expected an error when the app root is missing")
	}
}
