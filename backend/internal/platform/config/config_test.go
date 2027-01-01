package config

import (
	"log/slog"
	"maps"
	"strings"
	"testing"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

var required = map[string]string{
	"NEIRO_DATABASE_URL":      "postgres://localhost/neiro",
	"NEIRO_REDIS_CACHE_URL":   "redis://localhost:6379/0",
	"NEIRO_REDIS_DURABLE_URL": "redis://localhost:6380/0",
}

func with(extra map[string]string) func(string) string {
	values := maps.Clone(required)
	maps.Copy(values, extra)
	return env(values)
}

func TestLoadRequiresConnectionSettings(t *testing.T) {
	for name := range required {
		if _, err := Load(with(map[string]string{name: ""})); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("without %s: got %v", name, err)
		}
	}
}

func TestLoadDefaults(t *testing.T) {
	got, err := Load(with(nil))
	if err != nil {
		t.Fatal(err)
	}
	if got.HTTPAddr != ":8080" || got.LogLevel != slog.LevelInfo || got.DBMaxConns != 10 {
		t.Errorf("unexpected defaults: %+v", got)
	}
}

func TestLoadRefusesBadValues(t *testing.T) {
	for name, values := range map[string]map[string]string{
		"level":   {"NEIRO_LOG_LEVEL": "loud"},
		"address": {"NEIRO_HTTP_ADDR": "8080"},
		"pool":    {"NEIRO_DB_MAX_CONNS": "0"},
		"slash":   {"NEIRO_PUBLIC_URL": "https://host/"},
		"no host": {"NEIRO_PUBLIC_URL": "host"},
		"proxy":   {"NEIRO_TRUSTED_PROXIES": "caddy"},
		"upload":  {"NEIRO_MAX_UPLOAD_BYTES": "0"},
		"free":    {"NEIRO_MIN_FREE_BYTES": "-1"},
	} {
		if _, err := Load(with(values)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
