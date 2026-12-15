// Package config reads the service settings from environment variables.
package config

import (
	"fmt"
	"os"
	"time"
)

// Config holds the service settings.
type Config struct {
	// Listen is the address the HTTP server binds to, such as ":8080".
	Listen string
	// LibraryDir is the folder that holds the Library Folders; created at start if missing.
	LibraryDir string
	// DataDir is a writable folder for the Library index and caches.
	DataDir string
	// ScanInterval is how often every Library is rescanned; 0 scans only at start.
	ScanInterval time.Duration
	// MetubeURL is the metube that does Playlist Imports (ADR 0009); empty turns them off.
	MetubeURL string
}

// FromEnv builds a Config from AUBOO_* environment variables, with defaults
// that match the Docker image.
func FromEnv(getenv func(string) string) (Config, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	c := Config{
		Listen:     envOr(getenv, "AUBOO_LISTEN", ":8080"),
		LibraryDir: envOr(getenv, "AUBOO_LIBRARY_DIR", "/library"),
		DataDir:    envOr(getenv, "AUBOO_DATA_DIR", "/data"),
		MetubeURL:  getenv("AUBOO_METUBE_URL"),
	}
	interval := envOr(getenv, "AUBOO_SCAN_INTERVAL", "30m")
	d, err := time.ParseDuration(interval)
	if err != nil || d < 0 {
		return Config{}, fmt.Errorf("AUBOO_SCAN_INTERVAL must be a duration such as 30m or 0, got %q", interval)
	}
	c.ScanInterval = d
	if c.LibraryDir == c.DataDir {
		return Config{}, fmt.Errorf("AUBOO_LIBRARY_DIR and AUBOO_DATA_DIR must differ (both %q)", c.LibraryDir)
	}
	return c, nil
}

func envOr(getenv func(string) string, key, def string) string {
	if v := getenv(key); v != "" {
		return v
	}
	return def
}
