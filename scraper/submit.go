package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const maxSubmitBatch = 200

type suggestion struct {
	Brewery     bool    `json:"brewery,omitempty"`
	FestivalID  *int64  `json:"festival_id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
	City        string  `json:"city"`
	Region      string  `json:"region"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Image       string  `json:"image"`
	Website     string  `json:"website"`
	SourceURL   string  `json:"source_url"`
	Confidence  float64 `json:"confidence"`
}

type Submitted struct {
	Created int `json:"created"`
	Skipped int `json:"skipped"`
}

func toSuggestion(p Proposal) suggestion {
	return suggestion{
		Brewery: p.Brewery, FestivalID: p.ExistingID, Name: p.Name, Description: p.Description, StartDate: p.StartDate, EndDate: p.EndDate,
		City: p.City, Region: p.Region, Latitude: p.Latitude, Longitude: p.Longitude,
		Image: p.Image, Website: p.Website, SourceURL: p.SourceURL, Confidence: p.Confidence,
	}
}

func submit(ctx context.Context, client *http.Client, base, token string, proposals []Proposal) (Submitted, error) {
	var total Submitted
	if token == "" {
		return total, errors.New("SCRAPER_TOKEN is not set")
	}
	for i := 0; i < len(proposals); i += maxSubmitBatch {
		batch := proposals[i:min(i+maxSubmitBatch, len(proposals))]
		items := make([]suggestion, len(batch))
		for k, p := range batch {
			items[k] = toSuggestion(p)
		}
		body, err := json.Marshal(map[string][]suggestion{"suggestions": items})
		if err != nil {
			return total, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(base, "/")+"/api/suggestions", bytes.NewReader(body))
		if err != nil {
			return total, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := client.Do(req)
		if err != nil {
			return total, fmt.Errorf("submit: %w", err)
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return total, fmt.Errorf("submit returned %s: %s", resp.Status, truncate(strings.TrimSpace(string(raw)), 300))
		}
		var result Submitted
		if err := json.Unmarshal(raw, &result); err != nil {
			return total, fmt.Errorf("submit returned invalid JSON: %w", err)
		}
		total.Created += result.Created
		total.Skipped += result.Skipped
	}
	return total, nil
}
