// Package logging sets up JSON logs and records one line per request.
package logging

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

// Info is what we learn about a request while handling it. It is stored as a
// pointer, so code further down (such as login) can fill in UserID and the
// access log, which runs outside it, still sees the value.
type Info struct {
	RequestID string
	UserID    string
}

type contextKey struct{}

// NewContext returns a context carrying info.
func NewContext(ctx context.Context, info *Info) context.Context {
	return context.WithValue(ctx, contextKey{}, info)
}

// FromContext returns the request's info. It is never nil.
func FromContext(ctx context.Context) *Info {
	if info, ok := ctx.Value(contextKey{}).(*Info); ok {
		return info
	}
	return &Info{}
}

// New returns a logger that writes JSON to w.
func New(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level}))
}

// Requests gives each request an id and logs it when it finishes. It logs the
// route pattern, never the path or query, which could contain a token.
func Requests(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			info := &Info{RequestID: uuid.NewString()}
			r = r.WithContext(NewContext(r.Context(), info))
			w.Header().Set("X-Request-ID", info.RequestID)

			// The wrapper remembers the status code and keeps flushing
			// available, which streaming will need.
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)

			status := ww.Status()
			if status == 0 {
				status = http.StatusOK
			}
			route := chi.RouteContext(r.Context()).RoutePattern()
			if route == "" {
				route = "unmatched"
			}
			logger.LogAttrs(r.Context(), slog.LevelInfo, "request",
				slog.String("request_id", info.RequestID),
				slog.String("user_id", info.UserID),
				slog.String("method", r.Method),
				slog.String("route", route),
				slog.Int("status", status),
				slog.Int64("duration_ms", time.Since(start).Milliseconds()),
			)
		})
	}
}
