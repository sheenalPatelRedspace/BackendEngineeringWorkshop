package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
)

// RecentChange is the single event from Wikimedia events fetched
type RecentChange struct {
	// The json tags map Wikimedia's field names to ours. Fields we don't list are ignored.
	Bot       bool   `json:"bot"`
	User      string `json:"user"`
	ServerURL string `json:"server_url"`
}

// Stats holds the live data counters built from the events.
type Stats struct {
	// mu guards the fields below
	mu           sync.Mutex
	msgCount     int
	users        map[string]bool
	bots         int
	nonBots      int
	serverCounts map[string]int
}

// stats is the shared instance. maps should be initialized before writing to it.
var stats = newStats()

// newStats creates an empty Stats with its maps ready to use.
func newStats() *Stats {
	return &Stats{
		serverCounts: make(map[string]int),
		users:        make(map[string]bool),
	}
}

// statusHandler replies with a short message to show the server is running.
func statusHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hi there, from server!")
}

// RespStats JSON returned by stats
type RespStats struct {
	MsgCount     int            `json:"message_count"`
	Users        int            `json:"distinct_users"`
	Bots         int            `json:"bots"`
	NonBots      int            `json:"non_bots"`
	ServerCounts map[string]int `json:"server_counts"`
}

// statsHandler replies with the current stats as JSON.
func statsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(stats.prepareResponse())
	if err != nil {
		log.Printf("Error: %v", err)
	}
}

// prepareResponse takes a copy of the stats while holding the lock, so the caller
// can read it safely afterwards.
func (s *Stats) prepareResponse() RespStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	serverCounts := make(map[string]int, len(s.serverCounts))
	for key, value := range s.serverCounts {
		serverCounts[key] = value
	}

	return RespStats{
		MsgCount:     s.msgCount,
		Users:        len(s.users),
		Bots:         s.bots,
		NonBots:      s.nonBots,
		ServerCounts: serverCounts,
	}
}

// main starts the stream reader in the background, then starts the web server.
func main() {
	// run the stream reader in its own goroutine so it doesn't block the server
	go fetchWikipediaUrl()

	// register /status endpoint
	http.HandleFunc("/status", statusHandler)

	// register /stats endpoint
	http.HandleFunc("/stats", statsHandler)

	port := ":7000"
	log.Printf("Starting server on %s", port)

	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
}

// fetchWikipediaUrl connects to the Wikimedia stream and reads it line by line.
func fetchWikipediaUrl() {
	url := "https://stream.wikimedia.org/v2/stream/recentchange"

	//1. build the request in memory
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	req.Header.Set("User-Agent", "BackendWorkshopWikiApp/1.0 (backendworkshop@email.com)")

	//2. send actual request and fetch the response
	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {

		//3. read the response
		scanner := bufio.NewScanner(resp.Body)

		for scanner.Scan() {
			line := scanner.Text()
			if line != "" {
				parse(line)
			}
		}

		scanErr := scanner.Err()
		if scanErr != nil {
			log.Printf("Stream stopped due to an error: %v", scanErr)
		} else {
			log.Println("Stream closed by server.")
		}
	} else {
		log.Println("status code fetched", resp.Status)
	}

}

// parse reads one line from the stream. If it is a data line, it turns the JSON
// into a RecentChange and records it.
func parse(line string) {
	if strings.HasPrefix(line, "data:") {
		payload := strings.TrimPrefix(line, "data:")

		var change RecentChange
		err := json.Unmarshal([]byte(payload), &change)
		if err != nil {
			log.Printf("Error parsing json: %v", err)
		} else {
			stats.recordStats(change)
		}
	}

}

// recordStats adds one event to s. It's safe to call from multiple goroutines.
func (s *Stats) recordStats(change RecentChange) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.msgCount++
	if change.Bot {
		s.bots++
	} else {
		s.nonBots++
	}

	s.users[change.User] = true
	if change.ServerURL != "" {
		s.serverCounts[change.ServerURL]++
	}

}
