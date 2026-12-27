// Package health answers "is it running?" and "can it do its job?".
package health

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/Stellin-15/Neiro/backend/internal/platform/httpx"
)

// Check tests one dependency. An Optional one is reported but does not make the
// program unready.
type Check struct {
	Name     string
	Run      func(context.Context) error
	Optional bool
}

// Live answers as long as the process can serve requests.
func Live(w http.ResponseWriter, _ *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Ready runs every check. The reply says only "ok" or "down"; the reason goes
// to the log, because this endpoint needs no login.
func Ready(checks ...Check) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		status, overall := http.StatusOK, "ready"
		results := make(map[string]string, len(checks))
		for _, check := range checks {
			results[check.Name] = "ok"
			if err := check.Run(ctx); err != nil {
				slog.Warn("health check failed", "check", check.Name, "error", err)
				results[check.Name] = "down"
				if !check.Optional {
					status, overall = http.StatusServiceUnavailable, "not_ready"
				}
			}
		}
		httpx.WriteJSON(w, status, map[string]any{"status": overall, "checks": results})
	}
}
