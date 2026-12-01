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
var stats = Stats{
	serverCounts: make(map[string]int),
	users:        make(map[string]bool),
}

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

func statsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(stats.prepareResponse())
	if err != nil {
		log.Printf("Error: %v", err)
	}
}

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

func parse(line string) {
	if strings.HasPrefix(line, "data:") {
		payload := strings.TrimPrefix(line, "data:")

		var change RecentChange
		err := json.Unmarshal([]byte(payload), &change)
		if err != nil {
			log.Printf("Error parsing json: %v", err)
		} else {
			recordStats(change)
		}
	}

}

func recordStats(change RecentChange) {
	stats.mu.Lock()
	defer stats.mu.Unlock()

	stats.msgCount++
	if change.Bot {
		stats.bots++
	} else {
		stats.nonBots++
	}

	stats.users[change.User] = true
	if change.ServerURL != "" {
		stats.serverCounts[change.ServerURL]++
	}

}
