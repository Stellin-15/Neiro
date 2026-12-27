// Package config reads settings from the environment, once, at startup.
package config

import (
	"fmt"
	"log/slog"
	"net"
)

// Config holds every setting the program needs.
type Config struct {
	HTTPAddr string
	LogLevel slog.Level
}

// Load reads settings through getenv (os.Getenv in production, a map in tests)
// and fails on the first bad value, so a mistake shows up at startup.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{HTTPAddr: ":8080", LogLevel: slog.LevelInfo}

	if v := getenv("NEIRO_HTTP_ADDR"); v != "" {
		cfg.HTTPAddr = v
	}
	if _, _, err := net.SplitHostPort(cfg.HTTPAddr); err != nil {
		return Config{}, fmt.Errorf("NEIRO_HTTP_ADDR: %w", err)
	}
	if v := getenv("NEIRO_LOG_LEVEL"); v != "" {
		if err := cfg.LogLevel.UnmarshalText([]byte(v)); err != nil {
			return Config{}, fmt.Errorf("NEIRO_LOG_LEVEL: %w", err)
		}
	}
	return cfg, nil
}
