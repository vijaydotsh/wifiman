package config

import (
	"os"
	"path/filepath"
)

// Config holds application configuration
type Config struct {
	Debug       bool
	ConfigDir   string
	IwdSocketPath string
}

// Load creates and returns configuration with defaults and environment overrides
func Load() (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	configDir := filepath.Join(homeDir, ".config", "wifiman")
	
	return &Config{
		Debug:         os.Getenv("WIFIMAN_DEBUG") == "1",
		ConfigDir:     configDir,
		IwdSocketPath: "/var/run/iwd",
	}, nil
}

// EnsureConfigDir creates the configuration directory if it doesn't exist
func (c *Config) EnsureConfigDir() error {
	return os.MkdirAll(c.ConfigDir, 0755)
}
