package main

import "testing"

func TestRecordStats(t *testing.T) {

	// 1. create newStats
	s := newStats()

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
	expectedStats := RespStats{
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
		s.recordStats(event)
	}

	// 5. call prepareResponse to take a snapshot and prepare a response
	gotStats := s.prepareResponse()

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
