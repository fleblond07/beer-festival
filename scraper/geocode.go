package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

const defaultGeocoder = "https://data.geopf.fr/geocodage"

var errCityNotFound = errors.New("city not found in France")

type Geocoder struct {
	Client   *http.Client
	BaseURL  string
	MinScore float64
	mu       sync.Mutex
	cache    map[string]*Place
}

type geocodeResponse struct {
	Features []struct {
		Geometry struct {
			Coordinates []float64 `json:"coordinates"`
		} `json:"geometry"`
		Properties struct {
			Name    string  `json:"name"`
			Context string  `json:"context"`
			Score   float64 `json:"score"`
		} `json:"properties"`
	} `json:"features"`
}

func (g *Geocoder) Lookup(ctx context.Context, city string) (*Place, error) {
	key := normalize(city)
	if key == "" {
		return nil, errCityNotFound
	}
	g.mu.Lock()
	if g.cache == nil {
		g.cache = map[string]*Place{}
	}
	cached, ok := g.cache[key]
	g.mu.Unlock()
	if ok {
		if cached == nil {
			return nil, errCityNotFound
		}
		return cached, nil
	}
	place, err := g.fetch(ctx, city)
	if err != nil && !errors.Is(err, errCityNotFound) {
		return nil, err
	}
	g.mu.Lock()
	g.cache[key] = place
	g.mu.Unlock()
	return place, err
}

func (g *Geocoder) fetch(ctx context.Context, city string) (*Place, error) {
	query := url.Values{"q": {city}, "type": {"municipality"}, "limit": {"1"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(g.BaseURL, "/")+"/search?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := g.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("geocoder: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geocoder returned %s", resp.Status)
	}
	var body geocodeResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
		return nil, fmt.Errorf("geocoder returned invalid JSON: %w", err)
	}
	if len(body.Features) == 0 {
		return nil, errCityNotFound
	}
	feature := body.Features[0]
	if feature.Properties.Score < g.MinScore || len(feature.Geometry.Coordinates) != 2 {
		return nil, errCityNotFound
	}
	return &Place{
		City:      feature.Properties.Name,
		Region:    regionFromContext(feature.Properties.Context),
		Longitude: feature.Geometry.Coordinates[0],
		Latitude:  feature.Geometry.Coordinates[1],
	}, nil
}

func regionFromContext(context string) string {
	parts := strings.Split(context, ",")
	if len(parts) < 3 {
		return ""
	}
	return strings.TrimSpace(parts[len(parts)-1])
}
