package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"
)

type page struct {
	status      int
	title       string
	description string
	path        string
	noIndex     bool
	ogType      string
	image       string
	jsonLD      []any
	body        string
	data        any
}

type site struct {
	siteURL  string
	dist     fs.FS
	shell    shell
	api      dataSource
	now      func() time.Time
	timezone *time.Location
}

func newSite(siteURL string, dist fs.FS, api dataSource, now func() time.Time) (*site, error) {
	index, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		return nil, fmt.Errorf("read index.html: %w", err)
	}

	parsed, err := parseShell(string(index))
	if err != nil {
		return nil, err
	}

	timezone, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		return nil, fmt.Errorf("load timezone: %w", err)
	}

	return &site{
		siteURL:  siteURL,
		dist:     dist,
		shell:    parsed,
		api:      api,
		now:      now,
		timezone: timezone,
	}, nil
}

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	requestPath := r.URL.Path
	if cleaned := path.Clean("/" + requestPath); cleaned != requestPath {
		s.redirect(w, r, cleaned)
		return
	}

	switch {
	case requestPath == "/robots.txt":
		s.serveRobots(w)
	case requestPath == "/sitemap.xml":
		s.serveSitemap(w, r)
	case requestPath == "/":
		s.serveHome(w, r)
	case requestPath == "/brasseries":
		s.serveBreweries(w, r)
	case requestPath == "/login":
		s.render(w, page{status: http.StatusOK, title: "Connexion", noIndex: true})
	case requestPath == "/admin":
		s.render(w, page{status: http.StatusOK, title: "Administration", noIndex: true})
	case strings.HasPrefix(requestPath, festivalPathPrefix):
		s.serveFestival(w, r, strings.TrimPrefix(requestPath, festivalPathPrefix))
	default:
		if !s.serveStatic(w, r, requestPath) {
			s.serveNotFound(w, "Page introuvable")
		}
	}
}

func (s *site) redirect(w http.ResponseWriter, r *http.Request, target string) {
	location := (&url.URL{Path: target, RawQuery: r.URL.RawQuery}).String()
	http.Redirect(w, r, location, http.StatusMovedPermanently)
}

func (s *site) today() time.Time {
	return todayIn(s.now(), s.timezone)
}

func (s *site) serveHome(w http.ResponseWriter, r *http.Request) {
	festivals, err := s.api.Festivals(r.Context())
	if err != nil {
		s.serveUnavailable(w, err)
		return
	}

	today := s.today()
	upcoming := make([]Festival, 0, len(festivals))
	for _, festival := range festivals {
		if !isEnded(festival, today) {
			upcoming = append(upcoming, festival)
		}
	}
	sort.SliceStable(upcoming, func(i, j int) bool {
		return upcoming[i].StartDate.Before(upcoming[j].StartDate)
	})

	items := make([]festivalListItem, 0, len(upcoming))
	for _, festival := range upcoming {
		items = append(items, festivalListItem{
			Path:        festivalPath(festival),
			Name:        festival.Name,
			Location:    festivalLocation(festival),
			Dates:       formatDateRange(festival.StartDate, festival.EndDate),
			Description: festival.Description,
		})
	}

	s.render(w, page{
		status:      http.StatusOK,
		title:       homeTitle,
		description: homeDescription,
		path:        "/",
		jsonLD:      []any{homeJSONLD(s.siteURL, upcoming)},
		body:        "home",
		data:        homeView{Heading: homeHeading, Intro: homeDescription, Festivals: items},
	})
}

func (s *site) serveFestival(w http.ResponseWriter, r *http.Request, segment string) {
	id, ok := parseFestivalID(segment)
	if !ok || strings.Contains(segment, "/") {
		s.serveNotFound(w, "Festival introuvable")
		return
	}

	festivals, err := s.api.Festivals(r.Context())
	if err != nil {
		s.serveUnavailable(w, err)
		return
	}

	var festival *Festival
	for i := range festivals {
		if festivals[i].ID == id {
			festival = &festivals[i]
			break
		}
	}
	if festival == nil {
		s.serveNotFound(w, "Festival introuvable")
		return
	}

	canonicalPath := festivalPath(*festival)
	if r.URL.Path != canonicalPath {
		s.redirect(w, r, canonicalPath)
		return
	}

	breweries, err := s.api.FestivalBreweries(r.Context(), festival.ID)
	if err != nil {
		log.Printf("Failed to load breweries for festival %d: %v", festival.ID, err)
		breweries = nil
	}

	image := absoluteURL(s.siteURL, festival.Image)

	s.render(w, page{
		status:      http.StatusOK,
		title:       festivalPageTitle(*festival),
		description: festivalPageDescription(*festival),
		path:        canonicalPath,
		ogType:      "article",
		image:       image,
		jsonLD: []any{
			festivalEventJSONLD(s.siteURL, *festival),
			breadcrumbJSONLD(s.siteURL, *festival),
		},
		body: "festival",
		data: festivalView{
			Name:        festival.Name,
			Summary:     festivalSummary(*festival),
			Location:    festivalLocation(*festival),
			Dates:       formatDateRange(festival.StartDate, festival.EndDate),
			StartISO:    calendarDate(festival.StartDate).Format(time.DateOnly),
			Ended:       isEnded(*festival, s.today()),
			Description: festival.Description,
			Website:     externalURL(festival.Website),
			Breweries:   breweries,
		},
	})
}

func (s *site) serveBreweries(w http.ResponseWriter, r *http.Request) {
	breweries, err := s.api.Breweries(r.Context())
	if err != nil {
		s.serveUnavailable(w, err)
		return
	}

	view := make([]Brewery, 0, len(breweries))
	for _, brewery := range breweries {
		brewery.Website = externalURL(brewery.Website)
		view = append(view, brewery)
	}

	s.render(w, page{
		status:      http.StatusOK,
		title:       breweriesTitle,
		description: breweriesDescription,
		path:        "/brasseries",
		jsonLD:      []any{breweriesJSONLD(s.siteURL, breweries)},
		body:        "breweries",
		data:        breweriesView{Breweries: view},
	})
}

func (s *site) serveNotFound(w http.ResponseWriter, title string) {
	s.render(w, page{
		status:  http.StatusNotFound,
		title:   title,
		noIndex: true,
		body:    "notFound",
		data:    title,
	})
}

func (s *site) serveUnavailable(w http.ResponseWriter, err error) {
	log.Printf("API unavailable: %v", err)
	w.Header().Set("Retry-After", "120")
	s.render(w, page{status: http.StatusServiceUnavailable, title: homeTitle})
}

func (s *site) serveRobots(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	fmt.Fprintf(w, "User-agent: *\nAllow: /\n\nSitemap: %s/sitemap.xml\n", s.siteURL)
}

type sitemapURL struct {
	Loc string `xml:"loc"`
}

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

func (s *site) serveSitemap(w http.ResponseWriter, r *http.Request) {
	festivals, err := s.api.Festivals(r.Context())
	if err != nil {
		log.Printf("API unavailable for sitemap: %v", err)
		w.Header().Set("Retry-After", "120")
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		return
	}

	set := sitemapURLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs: []sitemapURL{
			{Loc: s.siteURL + "/"},
			{Loc: s.siteURL + "/brasseries"},
		},
	}
	for _, festival := range festivals {
		set.URLs = append(set.URLs, sitemapURL{Loc: s.siteURL + festivalPath(festival)})
	}

	body, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		log.Printf("Failed to encode sitemap: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	io.WriteString(w, xml.Header)
	w.Write(body)
}

func (s *site) serveStatic(w http.ResponseWriter, r *http.Request, requestPath string) bool {
	name := strings.TrimPrefix(requestPath, "/")
	if name == "" || name == "index.html" || !fs.ValidPath(name) {
		return false
	}

	file, err := s.dist.Open(name)
	if err != nil {
		return false
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil || info.IsDir() {
		return false
	}

	content, ok := file.(io.ReadSeeker)
	if !ok {
		return false
	}

	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	http.ServeContent(w, r, name, info.ModTime(), content)
	return true
}

func (s *site) render(w http.ResponseWriter, p page) {
	head := headData{
		Title:       pageTitle(p.title),
		Description: p.description,
		NoIndex:     p.noIndex,
		OGType:      p.ogType,
		Image:       p.image,
	}
	if head.OGType == "" {
		head.OGType = "website"
	}
	if head.Image == "" {
		head.Image = s.siteURL + defaultImagePath
	}
	if p.path != "" && !p.noIndex {
		head.Canonical = s.siteURL + p.path
	}
	for _, data := range p.jsonLD {
		encoded, err := json.Marshal(data)
		if err != nil {
			log.Printf("Failed to encode JSON-LD: %v", err)
			continue
		}
		head.JSONLD = append(head.JSONLD, template.JS(encoded))
	}

	var buf bytes.Buffer
	buf.WriteString(s.shell.head)
	if err := headTemplate.Execute(&buf, head); err != nil {
		s.renderError(w, err)
		return
	}
	buf.WriteString(s.shell.middle)
	if p.body != "" {
		if err := bodyTemplates.ExecuteTemplate(&buf, p.body, p.data); err != nil {
			s.renderError(w, err)
			return
		}
	}
	buf.WriteString(s.shell.tail)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(p.status)
	w.Write(buf.Bytes())
}

func (s *site) renderError(w http.ResponseWriter, err error) {
	log.Printf("Failed to render page: %v", err)
	http.Error(w, "Internal server error", http.StatusInternalServerError)
}
