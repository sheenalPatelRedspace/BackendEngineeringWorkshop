package stats

import (
	"sync"
	"testing"
)

func TestRecordStats(t *testing.T) {

	// 1. create NewStats
	s := NewStats()

	// 2. slice of events
	events := []RecentChange{
		{
			Bot:       false,
			User:      "alice",
			ServerURL: "https://a.org",
		},
		{
			Bot:       true,
			User:      "robot",
			ServerURL: "https://a.org",
		},
		{
			Bot:       false,
			User:      "alice",
			ServerURL: "https://b.org",
		},
	}

	// 3. expected stats manually calculated
	expectedStats := Snapshot{
		MsgCount: 3,
		Users:    2,
		Bots:     1,
		NonBots:  2,
		ServerCounts: map[string]int{
			"https://a.org": 2,
			"https://b.org": 1,
		},
	}

	// 4. Record each event into the stats
	for _, event := range events {
		s.Record(event)
	}

	// 5. call Snapshot to take a copy of the stats
	gotStats := s.Snapshot()

	// 6. compare each values from what we got and what was expected
	if gotStats.MsgCount != expectedStats.MsgCount {
		t.Errorf("MsgCount: got %d, want %d", gotStats.MsgCount, expectedStats.MsgCount)
	}
	if gotStats.Users != expectedStats.Users {
		t.Errorf("Users: got %d, want %d", gotStats.Users, expectedStats.Users)
	}
	if gotStats.Bots != expectedStats.Bots {
		t.Errorf("Bots: got %d, want %d", gotStats.Bots, expectedStats.Bots)
	}
	if gotStats.NonBots != expectedStats.NonBots {
		t.Errorf("NonBots: got %d, want %d", gotStats.NonBots, expectedStats.NonBots)
	}
	if len(gotStats.ServerCounts) != len(expectedStats.ServerCounts) {
		t.Errorf("Number of distinct server: got %d, want %d", len(gotStats.ServerCounts), len(expectedStats.ServerCounts))

	}

	for url := range expectedStats.ServerCounts {
		if gotStats.ServerCounts[url] != expectedStats.ServerCounts[url] {
			t.Errorf("Server URL: %s got %d, want %d", url, gotStats.ServerCounts[url], expectedStats.ServerCounts[url])
		}
	}

}

// TestConcurrentAccess runs writers and readers at the same time.
// Run it with -race: the race detector only reports races that happen during the run.
func TestConcurrentAccess(t *testing.T) {
	const writers = 10
	const eventsPerWriter = 200

	s := NewStats()
	var wg sync.WaitGroup

	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < eventsPerWriter; j++ {
				s.Record(RecentChange{User: "user", ServerURL: "https://a.org"})
			}
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < 100; j++ {
			_ = s.Snapshot()
		}
	}()

	wg.Wait()

	got := s.Snapshot()
	if got.MsgCount != writers*eventsPerWriter {
		t.Errorf("MsgCount: got %d, want %d", got.MsgCount, writers*eventsPerWriter)
	}
}
