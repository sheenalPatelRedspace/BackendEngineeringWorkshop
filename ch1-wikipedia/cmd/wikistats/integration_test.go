package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sheenalPatelRedspace/BackendEngineeringWorkshop/ch1-wikipedia/internal/config"
	"github.com/sheenalPatelRedspace/BackendEngineeringWorkshop/ch1-wikipedia/internal/stats"
	"github.com/sheenalPatelRedspace/BackendEngineeringWorkshop/ch1-wikipedia/internal/stream"
)

// The events the fake Wikimedia stream sends on its first connection.
const fakeStream = `event: message
data: {"bot": true, "user": "robot", "server_url": "https://en.wikipedia.org"}

data: {"bot": false, "user": "alice", "server_url": "https://en.wikipedia.org"}

data: {"bot": false, "user": "bob", "server_url": "https://commons.wikimedia.org"}

`

// TestIntegration runs the real config loader, stream reader and HTTP handlers together.
// The fake stream replaces Wikimedia, so the test never touches the network.
func TestIntegration(t *testing.T) {
	var connections atomic.Int32
	var seenUserAgent atomic.Value

	// fake Wikimedia: sends the events on the first connection only, then nothing
	fakeWikimedia := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenUserAgent.Store(r.UserAgent())
		if connections.Add(1) == 1 {
			w.Write([]byte(fakeStream))
		}
	}))
	defer fakeWikimedia.Close()

	// config file pointing at the fake stream
	configPath := filepath.Join(t.TempDir(), "config.json")
	configJSON := `{"port": ":7000", "stream_url": "` + fakeWikimedia.URL + `", "user_agent": "integration-test/1.0"}`
	if err := os.WriteFile(configPath, []byte(configJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}

	// the real wiring: stats, stream reader, and HTTP handlers
	st := stats.NewStats()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		stream.ConsumeStream(ctx, cfg.StreamURL, cfg.UserAgent, st, time.Millisecond)
	}()

	server := httptest.NewServer(newHandler(st))
	defer server.Close()

	// poll /stats over real HTTP until the three events have arrived
	var snap stats.Snapshot
	deadline := time.Now().Add(2 * time.Second)
	for {
		resp, err := http.Get(server.URL + "/stats")
		if err != nil {
			t.Fatalf("GET /stats: %v", err)
		}
		err = json.NewDecoder(resp.Body).Decode(&snap)
		resp.Body.Close()
		if err != nil {
			t.Fatalf("decode /stats: %v", err)
		}
		if snap.MsgCount >= 3 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out: message_count = %d, want 3", snap.MsgCount)
		}
		time.Sleep(5 * time.Millisecond)
	}

	cancel()
	<-done

	if snap.MsgCount != 3 {
		t.Errorf("message_count = %d, want 3", snap.MsgCount)
	}
	if snap.Bots != 1 || snap.NonBots != 2 {
		t.Errorf("bots/non_bots = %d/%d, want 1/2", snap.Bots, snap.NonBots)
	}
	if snap.Users != 3 {
		t.Errorf("distinct_users = %d, want 3", snap.Users)
	}
	if snap.ServerCounts["https://en.wikipedia.org"] != 2 || snap.ServerCounts["https://commons.wikimedia.org"] != 1 {
		t.Errorf("server_counts = %v, want en:2 commons:1", snap.ServerCounts)
	}
	if ua, _ := seenUserAgent.Load().(string); ua != "integration-test/1.0" {
		t.Errorf("User-Agent sent = %q, want integration-test/1.0", ua)
	}
}
