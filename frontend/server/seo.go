package main

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	siteName             = "Festivals de Bière"
	homeTitle            = "Festivals de bière en France : agenda et carte"
	homeHeading          = "Festivals de bière en France"
	homeDescription      = "Agenda des festivals de bière en France : dates, lieux et brasseries présentes. Trouvez le prochain festival de bière artisanale près de chez vous."
	breweriesTitle       = "Brasseries présentes dans les festivals de bière en France"
	breweriesDescription = "Les brasseries artisanales qui participent aux festivals de bière en France : villes, présentations et sites web."
	defaultImagePath     = "/logo-festival-biere.png"
	festivalPathPrefix   = "/festival/"
	maxDescriptionLength = 160
)

var frenchMonths = [...]string{
	"janvier", "février", "mars", "avril", "mai", "juin",
	"juillet", "août", "septembre", "octobre", "novembre", "décembre",
}

var festivalSegmentPattern = regexp.MustCompile(`^(\d+)(?:-|$)`)

func pageTitle(title string) string {
	return title + " | " + siteName
}

func festivalPath(festival Festival) string {
	if festival.Slug == "" {
		return fmt.Sprintf("%s%d", festivalPathPrefix, festival.ID)
	}
	return fmt.Sprintf("%s%d-%s", festivalPathPrefix, festival.ID, festival.Slug)
}

func parseFestivalID(segment string) (int64, bool) {
	match := festivalSegmentPattern.FindStringSubmatch(segment)
	if match == nil {
		return 0, false
	}
	id, err := strconv.ParseInt(match[1], 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

func calendarDate(t time.Time) time.Time {
	utc := t.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

func todayIn(now time.Time, location *time.Location) time.Time {
	local := now.In(location)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

func isEnded(festival Festival, today time.Time) bool {
	return calendarDate(festival.EndDate).Before(today)
}

func monthName(t time.Time) string {
	return frenchMonths[t.Month()-1]
}

func sameMonth(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month()
}

func dayLabel(t time.Time) string {
	if t.Day() == 1 {
		return "1er"
	}
	return strconv.Itoa(t.Day())
}

func formatDateRange(startDate, endDate time.Time) string {
	start, end := calendarDate(startDate), calendarDate(endDate)

	switch {
	case start.Equal(end):
		return fmt.Sprintf("%02d %s %d", start.Day(), monthName(start), start.Year())
	case sameMonth(start, end):
		return fmt.Sprintf("%02d - %02d %s %d", start.Day(), end.Day(), monthName(end), end.Year())
	default:
		return fmt.Sprintf("%02d %s - %02d %s %d", start.Day(), monthName(start), end.Day(), monthName(end), end.Year())
	}
}

func formatDateRangeProse(startDate, endDate time.Time) string {
	start, end := calendarDate(startDate), calendarDate(endDate)

	switch {
	case start.Equal(end):
		return fmt.Sprintf("le %s %s %d", dayLabel(start), monthName(start), start.Year())
	case sameMonth(start, end):
		return fmt.Sprintf("du %s au %s %s %d", dayLabel(start), dayLabel(end), monthName(end), end.Year())
	case start.Year() == end.Year():
		return fmt.Sprintf("du %s %s au %s %s %d", dayLabel(start), monthName(start), dayLabel(end), monthName(end), end.Year())
	default:
		return fmt.Sprintf("du %s %s %d au %s %s %d", dayLabel(start), monthName(start), start.Year(), dayLabel(end), monthName(end), end.Year())
	}
}

func truncateText(text string, maxLength int) string {
	characters := []rune(text)
	if len(characters) <= maxLength {
		return text
	}

	cut := string(characters[:maxLength-1])
	if lastSpace := strings.LastIndex(cut, " "); lastSpace > 0 {
		cut = cut[:lastSpace]
	}
	cut = strings.TrimRightFunc(cut, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune(",.;:!?-", r)
	})

	return cut + "…"
}

func joinNonEmpty(separator string, parts ...string) string {
	kept := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			kept = append(kept, part)
		}
	}
	return strings.Join(kept, separator)
}

func festivalLocation(festival Festival) string {
	if festival.City != "" && festival.Region != "" {
		return fmt.Sprintf("%s (%s)", festival.City, festival.Region)
	}
	return joinNonEmpty("", festival.City, festival.Region)
}

func festivalPageTitle(festival Festival) string {
	return joinNonEmpty(" – ", festival.Name, festival.City, formatDateRange(festival.StartDate, festival.EndDate))
}

func festivalSummary(festival Festival) string {
	where := ""
	if location := festivalLocation(festival); location != "" {
		where = " à " + location
	}
	return fmt.Sprintf("%s : festival de bière%s, %s.", festival.Name, where, formatDateRangeProse(festival.StartDate, festival.EndDate))
}

func festivalPageDescription(festival Festival) string {
	text := joinNonEmpty(" ", festivalSummary(festival), strings.TrimSpace(festival.Description))
	return truncateText(text, maxDescriptionLength)
}

func externalURL(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return ""
	}
	return parsed.String()
}

func absoluteURL(siteURL, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if external := externalURL(raw); external != "" {
		return external
	}
	if strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") {
		return siteURL + raw
	}
	return ""
}

func festivalPlaceName(festival Festival) string {
	if festival.City != "" {
		return festival.City
	}
	if festival.Region != "" {
		return festival.Region
	}
	return "France"
}

func festivalEventJSONLD(siteURL string, festival Festival) map[string]any {
	address := map[string]any{
		"@type":          "PostalAddress",
		"addressCountry": "FR",
	}
	if festival.City != "" {
		address["addressLocality"] = festival.City
	}
	if festival.Region != "" {
		address["addressRegion"] = festival.Region
	}

	place := map[string]any{
		"@type":   "Place",
		"name":    festivalPlaceName(festival),
		"address": address,
	}
	if festival.Location.Latitude != 0 || festival.Location.Longitude != 0 {
		place["geo"] = map[string]any{
			"@type":     "GeoCoordinates",
			"latitude":  festival.Location.Latitude,
			"longitude": festival.Location.Longitude,
		}
	}

	description := strings.TrimSpace(festival.Description)
	if description == "" {
		description = festivalSummary(festival)
	}

	event := map[string]any{
		"@context":            "https://schema.org",
		"@type":               "Festival",
		"name":                festival.Name,
		"description":         description,
		"startDate":           calendarDate(festival.StartDate).Format(time.DateOnly),
		"endDate":             calendarDate(festival.EndDate).Format(time.DateOnly),
		"eventStatus":         "https://schema.org/EventScheduled",
		"eventAttendanceMode": "https://schema.org/OfflineEventAttendanceMode",
		"location":            place,
		"url":                 siteURL + festivalPath(festival),
		"inLanguage":          "fr-FR",
	}
	if image := absoluteURL(siteURL, festival.Image); image != "" {
		event["image"] = []string{image}
	}
	if website := externalURL(festival.Website); website != "" {
		event["sameAs"] = website
	}

	return event
}

func breadcrumbJSONLD(siteURL string, festival Festival) map[string]any {
	return map[string]any{
		"@context": "https://schema.org",
		"@type":    "BreadcrumbList",
		"itemListElement": []map[string]any{
			{"@type": "ListItem", "position": 1, "name": homeHeading, "item": siteURL + "/"},
			{"@type": "ListItem", "position": 2, "name": festival.Name, "item": siteURL + festivalPath(festival)},
		},
	}
}

func homeJSONLD(siteURL string, upcoming []Festival) map[string]any {
	items := make([]map[string]any, 0, len(upcoming))
	for i, festival := range upcoming {
		items = append(items, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"url":      siteURL + festivalPath(festival),
			"name":     festival.Name,
		})
	}

	return map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{
				"@type":       "WebSite",
				"@id":         siteURL + "/#website",
				"name":        siteName,
				"url":         siteURL + "/",
				"description": homeDescription,
				"inLanguage":  "fr-FR",
			},
			{
				"@type":           "ItemList",
				"name":            "Prochains festivals de bière en France",
				"itemListElement": items,
			},
		},
	}
}

func breweriesJSONLD(siteURL string, breweries []Brewery) map[string]any {
	items := make([]map[string]any, 0, len(breweries))
	for i, brewery := range breweries {
		item := map[string]any{
			"@type": "Brewery",
			"name":  brewery.Name,
		}
		if brewery.Description != "" {
			item["description"] = brewery.Description
		}
		if brewery.City != "" {
			item["address"] = map[string]any{
				"@type":           "PostalAddress",
				"addressLocality": brewery.City,
				"addressCountry":  "FR",
			}
		}
		if website := externalURL(brewery.Website); website != "" {
			item["url"] = website
		}
		if logo := absoluteURL(siteURL, brewery.Logo); logo != "" {
			item["logo"] = logo
		}
		items = append(items, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"item":     item,
		})
	}

	return map[string]any{
		"@context":        "https://schema.org",
		"@type":           "ItemList",
		"name":            breweriesTitle,
		"itemListElement": items,
	}
}
