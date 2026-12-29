package stream

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sheenalPatelRedspace/BackendEngineeringWorkshop/ch1-wikipedia/internal/stats"
)

// fakeRecorder keeps every event it receives.
type fakeRecorder struct {
	mu     sync.Mutex
	events []stats.RecentChange
}

func (f *fakeRecorder) Record(change stats.RecentChange) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, change)
}

func (f *fakeRecorder) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.events)
}

const aliceLine = `data: {"bot": false, "user": "alice", "server_url": "https://a.org"}` + "\n\n"

func TestParseLine(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		wantOK   bool
		wantUser string
		wantErr  bool
	}{
		{name: "data line", line: aliceLine, wantOK: true, wantUser: "alice"},
		{name: "event line is skipped", line: "event: message", wantOK: false},
		{name: "bad json", line: "data: {not json", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			change, ok, err := parseLine(tt.line)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if ok != tt.wantOK {
				t.Errorf("ok = %v, want %v", ok, tt.wantOK)
			}
			if tt.wantOK && change.User != tt.wantUser {
				t.Errorf("User = %q, want %q", change.User, tt.wantUser)
			}
		})
	}
}

// waitFor polls cond until it is true or two seconds pass.
func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for condition")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// startConsume runs ConsumeStream in a goroutine.
func startConsume(url string, rec Recorder, idleTimeout time.Duration) (context.CancelFunc, <-chan struct{}) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		ConsumeStream(ctx, url, "test-agent", rec, time.Millisecond, idleTimeout)
	}()
	return cancel, done
}

func TestConsumeStreamIdleTimeout(t *testing.T) {
	var hits atomic.Int32

	// each connection sends one event, then goes silent and stays open
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Write([]byte(aliceLine))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()

	rec := &fakeRecorder{}
	cancel, done := startConsume(server.URL, rec, 50*time.Millisecond)

	// the silent connection must be dropped and a new one made
	waitFor(t, func() bool { return hits.Load() >= 2 })
	cancel()
	<-done
}

func TestConsumeStreamReconnects(t *testing.T) {
	var hits atomic.Int32

	// each connection sends one event and then closes
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Write([]byte(aliceLine))
	}))
	defer server.Close()

	rec := &fakeRecorder{}
	cancel, done := startConsume(server.URL, rec, time.Second)

	waitFor(t, func() bool { return rec.count() >= 2 })
	cancel()
	<-done

	if hits.Load() < 2 {
		t.Errorf("connections = %d, want at least 2", hits.Load())
	}
}

func TestConsumeStreamRetriesAfterBadStatus(t *testing.T) {
	var hits atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			http.Error(w, "busy", http.StatusInternalServerError)
			return
		}
		w.Write([]byte(aliceLine))
	}))
	defer server.Close()

	rec := &fakeRecorder{}
	cancel, done := startConsume(server.URL, rec, time.Second)

	waitFor(t, func() bool { return rec.count() >= 1 })
	cancel()
	<-done

	if hits.Load() < 2 {
		t.Errorf("connections = %d, want at least 2", hits.Load())
	}
}
