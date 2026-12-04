package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"
)

type config struct {
	Port     string
	APIURL   string
	SiteURL  string
	DistDir  string
	CacheTTL time.Duration
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func loadConfig() config {
	return config{
		Port:     getEnv("PORT", "1338"),
		APIURL:   strings.TrimRight(getEnv("API_URL", "http://localhost:1337"), "/"),
		SiteURL:  strings.TrimRight(getEnv("SITE_URL", "https://festival-biere.fr"), "/"),
		DistDir:  getEnv("DIST_DIR", "dist"),
		CacheTTL: 5 * time.Minute,
	}
}

func main() {
	cfg := loadConfig()

	handler, err := newSite(cfg.SiteURL, os.DirFS(cfg.DistDir), newAPIClient(cfg.APIURL, cfg.CacheTTL), time.Now)
	if err != nil {
		log.Fatalf("Failed to initialize site: %v", err)
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("Web server listening on %s (API %s, site %s)", server.Addr, cfg.APIURL, cfg.SiteURL)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Web server forced to shutdown: %v", err)
	}
}
