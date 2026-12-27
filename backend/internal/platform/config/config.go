// Package config reads settings from the environment, once, at startup.
package config

import (
	"fmt"
	"log/slog"
	"net"
	"strconv"
)

// Config holds every setting the program needs.
type Config struct {
	HTTPAddr        string
	LogLevel        slog.Level
	DatabaseURL     string
	DBMaxConns      int32
	RedisCacheURL   string
	RedisDurableURL string
}

// Load reads settings through getenv (os.Getenv in production, a map in tests)
// and fails on the first bad value, so a mistake shows up at startup.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{HTTPAddr: ":8080", LogLevel: slog.LevelInfo, DBMaxConns: 10}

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
	if v := getenv("NEIRO_DB_MAX_CONNS"); v != "" {
		n, err := strconv.ParseInt(v, 10, 32)
		if err != nil || n < 1 {
			return Config{}, fmt.Errorf("NEIRO_DB_MAX_CONNS: %q is not a positive number", v)
		}
		cfg.DBMaxConns = int32(n)
	}
	// These have no sensible default, and they hold passwords.
	for name, field := range map[string]*string{
		"NEIRO_DATABASE_URL":      &cfg.DatabaseURL,
		"NEIRO_REDIS_CACHE_URL":   &cfg.RedisCacheURL,
		"NEIRO_REDIS_DURABLE_URL": &cfg.RedisDurableURL,
	} {
		if *field = getenv(name); *field == "" {
			return Config{}, fmt.Errorf("%s is required", name)
		}
	}
	return cfg, nil
}
