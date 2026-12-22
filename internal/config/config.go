// Package config loads application settings from environment variables.
// All values have safe defaults suitable for local development;
// production overrides are documented in .env.example.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all runtime configuration for the SSH portfolio server.
type Config struct {
	// SSHAddr is the listen address for the SSH listener, e.g. ":2222".
	SSHAddr string
	// HostKeyPath is the persistent SSH host key path (created once if missing).
	HostKeyPath string
	// ProfileURL, when set, is fetched over HTTP on each session start.
	ProfileURL string
	// ProfileFile is the local profile JSON; used when ProfileURL is unset
	// or the fetch fails (fallback / offline development).
	ProfileFile string
	// ProfileTimeout bounds a single profile fetch.
	ProfileTimeout time.Duration
	// ProfileCacheTTL is how long a successful HTTP profile fetch is cached.
	ProfileCacheTTL time.Duration
	// ProfileRefresh fetches ProfileURL in the background at this interval.
	// 0 fetches only when a visitor connects.
	ProfileRefresh time.Duration
	// MaxSessions caps concurrent sessions.
	MaxSessions int
	// IdleTimeout closes connections with no SSH protocol activity.
	IdleTimeout time.Duration
	// MaxSessionTimeout is the absolute lifetime of a connection.
	MaxSessionTimeout time.Duration
	// HealthAddr is the loopback address of the health-check endpoint.
	HealthAddr string
	// LogLevel is one of debug, info, warn, error.
	LogLevel string
	// LogFormat is "pretty" (default) or "json".
	LogFormat string
}

// Default returns the default configuration (local development values).
func Default() Config {
	return Config{
		SSHAddr:           ":2222",
		HostKeyPath:       "data/host_key",
		ProfileFile:       "data/profile.json",
		ProfileTimeout:    10 * time.Second,
		ProfileCacheTTL:   5 * time.Minute,
		MaxSessions:       50,
		IdleTimeout:       15 * time.Minute,
		MaxSessionTimeout: 2 * time.Hour,
		HealthAddr:        "127.0.0.1:8081",
		LogLevel:          "info",
		LogFormat:         "pretty",
	}
}

// Load reads configuration from the environment, applying defaults
// for any unset variable.
func Load() (Config, error) {
	cfg := Default()

	cfg.SSHAddr = ":" + envOr("SSH_PORT", "2222")
	cfg.HostKeyPath = envOr("SSH_HOST_KEY", cfg.HostKeyPath)
	cfg.ProfileURL = envOr("PROFILE_URL", "")
	cfg.ProfileFile = envOr("PROFILE_FILE", cfg.ProfileFile)

	dur := func(key string, d time.Duration) (time.Duration, error) {
		v := os.Getenv(key)
		if v == "" {
			return d, nil
		}
		p, err := time.ParseDuration(v)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", key, err)
		}
		return p, nil
	}
	var err error
	if cfg.ProfileTimeout, err = dur("PROFILE_TIMEOUT", cfg.ProfileTimeout); err != nil {
		return cfg, err
	}
	if cfg.ProfileCacheTTL, err = dur("PROFILE_CACHE_TTL", cfg.ProfileCacheTTL); err != nil {
		return cfg, err
	}
	if cfg.ProfileRefresh, err = dur("PROFILE_REFRESH", cfg.ProfileRefresh); err != nil {
		return cfg, err
	}
	if cfg.IdleTimeout, err = dur("IDLE_TIMEOUT", cfg.IdleTimeout); err != nil {
		return cfg, err
	}
	if cfg.MaxSessionTimeout, err = dur("MAX_SESSION_TIMEOUT", cfg.MaxSessionTimeout); err != nil {
		return cfg, err
	}

	if v := os.Getenv("MAX_SESSIONS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return cfg, fmt.Errorf("MAX_SESSIONS: must be a positive integer, got %q", v)
		}
		cfg.MaxSessions = n
	}

	cfg.HealthAddr = envOr("HEALTH_ADDR", cfg.HealthAddr)
	cfg.LogLevel = envOr("LOG_LEVEL", cfg.LogLevel)
	cfg.LogFormat = envOr("LOG_FORMAT", cfg.LogFormat)

	return cfg, cfg.Validate()
}

// Validate reports configuration problems that would prevent startup.
func (c Config) Validate() error {
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("LOG_LEVEL: unknown level %q", c.LogLevel)
	}
	switch c.LogFormat {
	case "pretty", "json":
	default:
		return fmt.Errorf("LOG_FORMAT: unknown format %q", c.LogFormat)
	}
	if c.MaxSessions <= 0 {
		return fmt.Errorf("MAX_SESSIONS: must be positive")
	}
	if c.ProfileRefresh < 0 {
		return fmt.Errorf("PROFILE_REFRESH: must not be negative")
	}
	if c.ProfileURL != "" && (len(c.ProfileURL) < 8 || c.ProfileURL[:4] != "http") {
		return fmt.Errorf("PROFILE_URL: must be an http(s) URL, got %q", c.ProfileURL)
	}
	return nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
