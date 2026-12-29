package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sheenalPatelRedspace/BackendEngineeringWorkshop/ch1-wikipedia/internal/stats"
)

// fakeReader returns fixed values, so the handler test does not depend on real counting.
type fakeReader struct {
	snap stats.Snapshot
}

func (f fakeReader) Snapshot() stats.Snapshot {
	return f.snap
}

func TestStatusHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/status", nil)
	rec := httptest.NewRecorder()

	StatusHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Body.String(), "Hi there, from server!"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestStatsHandler(t *testing.T) {
	reader := fakeReader{snap: stats.Snapshot{
		MsgCount:     3,
		Users:        2,
		Bots:         1,
		NonBots:      2,
		ServerCounts: map[string]int{"https://a.org": 2},
	}}

	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	rec := httptest.NewRecorder()

	StatsHandler(reader).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var got stats.Snapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body is not valid JSON: %v", err)
	}
	if got.MsgCount != 3 || got.Users != 2 || got.Bots != 1 || got.NonBots != 2 {
		t.Errorf("decoded counts = %+v, want the fake's values", got)
	}
	if got.ServerCounts["https://a.org"] != 2 {
		t.Errorf("server count = %d, want 2", got.ServerCounts["https://a.org"])
	}
}
