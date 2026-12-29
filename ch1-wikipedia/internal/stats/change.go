package stats

// RecentChange is the single event from Wikimedia events fetched
type RecentChange struct {
	// The json tags map Wikimedia's field names to ours. Fields we don't list are ignored.
	Bot       bool   `json:"bot"`
	User      string `json:"user"`
	ServerURL string `json:"server_url"`
}
