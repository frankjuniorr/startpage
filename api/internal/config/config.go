// Package config reads the API settings from the environment.
package config

import (
	"errors"
	"os"
	"time"
)

// Config holds everything the API needs to start.
type Config struct {
	Addr         string        // listen address
	DatabaseURL  string        // PostgreSQL connection string
	HomepageURL  string        // base URL of the Homepage instance
	HomepageHost string        // Host header accepted by HOMEPAGE_ALLOWED_HOSTS
	SeedFile     string        // optional JSON with the initial links
	Refresh      time.Duration // how often the live data is collected
	HAURL        string        // optional Home Assistant, for the dashboard
	HAToken      string        // long-lived access token
	HAAgent      string        // conversation entity asked about the house
}

// Load builds the configuration from environment variables.
func Load() (Config, error) {
	c := Config{
		Addr:         env("STARTPAGE_ADDR", ":8080"),
		DatabaseURL:  os.Getenv("STARTPAGE_DATABASE_URL"),
		HomepageURL:  env("STARTPAGE_HOMEPAGE_URL", "http://homepage.homepage.svc:3000"),
		HomepageHost: os.Getenv("STARTPAGE_HOMEPAGE_HOST"),
		SeedFile:     os.Getenv("STARTPAGE_SEED_FILE"),
		HAURL:        os.Getenv("STARTPAGE_HA_URL"),
		HAToken:      os.Getenv("STARTPAGE_HA_TOKEN"),
		HAAgent:      os.Getenv("STARTPAGE_HA_AGENT"),
	}
	d, err := time.ParseDuration(env("STARTPAGE_REFRESH", "30s"))
	if err != nil || d < time.Second {
		return c, errors.New("STARTPAGE_REFRESH must be a duration of at least 1s")
	}
	c.Refresh = d
	if c.DatabaseURL == "" {
		return c, errors.New("STARTPAGE_DATABASE_URL is required")
	}
	return c, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
