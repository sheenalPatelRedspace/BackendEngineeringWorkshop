package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name:    "all values set",
			content: `{"port": ":7000", "stream_url": "https://example.org/stream", "user_agent": "test/1.0"}`,
		},
		{
			name:    "port missing",
			content: `{"stream_url": "https://example.org/stream", "user_agent": "test/1.0"}`,
			wantErr: true,
		},
		{
			name:    "stream_url empty",
			content: `{"port": ":7000", "stream_url": "", "user_agent": "test/1.0"}`,
			wantErr: true,
		},
		{
			name:    "user_agent blank",
			content: `{"port": ":7000", "stream_url": "https://example.org/stream", "user_agent": "   "}`,
			wantErr: true,
		},
		{
			name:    "invalid json",
			content: `{"port": `,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}

			_, err := LoadConfig(path)
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	_, err := LoadConfig(filepath.Join(t.TempDir(), "does-not-exist.json"))
	if err == nil {
		t.Error("LoadConfig() on a missing file: expected an error, got nil")
	}
}
