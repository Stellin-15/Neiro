package config

import (
	"log/slog"
	"testing"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestLoadDefaults(t *testing.T) {
	got, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if got.HTTPAddr != ":8080" || got.LogLevel != slog.LevelInfo {
		t.Errorf("unexpected defaults: %+v", got)
	}
}

func TestLoadRefusesBadValues(t *testing.T) {
	for name, values := range map[string]map[string]string{
		"level":   {"NEIRO_LOG_LEVEL": "loud"},
		"address": {"NEIRO_HTTP_ADDR": "8080"},
	} {
		if _, err := Load(env(values)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
