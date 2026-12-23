package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// ConfigData maps keys from config.json file
type ConfigData struct {
	// The json tags map Config file's field names to ours. Fields we don't list are ignored.
	Port      string `json:"port"`
	StreamURL string `json:"stream_url"`
	UserAgent string `json:"user_agent"`
}

// LoadConfig reads the config file and fails if a value is missing or empty.
func LoadConfig(fileName string) (ConfigData, error) {

	var configData ConfigData

	// open the file given by the -config flag.
	file, err := os.Open(fileName)
	if err != nil {
		return configData, err
	}
	defer file.Close()

	err = json.NewDecoder(file).Decode(&configData)
	if err != nil {
		return configData, err
	}

	var missing []string
	if strings.TrimSpace(configData.Port) == "" {
		missing = append(missing, "port")
	}
	if strings.TrimSpace(configData.StreamURL) == "" {
		missing = append(missing, "stream_url")
	}
	if strings.TrimSpace(configData.UserAgent) == "" {
		missing = append(missing, "user_agent")
	}
	if len(missing) > 0 {
		return configData, fmt.Errorf("missing or empty config values: %s", strings.Join(missing, ", "))
	}

	return configData, nil
}
