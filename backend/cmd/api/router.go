package main

import (
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/go-chi/chi/v5"

	"github.com/Stellin-15/Neiro/backend/internal/platform/health"
	"github.com/Stellin-15/Neiro/backend/internal/platform/httpx"
	"github.com/Stellin-15/Neiro/backend/internal/platform/logging"
)

func newRouter(logger *slog.Logger) *chi.Mux {
	r := chi.NewRouter()
	// Order matters: the logger is outermost, so it also records panics.
	r.Use(logging.Requests(logger), recoverPanic(logger))

	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		httpx.WriteError(w, req, http.StatusNotFound, httpx.CodeNotFound, "not found")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		httpx.WriteError(w, req, http.StatusMethodNotAllowed, httpx.CodeMethodNotAllowed, "method not allowed")
	})

	r.Get("/healthz", health.Live)
	r.Get("/readyz", health.Ready()) // Postgres and Redis are added with them.
	return r
}

// recoverPanic turns a crash in one handler into a 500 for that request only.
func recoverPanic(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				v := recover()
				if v == nil {
					return
				}
				// net/http uses this value to abort a response on purpose.
				if err, ok := v.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(v)
				}
				logger.Error("panic",
					"request_id", logging.FromContext(r.Context()).RequestID,
					"panic", v,
					"stack", string(debug.Stack()))
				httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "something went wrong")
			}()
			next.ServeHTTP(w, r)
		})
	}
}
