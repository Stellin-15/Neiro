package playback

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
	"github.com/Stellin-15/Neiro/backend/internal/platform/httpx"
	"github.com/Stellin-15/Neiro/backend/internal/platform/logging"
)

const maxEvents = 100

// Handlers serve listening history over HTTP.
type Handlers struct {
	service *Service
	logger  *slog.Logger
}

// NewHandlers builds the handlers.
func NewHandlers(service *Service, logger *slog.Logger) *Handlers {
	return &Handlers{service: service, logger: logger}
}

// Register adds the routes behind signIn.
func (h *Handlers) Register(r chi.Router, signIn func(http.Handler) http.Handler) {
	r.With(signIn).Post("/api/v1/plays", h.record)
}

func (h *Handlers) record(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Events []Event `json:"events"`
	}
	if err := httpx.DecodeJSON(w, r, &body); err != nil {
		status, code := http.StatusBadRequest, httpx.CodeInvalidRequest
		if errors.Is(err, httpx.ErrTooLarge) {
			status, code = http.StatusRequestEntityTooLarge, httpx.CodeTooLarge
		}
		httpx.WriteError(w, r, status, code, err.Error())
		return
	}
	if len(body.Events) > maxEvents {
		httpx.WriteInvalid(w, r, map[string]string{"events": "at most 100"})
		return
	}
	// The user is whoever is signed in, never anyone named in the body.
	user, _ := auth.UserFrom(r.Context())
	accepted, err := h.service.Record(r.Context(), user.ID, body.Events)
	if err != nil {
		h.logger.Error("request failed", "request_id", logging.FromContext(r.Context()).RequestID, "error", err)
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "something went wrong")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]int{"accepted": accepted, "ignored": len(body.Events) - accepted})
}
