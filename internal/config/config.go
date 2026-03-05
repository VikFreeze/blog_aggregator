package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

// Config represents the JSON configuration file.
// All fields are exported so that callers can read them directly.
type Config struct {
	DBUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

// getConfigFilePath returns the absolute path to ~/.gatorconfig.json.
func getConfigFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, configFileName), nil
}

// Read loads the configuration file from the user's home directory.
// It returns a pointer to a Config and an error if any part of the
// operation fails (file missing, unreadable, bad JSON, etc.).
func Read() (*Config, error) {
	path, err := getConfigFilePath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// SetUser sets the CurrentUserName field of the Config and writes
// the updated configuration back to ~/.gatorconfig.json.
// It returns an error if writing fails.
func (c *Config) SetUser(name string) error {
	c.CurrentUserName = name
	return c.write()
}

// write serialises the Config to JSON and writes it to the config file.
// It is a helper method called by SetUser. The file is written with
// 0644 permissions.
func (c *Config) write() error {
	path, err := getConfigFilePath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
