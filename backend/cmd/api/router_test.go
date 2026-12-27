package main

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
)

func serve(logs *bytes.Buffer, method, target string) *httptest.ResponseRecorder {
	router := newRouter(slog.New(slog.NewJSONHandler(logs, nil)))
	router.Get("/boom/{id}", func(http.ResponseWriter, *http.Request) { panic("secret detail") })
	router.Get("/me", func(_ http.ResponseWriter, r *http.Request) {
		auth.WithUser(r.Context(), auth.User{ID: uuid.Nil})
	})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(method, target, nil))
	return w
}

func TestRoutes(t *testing.T) {
	tests := []struct {
		method, target string
		status         int
		contains       string
	}{
		{"GET", "/healthz", 200, `"ok"`},
		{"GET", "/readyz", 200, `"ready"`},
		{"GET", "/nothing", 404, `"not_found"`},
		{"POST", "/healthz", 405, `"method_not_allowed"`},
		{"GET", "/boom/1", 500, `"internal"`},
	}
	for _, tc := range tests {
		w := serve(&bytes.Buffer{}, tc.method, tc.target)
		body := w.Body.String()
		if w.Code != tc.status || !strings.Contains(body, tc.contains) || strings.Contains(body, "secret") {
			t.Errorf("%s %s: got %d %s", tc.method, tc.target, w.Code, body)
		}
		if w.Header().Get("X-Request-ID") == "" {
			t.Errorf("%s %s: no request id", tc.method, tc.target)
		}
	}
}

func TestAccessLog(t *testing.T) {
	logs := &bytes.Buffer{}
	serve(logs, "GET", "/me?token=hunter2")
	line := logs.String()
	for _, want := range []string{`"route":"/me"`, `"status":200`, `"duration_ms"`, `"request_id"`, `"user_id":"00000000`} {
		if !strings.Contains(line, want) {
			t.Errorf("missing %s in %s", want, line)
		}
	}
	if strings.Contains(line, "hunter2") {
		t.Errorf("query string was logged: %s", line)
	}
}
