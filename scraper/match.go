package main

import (
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
)

var (
	accents = strings.NewReplacer(
		"à", "a", "â", "a", "ä", "a", "á", "a",
		"é", "e", "è", "e", "ê", "e", "ë", "e",
		"î", "i", "ï", "i", "í", "i",
		"ô", "o", "ö", "o", "ó", "o",
		"ù", "u", "û", "u", "ü", "u", "ú", "u",
		"ç", "c", "ÿ", "y", "œ", "oe", "æ", "ae",
	)
	yearWord    = regexp.MustCompile(`\b(19|20)[0-9]{2}\b`)
	editionWord = regexp.MustCompile(`\b[0-9]+ ?(e|eme|er|ere) edition\b`)
)

func normalize(s string) string {
	s = accents.Replace(strings.ToLower(s))
	s = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return ' '
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	s = editionWord.ReplaceAllString(s, " ")
	s = yearWord.ReplaceAllString(s, " ")
	return strings.Join(strings.Fields(s), " ")
}

func canonicalURL(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" {
		return ""
	}
	host := strings.TrimPrefix(strings.ToLower(parsed.Hostname()), "www.")
	path := strings.TrimRight(strings.ToLower(parsed.EscapedPath()), "/")
	return host + path
}

func sameCity(a, b string) bool {
	na, nb := normalize(a), normalize(b)
	return na != "" && na == nb
}

// A recheck ID can refer to an older year. Prefer the actual dated listing.
func edition(c Candidate, existing []Existing, today time.Time) *Existing {
	start, _ := time.Parse(dateLayout, c.StartDate)
	end, _ := time.Parse(dateLayout, c.EndDate)
	var correction *Existing
	matches := 0
	for i := range existing {
		e := &existing[i]
		if !sameSeries(*e, c.Name, c.City, c.Website) {
			continue
		}
		if e.StartDate.Equal(start) && e.EndDate.Equal(end) {
			return e
		}
		if !e.EndDate.Before(today) && start.Year() == e.StartDate.Year() && sameCity(e.City, c.City) && normalize(c.Name) == normalize(e.Name) {
			correction = e
			matches++
		}
	}
	if matches == 1 {
		return correction
	}
	return nil
}

func sameSeries(e Existing, name, city, site string) bool {
	named := normalize(e.Name) == normalize(name)
	linked := canonicalURL(site) != "" && canonicalURL(e.Website) == canonicalURL(site)
	return (named || linked) && (sameCity(e.City, city) || named && linked)
}

func dueForRecheck(e Existing, list []Existing, today time.Time) bool {
	if !e.EndDate.Before(today) {
		return false
	}
	for _, next := range list {
		if next.StartDate.After(e.StartDate) && sameSeries(e, next.Name, next.City, next.Website) {
			return false
		}
	}
	return true
}

func hasSuccessor(e Existing, list []Proposal) bool {
	for _, next := range list {
		if sameSeries(e, next.Name, next.City, next.Website) {
			return true
		}
	}
	return false
}
