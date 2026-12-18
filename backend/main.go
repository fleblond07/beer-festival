package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	config := getConfig()

	db, err := NewDatabase(config.DatabaseURL, config.JWTSecret)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	log.Println("Successfully connected to Postgres")

	mux := http.NewServeMux()
	mux.HandleFunc(HealthPath, healthCheckHandler)
	mux.HandleFunc(FestivalsPath, makeFestivalsHandler(db, config.AllowedOrigins))
	mux.HandleFunc(CreateFestivalPath, makeCreateFestivalHandler(db, config.AllowedOrigins))
	mux.HandleFunc(FestivalsBreweriesPath, makeFestivalBreweriesHandler(db, config.AllowedOrigins))
	mux.HandleFunc(BreweriesPath, makeBreweriesHandler(db, config.AllowedOrigins))
	mux.HandleFunc(LoginPath, makeLoginHandler(db, config.AllowedOrigins))
	mux.HandleFunc(VerifyPath, makeVerifyHandler(db, config.AllowedOrigins))
	mux.HandleFunc(SuggestionsPath, makeSuggestionsHandler(db, config.AllowedOrigins, config.ScraperToken))
	mux.HandleFunc(SuggestionPathPrefix, makeReviewSuggestionHandler(db, config.AllowedOrigins))
	if len(config.ScraperToken) < MinScraperTokenLength {
		log.Println("SCRAPER_TOKEN is unset or shorter than 32 characters; scraper submissions are disabled")
	}

	handler := chainMiddleware(mux, requestIDMiddleware, metricsMiddleware, gzipMiddleware)

	server := &http.Server{
		Addr:         ":" + config.Port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Server starting on %s...", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Server shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}
