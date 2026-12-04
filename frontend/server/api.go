package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

const maxAPIResponseBytes = 10 << 20

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Festival struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	Description  string    `json:"description"`
	StartDate    time.Time `json:"startDate"`
	EndDate      time.Time `json:"endDate"`
	City         string    `json:"city"`
	Region       string    `json:"region"`
	Location     Location  `json:"location"`
	Image        string    `json:"image"`
	Website      string    `json:"website"`
	BreweryCount int       `json:"breweryCount"`
}

type Brewery struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	City        string `json:"city"`
	Website     string `json:"website"`
	Logo        string `json:"logo"`
}

type dataSource interface {
	Festivals(ctx context.Context) ([]Festival, error)
	Breweries(ctx context.Context) ([]Brewery, error)
	FestivalBreweries(ctx context.Context, festivalID int64) ([]Brewery, error)
}

type cacheEntry struct {
	body      []byte
	fetchedAt time.Time
}

type apiClient struct {
	baseURL string
	client  *http.Client
	ttl     time.Duration
	now     func() time.Time

	mu    sync.Mutex
	cache map[string]cacheEntry
}

func newAPIClient(baseURL string, ttl time.Duration) *apiClient {
	return &apiClient{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 5 * time.Second},
		ttl:     ttl,
		now:     time.Now,
		cache:   map[string]cacheEntry{},
	}
}

func (c *apiClient) Festivals(ctx context.Context) ([]Festival, error) {
	var festivals []Festival
	if err := c.getJSON(ctx, "/api/festivals", &festivals); err != nil {
		return nil, err
	}
	return festivals, nil
}

func (c *apiClient) Breweries(ctx context.Context) ([]Brewery, error) {
	var breweries []Brewery
	if err := c.getJSON(ctx, "/api/breweries", &breweries); err != nil {
		return nil, err
	}
	return breweries, nil
}

func (c *apiClient) FestivalBreweries(ctx context.Context, festivalID int64) ([]Brewery, error) {
	var breweries []Brewery
	if err := c.getJSON(ctx, fmt.Sprintf("/api/festivals/%d/breweries", festivalID), &breweries); err != nil {
		return nil, err
	}
	return breweries, nil
}

func (c *apiClient) getJSON(ctx context.Context, path string, target any) error {
	body, err := c.fetch(ctx, path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}

func (c *apiClient) fetch(ctx context.Context, path string) ([]byte, error) {
	c.mu.Lock()
	entry, cached := c.cache[path]
	c.mu.Unlock()

	if cached && c.now().Sub(entry.fetchedAt) < c.ttl {
		return entry.body, nil
	}

	body, err := c.request(ctx, path)
	if err != nil {
		if cached {
			log.Printf("API request %s failed, serving cached response: %v", path, err)
			return entry.body, nil
		}
		return nil, err
	}

	c.mu.Lock()
	c.cache[path] = cacheEntry{body: body, fetchedAt: c.now()}
	c.mu.Unlock()

	return body, nil
}

func (c *apiClient) request(ctx context.Context, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: unexpected status %d", path, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxAPIResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", path, err)
	}
	if !json.Valid(body) {
		return nil, errors.New("GET " + path + ": invalid JSON response")
	}

	return body, nil
}
