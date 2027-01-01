// Package config reads settings from the environment, once, at startup.
package config

import (
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

// Config holds every setting the program needs.
type Config struct {
	HTTPAddr        string
	LogLevel        slog.Level
	DatabaseURL     string
	DBMaxConns      int32
	RedisCacheURL   string
	RedisDurableURL string
	// PublicURL is the address browsers use. Requests that change data must
	// come from it.
	PublicURL string
	// TrustedProxies are the networks whose X-Forwarded-For we believe.
	TrustedProxies []netip.Prefix
	StorageDir     string
	MaxUploadBytes int64
	MinFreeBytes   uint64 // uploads stop below this
}

// Load reads settings through getenv (os.Getenv in production, a map in tests)
// and fails on the first bad value, so a mistake shows up at startup.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{HTTPAddr: ":8080", LogLevel: slog.LevelInfo, DBMaxConns: 10, PublicURL: "http://localhost:8080",
		StorageDir: "/data/music", MaxUploadBytes: 200 << 20, MinFreeBytes: 10 << 30}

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
	if v := getenv("NEIRO_PUBLIC_URL"); v != "" {
		cfg.PublicURL = v
	}
	// It is compared with the Origin header, which has no path or final slash.
	u, err := url.Parse(cfg.PublicURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Scheme+"://"+u.Host != cfg.PublicURL {
		return Config{}, fmt.Errorf("NEIRO_PUBLIC_URL: want scheme://host, got %q", cfg.PublicURL)
	}
	if v := getenv("NEIRO_TRUSTED_PROXIES"); v != "" {
		for _, item := range strings.Split(v, ",") {
			prefix, err := netip.ParsePrefix(strings.TrimSpace(item))
			if err != nil {
				return Config{}, fmt.Errorf("NEIRO_TRUSTED_PROXIES: %w", err)
			}
			cfg.TrustedProxies = append(cfg.TrustedProxies, prefix)
		}
	}
	if v := getenv("NEIRO_STORAGE_DIR"); v != "" {
		cfg.StorageDir = v
	}
	if v := getenv("NEIRO_MAX_UPLOAD_BYTES"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 1 {
			return Config{}, fmt.Errorf("NEIRO_MAX_UPLOAD_BYTES: %q is not a positive number", v)
		}
		cfg.MaxUploadBytes = n
	}
	if v := getenv("NEIRO_MIN_FREE_BYTES"); v != "" {
		n, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			return Config{}, fmt.Errorf("NEIRO_MIN_FREE_BYTES: %q is not a number", v)
		}
		cfg.MinFreeBytes = n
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
