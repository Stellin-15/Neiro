package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReady(t *testing.T) {
	ok := func(context.Context) error { return nil }
	down := func(context.Context) error { return errors.New("dial tcp 10.0.0.5: refused") }

	tests := []struct {
		name   string
		checks []Check
		want   int
	}{
		{"nothing to check", nil, 200},
		{"all up", []Check{{Name: "db", Run: ok}}, 200},
		{"required down", []Check{{Name: "db", Run: down}}, 503},
		{"optional down", []Check{{Name: "cache", Run: down, Optional: true}}, 200},
	}
	for _, tc := range tests {
		w := httptest.NewRecorder()
		Ready(tc.checks...)(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		if w.Code != tc.want {
			t.Errorf("%s: got %d, want %d (%s)", tc.name, w.Code, tc.want, w.Body)
		}
	}
}
