package main

import (
	"net/url"
	"regexp"
	"strings"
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

func byID(c Candidate, existing []Existing) *Existing {
	if c.ExistingID == nil {
		return nil
	}
	for i := range existing {
		e := &existing[i]
		if e.ID == *c.ExistingID && (normalize(e.Name) == normalize(c.Name) || sameCity(e.City, c.City)) {
			return e
		}
	}
	return nil
}

func byName(c Candidate, existing []Existing) *Existing {
	name := normalize(c.Name)
	if name == "" {
		return nil
	}
	var matches []*Existing
	for i := range existing {
		if normalize(existing[i].Name) == name {
			matches = append(matches, &existing[i])
		}
	}
	for _, e := range matches {
		if sameCity(e.City, c.City) {
			return e
		}
	}
	if len(matches) == 1 {
		return matches[0]
	}
	return nil
}

func byWebsite(c Candidate, existing []Existing) *Existing {
	site := canonicalURL(c.Website)
	if site == "" {
		return nil
	}
	for i := range existing {
		if canonicalURL(existing[i].Website) == site && sameCity(existing[i].City, c.City) {
			return &existing[i]
		}
	}
	return nil
}

func findExisting(c Candidate, existing []Existing) *Existing {
	for _, find := range []func(Candidate, []Existing) *Existing{byID, byName, byWebsite} {
		if e := find(c, existing); e != nil {
			return e
		}
	}
	return nil
}
