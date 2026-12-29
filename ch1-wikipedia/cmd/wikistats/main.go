package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/sheenalPatelRedspace/BackendEngineeringWorkshop/ch1-wikipedia/internal/api"
	"github.com/sheenalPatelRedspace/BackendEngineeringWorkshop/ch1-wikipedia/internal/config"
	"github.com/sheenalPatelRedspace/BackendEngineeringWorkshop/ch1-wikipedia/internal/stats"
	"github.com/sheenalPatelRedspace/BackendEngineeringWorkshop/ch1-wikipedia/internal/stream"
)

// retryDelay is how long to wait before connecting to the stream again.
const retryDelay = 5 * time.Second

// idleTimeout is how long the stream may stay silent before we reconnect.
const idleTimeout = 30 * time.Second

// main starts the stream reader in the background, then starts the web server.
func main() {
	// read the settings from the environment, and from .env if it exists
	configData, err := config.LoadConfig(".env")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	st := stats.NewStats()

	// run the stream reader in its own goroutine so it doesn't block the server
	go stream.ConsumeStream(context.Background(), configData.StreamURL, configData.UserAgent, st, retryDelay, idleTimeout)

	log.Printf("Starting server on %s", configData.Port)

	err = http.ListenAndServe(configData.Port, newHandler(st))
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
}

// newHandler registers the /status and /stats endpoints.
func newHandler(st *stats.Stats) http.Handler {
	mux := http.NewServeMux()

	// register /status endpoint
	mux.HandleFunc("/status", api.StatusHandler)

	// register /stats endpoint
	mux.Handle("/stats", api.StatsHandler(st))

	return mux
}
