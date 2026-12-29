package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ConfigData holds the settings, read from environment variables.
type ConfigData struct {
	Port      string
	StreamURL string
	UserAgent string
}

// LoadConfig reads envFile (if it exists), then reads the settings from the
// environment. It fails if one of them is missing or empty.
func LoadConfig(envFile string) (ConfigData, error) {
	readEnvFile(envFile)

	cfg := ConfigData{
		Port:      os.Getenv("SERVER_PORT"),
		StreamURL: os.Getenv("WIKI_URL"),
		UserAgent: os.Getenv("WIKI_USER_AGENT"),
	}
	if strings.TrimSpace(cfg.Port) == "" || strings.TrimSpace(cfg.StreamURL) == "" || strings.TrimSpace(cfg.UserAgent) == "" {
		return cfg, fmt.Errorf("SERVER_PORT, WIKI_URL and WIKI_USER_AGENT must all be set")
	}

	// "7000" becomes ":7000", the form the HTTP server expects
	if !strings.Contains(cfg.Port, ":") {
		cfg.Port = ":" + cfg.Port
	}
	return cfg, nil
}

// readEnvFile sets each KEY=VALUE line as an environment variable, unless that
// variable is already set. "export " at the start of a line is ignored.
func readEnvFile(path string) {
	file, err := os.Open(path)
	if err != nil {
		return // no file: the environment alone is used
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimPrefix(strings.TrimSpace(scanner.Text()), "export ")
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"`)
		if _, set := os.LookupEnv(key); !set {
			_ = os.Setenv(key, value)
		}
	}
}
