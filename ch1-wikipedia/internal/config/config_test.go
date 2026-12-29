package config

import (
	"os"
	"path/filepath"
	"testing"
)

// clearSettings unsets the three settings for one test. t.Setenv restores the
// old values when the test ends.
func clearSettings(t *testing.T) {
	t.Helper()
	for _, name := range []string{"SERVER_PORT", "WIKI_URL", "WIKI_USER_AGENT"} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
}

// writeEnvFile writes content to a temp .env file and returns its path.
func writeEnvFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name:    "all set in file, with export and quotes",
			content: "export SERVER_PORT=7000\nexport WIKI_URL=https://example.org\nexport WIKI_USER_AGENT=\"test/1.0\"\n",
		},
		{
			name:    "port missing",
			content: "WIKI_URL=https://example.org\nWIKI_USER_AGENT=test/1.0\n",
			wantErr: true,
		},
		{
			name:    "url empty",
			content: "SERVER_PORT=7000\nWIKI_URL=\nWIKI_USER_AGENT=test/1.0\n",
			wantErr: true,
		},
		{
			name:    "user agent blank",
			content: "SERVER_PORT=7000\nWIKI_URL=https://example.org\nWIKI_USER_AGENT=\"  \"\n",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearSettings(t)
			_, err := LoadConfig(writeEnvFile(t, tt.content))
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadConfigValues(t *testing.T) {
	clearSettings(t)
	cfg, err := LoadConfig(writeEnvFile(t, "SERVER_PORT=7000\nWIKI_URL=https://example.org\nWIKI_USER_AGENT=\"test/1.0\"\n"))
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.Port != ":7000" {
		t.Errorf("Port = %q, want :7000", cfg.Port)
	}
	if cfg.StreamURL != "https://example.org" {
		t.Errorf("StreamURL = %q", cfg.StreamURL)
	}
	if cfg.UserAgent != "test/1.0" {
		t.Errorf("UserAgent = %q, want test/1.0 without quotes", cfg.UserAgent)
	}
}

func TestLoadConfigEnvironmentWinsOverFile(t *testing.T) {
	clearSettings(t)
	t.Setenv("SERVER_PORT", "9000")

	cfg, err := LoadConfig(writeEnvFile(t, "SERVER_PORT=7000\nWIKI_URL=https://example.org\nWIKI_USER_AGENT=test/1.0\n"))
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.Port != ":9000" {
		t.Errorf("Port = %q, want :9000 from the environment", cfg.Port)
	}
}
