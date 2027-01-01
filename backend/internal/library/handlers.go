package library

import (
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
	"github.com/Stellin-15/Neiro/backend/internal/platform/httpx"
	"github.com/Stellin-15/Neiro/backend/internal/platform/logging"
)

const (
	uploadLimit  = 30
	uploadWindow = time.Hour
)

// HandlerConfig is what the handlers need.
type HandlerConfig struct {
	Service  *Service
	Limiter  *auth.RateLimiter
	MaxBytes int64 // largest upload
	Logger   *slog.Logger
}

// Handlers serve the library over HTTP.
type Handlers struct{ c HandlerConfig }

// NewHandlers builds the handlers.
func NewHandlers(c HandlerConfig) *Handlers { return &Handlers{c: c} }

// Register adds the routes, all of them behind signIn.
func (h *Handlers) Register(r chi.Router, signIn func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(signIn)
		r.Post("/api/v1/uploads", h.upload)
		r.Get("/api/v1/tracks", h.list)
		r.Get("/api/v1/tracks/{id}", h.get)
		r.Get("/api/v1/tracks/{id}/stream", h.stream)
		r.Head("/api/v1/tracks/{id}/stream", h.stream)
	})
}

func (h *Handlers) upload(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	ok, retry, err := h.c.Limiter.Allow(r.Context(), "upload:"+user.ID.String(), uploadLimit, uploadWindow)
	if err != nil {
		h.internal(w, r, err)
		return
	}
	if !ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(retry.Seconds()))))
		httpx.WriteError(w, r, http.StatusTooManyRequests, httpx.CodeRateLimited, "too many uploads, try later")
		return
	}

	// A little more than the file limit, for the form's own headers.
	r.Body = http.MaxBytesReader(w, r.Body, h.c.MaxBytes+64<<10)
	// MultipartReader streams: the file never has to fit in memory.
	form, err := r.MultipartReader()
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidRequest, "send the file as multipart/form-data")
		return
	}
	for {
		part, err := form.NextPart()
		if errors.Is(err, io.EOF) {
			httpx.WriteInvalid(w, r, map[string]string{"file": "is required"})
			return
		}
		if err != nil {
			h.uploadError(w, r, err)
			return
		}
		if part.FormName() != "file" {
			continue
		}
		// The limit that counts is on the file itself.
		file := http.MaxBytesReader(w, part, h.c.MaxBytes)
		track, err := h.c.Service.Upload(r.Context(), user.ID, part.FileName(), file)
		if err != nil {
			h.uploadError(w, r, err)
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, track)
		return
	}
}

func (h *Handlers) uploadError(w http.ResponseWriter, r *http.Request, err error) {
	var tooLarge *http.MaxBytesError
	var duplicate *DuplicateError
	switch {
	case errors.As(err, &tooLarge):
		httpx.WriteError(w, r, http.StatusRequestEntityTooLarge, httpx.CodeTooLarge, "the file is too large")
	case errors.Is(err, io.ErrUnexpectedEOF):
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidRequest, "the upload was interrupted")
	case errors.As(err, &duplicate):
		httpx.WriteDuplicate(w, r, duplicate.Error(), duplicate.TrackID.String())
	case errors.Is(err, ErrUnsupported):
		httpx.WriteError(w, r, http.StatusUnsupportedMediaType, httpx.CodeUnsupportedMedia, ErrUnsupported.Error())
	case errors.Is(err, ErrNoSpace):
		h.c.Logger.Error("upload refused: disk nearly full")
		httpx.WriteError(w, r, http.StatusInsufficientStorage, httpx.CodeNoSpace, ErrNoSpace.Error())
	default:
		h.internal(w, r, err)
	}
}

func (h *Handlers) list(w http.ResponseWriter, r *http.Request) {
	limit, cursor := 50, r.URL.Query().Get("cursor")
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			httpx.WriteInvalid(w, r, map[string]string{"limit": "must be a positive number"})
			return
		}
		limit = min(n, 200)
	}
	var from *Position
	if cursor != "" {
		from = &Position{}
		if err := httpx.DecodeCursor(cursor, from); err != nil {
			httpx.WriteInvalid(w, r, map[string]string{"cursor": "is not valid"})
			return
		}
	}
	tracks, next, err := h.c.Service.List(r.Context(), from, int32(limit))
	if err != nil {
		h.internal(w, r, err)
		return
	}
	var nextCursor *string
	if next != nil {
		s := httpx.EncodeCursor(next)
		nextCursor = &s
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": tracks, "next_cursor": nextCursor})
}

func (h *Handlers) get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	var track Track
	if err == nil {
		track, err = h.c.Service.Get(r.Context(), id)
	} else {
		err = ErrNotFound
	}
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, ErrNotFound.Error())
		return
	}
	if err != nil {
		h.internal(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, track)
}

func (h *Handlers) internal(w http.ResponseWriter, r *http.Request, err error) {
	h.c.Logger.Error("request failed", "request_id", logging.FromContext(r.Context()).RequestID, "error", err)
	httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "something went wrong")
}
