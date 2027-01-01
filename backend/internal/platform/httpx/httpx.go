// Package httpx reads and writes JSON the same way everywhere.
package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"github.com/Stellin-15/Neiro/backend/internal/platform/logging"
)

// Error codes from docs/conventions.md.
const (
	CodeInvalidRequest   = "invalid_request"
	CodeUnauthenticated  = "unauthenticated"
	CodeForbidden        = "forbidden"
	CodeNotFound         = "not_found"
	CodeMethodNotAllowed = "method_not_allowed"
	CodeConflict         = "conflict"
	CodeTooLarge         = "too_large"
	CodeUnsupportedMedia = "unsupported_media"
	CodeRateLimited      = "rate_limited"
	CodeInternal         = "internal"
	CodeNoSpace          = "insufficient_storage"
)

const maxBody = 1 << 20 // 1 MiB; uploads do not use DecodeJSON

// Errors returned by DecodeJSON.
var (
	ErrNotJSON  = errors.New("content type must be application/json")
	ErrBadJSON  = errors.New("body is not valid JSON for this request")
	ErrTooLarge = errors.New("body is too large")
)

// WriteJSON sends v with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	// The status is already sent, so a failure here can only be logged.
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("write response", "error", err)
	}
}

type errorBody struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	RequestID string            `json:"request_id"`
	Fields    map[string]string `json:"fields,omitempty"`
	TrackID   string            `json:"track_id,omitempty"`
}

// WriteError sends the standard error shape. message is shown to users, so
// never pass it the text of an internal error.
func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	WriteJSON(w, status, map[string]errorBody{"error": {
		Code:      code,
		Message:   message,
		RequestID: logging.FromContext(r.Context()).RequestID,
	}})
}

// WriteInvalid sends a 400 with a message for each field that is wrong.
func WriteInvalid(w http.ResponseWriter, r *http.Request, fields map[string]string) {
	WriteJSON(w, http.StatusBadRequest, map[string]errorBody{"error": {
		Code:      CodeInvalidRequest,
		Message:   "some fields are not valid",
		RequestID: logging.FromContext(r.Context()).RequestID,
		Fields:    fields,
	}})
}

// WriteDuplicate sends a 409 that names the track already there.
func WriteDuplicate(w http.ResponseWriter, r *http.Request, message, trackID string) {
	WriteJSON(w, http.StatusConflict, map[string]errorBody{"error": {
		Code:      CodeConflict,
		Message:   message,
		RequestID: logging.FromContext(r.Context()).RequestID,
		TrackID:   trackID,
	}})
}

// DecodeJSON reads exactly one JSON value from the body into dst. Requiring the
// JSON content type also stops another site's plain form from posting to us.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		return ErrNotJSON
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return decodeError(err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return decodeError(err)
	}
	return nil
}

func decodeError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return ErrTooLarge
	}
	return ErrBadJSON
}
