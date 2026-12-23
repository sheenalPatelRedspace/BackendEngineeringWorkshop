package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/sheenalPatelRedspace/BackendEngineeringWorkshop/ch1-wikipedia/internal/stats"
)

// statsReader can only read a snapshot of the stats, not change them.
type statsReader interface {
	Snapshot() stats.Snapshot
}

// StatusHandler replies with a short message to show the server is running.
func StatusHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hi there, from server!")
}

// StatsHandler replies with the current stats as JSON.
func StatsHandler(reader statsReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		err := json.NewEncoder(w).Encode(reader.Snapshot())
		if err != nil {
			log.Printf("Error: %v", err)
		}
	}
}
