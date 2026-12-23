package stats

import "sync"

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

// Snapshot JSON returned by stats
type Snapshot struct {
	MsgCount     int            `json:"message_count"`
	Users        int            `json:"distinct_users"`
	Bots         int            `json:"bots"`
	NonBots      int            `json:"non_bots"`
	ServerCounts map[string]int `json:"server_counts"`
}

// NewStats creates an empty Stats with its maps ready to use.
func NewStats() *Stats {
	return &Stats{
		serverCounts: make(map[string]int),
		users:        make(map[string]bool),
	}
}

// Snapshot takes a copy of the stats while holding the lock, so the caller
// can read it safely afterwards.
func (s *Stats) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	serverCounts := make(map[string]int, len(s.serverCounts))
	for key, value := range s.serverCounts {
		serverCounts[key] = value
	}

	return Snapshot{
		MsgCount:     s.msgCount,
		Users:        len(s.users),
		Bots:         s.bots,
		NonBots:      s.nonBots,
		ServerCounts: serverCounts,
	}
}

// Record adds one event to s. It's safe to call from multiple goroutines.
func (s *Stats) Record(change RecentChange) {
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
