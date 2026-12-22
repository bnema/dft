// Package config reads the settings of dft.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"bnema.dev/kvconf"
)

const (
	appName        = "dft"
	defaultHistory = 10
)

// Config holds the settings.
type Config struct {
	// Dir is where the lists are.
	Dir kvconf.Path `kv:"dir"`
	// History bounds how many previous lists are looked at.
	History int `kv:"history" min:"0"`
}

// SetDefaults implements kvconf.Defaulter.
func (c *Config) SetDefaults() { c.History = defaultHistory }

// Load reads the optional config file. A mistake in it is an error, so
// that a mistyped dir never sends tasks to another directory.
func Load() (*Config, error) {
	path, err := kvconf.DefaultPath(appName, "config")
	if err != nil {
		return nil, fmt.Errorf("find config: %w", err)
	}
	cfg, _, err := kvconf.Load[Config](path, kvconf.Options{Strict: true})
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	if cfg.Dir == "" {
		dir, err := defaultDataDir()
		if err != nil {
			return nil, err
		}
		cfg.Dir = kvconf.Path(dir)
	}
	return cfg, nil
}

func defaultDataDir() (string, error) {
	if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
		return filepath.Join(dir, appName), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find data directory: %w", err)
	}
	return filepath.Join(home, ".local", "share", appName), nil
}
