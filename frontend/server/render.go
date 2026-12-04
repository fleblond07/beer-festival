package main

import (
	"errors"
	"html/template"
	"regexp"
	"strings"
)

const appRoot = `<div id="app"></div>`

var (
	titlePattern       = regexp.MustCompile(`(?is)<title>.*?</title>\s*`)
	descriptionPattern = regexp.MustCompile(`(?is)<meta\s+name="description"[^>]*>\s*`)
)

type shell struct {
	head   string
	middle string
	tail   string
}

func parseShell(index string) (shell, error) {
	cleaned := titlePattern.ReplaceAllString(index, "")
	cleaned = descriptionPattern.ReplaceAllString(cleaned, "")

	headEnd := strings.Index(cleaned, "</head>")
	appStart := strings.Index(cleaned, appRoot)
	if headEnd < 0 || appStart < 0 || appStart < headEnd {
		return shell{}, errors.New(`index.html must contain </head> followed by <div id="app"></div>`)
	}

	return shell{
		head:   cleaned[:headEnd],
		middle: cleaned[headEnd:appStart] + `<div id="app">`,
		tail:   `</div>` + cleaned[appStart+len(appRoot):],
	}, nil
}

type headData struct {
	Title       string
	Description string
	Canonical   string
	NoIndex     bool
	OGType      string
	Image       string
	JSONLD      []template.JS
}

var headTemplate = template.Must(template.New("head").Parse(`<title>{{.Title}}</title>
    {{- if .Description}}
    <meta name="description" content="{{.Description}}" />
    {{- end}}
    {{- if .NoIndex}}
    <meta name="robots" content="noindex" />
    {{- end}}
    {{- if .Canonical}}
    <link rel="canonical" href="{{.Canonical}}" />
    {{- end}}
    <meta property="og:site_name" content="Festivals de Bière" />
    <meta property="og:locale" content="fr_FR" />
    <meta property="og:type" content="{{.OGType}}" />
    <meta property="og:title" content="{{.Title}}" />
    {{- if .Description}}
    <meta property="og:description" content="{{.Description}}" />
    {{- end}}
    {{- if .Canonical}}
    <meta property="og:url" content="{{.Canonical}}" />
    {{- end}}
    {{- if .Image}}
    <meta property="og:image" content="{{.Image}}" />
    {{- end}}
    <meta name="twitter:card" content="summary_large_image" />
    {{- range .JSONLD}}
    <script type="application/ld+json">{{.}}</script>
    {{- end}}
  `))

type festivalListItem struct {
	Path        string
	Name        string
	Location    string
	Dates       string
	Description string
}

type homeView struct {
	Heading   string
	Intro     string
	Festivals []festivalListItem
}

type festivalView struct {
	Name        string
	Summary     string
	Location    string
	Dates       string
	StartISO    string
	Ended       bool
	Description string
	Website     string
	Breweries   []Brewery
}

type breweriesView struct {
	Breweries []Brewery
}

var bodyTemplates = template.Must(template.New("body").Parse(`
{{- define "home" -}}
<main class="max-w-6xl mx-auto px-4 py-8 text-white">
  <h1 class="text-4xl font-bold mb-4">{{.Heading}}</h1>
  <p class="text-gray-300 mb-6">{{.Intro}}</p>
  <h2 class="text-3xl font-bold mb-6">Prochains festivals</h2>
  {{- if .Festivals}}
  <ul>
    {{- range .Festivals}}
    <li class="mb-6">
      <h3 class="text-xl font-bold"><a href="{{.Path}}">{{.Name}}</a></h3>
      <p class="text-gray-300">{{if .Location}}{{.Location}} · {{end}}{{.Dates}}</p>
      {{- if .Description}}
      <p class="text-gray-300">{{.Description}}</p>
      {{- end}}
    </li>
    {{- end}}
  </ul>
  {{- else}}
  <p class="text-gray-300">Aucun festival à venir pour le moment.</p>
  {{- end}}
  <p><a href="/brasseries">Les brasseries présentes dans les festivals</a></p>
</main>
{{- end -}}

{{- define "festival" -}}
<main class="max-w-6xl mx-auto px-4 py-8 text-white">
  <p><a href="/">Tous les festivals de bière en France</a></p>
  <article>
    <h1 class="text-4xl font-bold mb-2">{{.Name}}</h1>
    <p class="text-lg text-gray-300">{{.Summary}}</p>
    {{- if .Ended}}
    <p class="text-gray-300">Cette édition est terminée.</p>
    {{- end}}
    <dl>
      {{- if .Location}}
      <dt>Lieu</dt>
      <dd>{{.Location}}</dd>
      {{- end}}
      <dt>Dates</dt>
      <dd><time datetime="{{.StartISO}}">{{.Dates}}</time></dd>
    </dl>
    {{- if .Description}}
    <p class="text-gray-200 text-lg leading-relaxed mb-6">{{.Description}}</p>
    {{- end}}
    {{- if .Website}}
    <p><a href="{{.Website}}" rel="noopener noreferrer">Site officiel du festival</a></p>
    {{- end}}
    {{- if .Breweries}}
    <h2 class="text-3xl font-bold mb-6">Brasseries présentes ({{len .Breweries}})</h2>
    <ul>
      {{- range .Breweries}}
      <li><strong>{{.Name}}</strong>{{if .City}} ({{.City}}){{end}}{{if .Description}} : {{.Description}}{{end}}</li>
      {{- end}}
    </ul>
    {{- end}}
  </article>
</main>
{{- end -}}

{{- define "breweries" -}}
<main class="max-w-6xl mx-auto px-4 py-8 text-white">
  <h1 class="text-4xl font-bold mb-6">Brasseries présentes dans les festivals de bière</h1>
  {{- if .Breweries}}
  <ul>
    {{- range .Breweries}}
    <li class="mb-4">
      <h2 class="text-xl font-bold">{{.Name}}</h2>
      {{- if .City}}
      <p class="text-gray-300">{{.City}}</p>
      {{- end}}
      {{- if .Description}}
      <p class="text-gray-300">{{.Description}}</p>
      {{- end}}
      {{- if .Website}}
      <p><a href="{{.Website}}" rel="noopener noreferrer">Site web de {{.Name}}</a></p>
      {{- end}}
    </li>
    {{- end}}
  </ul>
  {{- else}}
  <p class="text-gray-300">Aucune brasserie pour le moment.</p>
  {{- end}}
  <p><a href="/">Tous les festivals de bière en France</a></p>
</main>
{{- end -}}

{{- define "notFound" -}}
<main class="max-w-6xl mx-auto px-4 py-8 text-white">
  <h1 class="text-2xl font-bold mb-4">{{.}}</h1>
  <p><a href="/">Retour à l'accueil</a></p>
</main>
{{- end -}}
`))
