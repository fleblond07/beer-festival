package main

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	dateLayout      = "2006-01-02"
	maxNameLength   = 200
	maxDescription  = 500
	maxFestivalDays = 10
)

type Limits struct {
	Today         time.Time
	Horizon       time.Time
	MinConfidence float64
}

func webURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func clean(c Candidate) Candidate {
	c.Name = oneLine(c.Name)
	c.Description = truncate(oneLine(c.Description), maxDescription)
	c.City = oneLine(c.City)
	c.Website = strings.TrimSpace(c.Website)
	c.Image = strings.TrimSpace(c.Image)
	c.SourceURL = strings.TrimSpace(c.SourceURL)
	if c.Website != "" && !webURL(c.Website) {
		c.Website = ""
	}
	if c.Image != "" && !webURL(c.Image) {
		c.Image = ""
	}
	return c
}

func validate(c Candidate, limits Limits) []string {
	var problems []string
	if c.Name == "" {
		problems = append(problems, "no name")
	} else if len([]rune(c.Name)) > maxNameLength {
		problems = append(problems, "name too long")
	}
	if c.City == "" {
		problems = append(problems, "no city")
	}
	if !webURL(c.SourceURL) {
		problems = append(problems, "no source page")
	}
	if c.Confidence < limits.MinConfidence {
		problems = append(problems, fmt.Sprintf("low confidence %.0f%%", c.Confidence*100))
	}
	start, startErr := time.Parse(dateLayout, c.StartDate)
	end, endErr := time.Parse(dateLayout, c.EndDate)
	if startErr != nil || endErr != nil {
		return append(problems, "invalid dates")
	}
	if end.Before(start) {
		problems = append(problems, "ends before it starts")
	}
	if end.Sub(start) >= maxFestivalDays*24*time.Hour {
		problems = append(problems, fmt.Sprintf("lasts more than %d days", maxFestivalDays))
	}
	if end.Before(limits.Today) {
		problems = append(problems, "already over")
	}
	if !start.Before(limits.Horizon) {
		problems = append(problems, "too far ahead")
	}
	return problems
}
