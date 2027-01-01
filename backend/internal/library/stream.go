package library

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Stellin-15/Neiro/backend/internal/platform/httpx"
	"github.com/Stellin-15/Neiro/backend/internal/storage"
)

// File is an opened track, ready to send.
type File struct {
	Content  io.ReadSeekCloser // the caller closes it
	MimeType string
	ETag     string
	ModTime  time.Time
}

// Open returns a track's audio. The database connection is returned to the pool
// before this does: a song takes minutes to send, and ten listeners would
// otherwise use up every connection.
func (s *Service) Open(ctx context.Context, id uuid.UUID) (File, error) {
	row, err := s.queries.GetTrackFile(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return File{}, ErrNotFound
	}
	if err != nil {
		return File{}, fmt.Errorf("find track file: %w", err)
	}
	content, info, err := s.store.Open(ctx, row.FileKey)
	if err != nil {
		return File{}, fmt.Errorf("open track %s: %w", id, err)
	}
	return File{
		Content:  content,
		MimeType: row.MimeType,
		// The checksum names these exact bytes, which is what an ETag is for.
		ETag:    `"` + hex.EncodeToString(row.Checksum) + `"`,
		ModTime: info.ModTime,
	}, nil
}

// How long one piece may take to send before the listener is given up on. A
// paused player that is cut off simply asks again for the rest.
const writeTimeout = 2 * time.Minute

// deadlineWriter moves the deadline forward with every piece, so a long song is
// fine and a connection that stopped reading is not. A server-wide
// WriteTimeout could not tell those apart.
type deadlineWriter struct {
	http.ResponseWriter
	control *http.ResponseController
}

func (w deadlineWriter) Write(p []byte) (int, error) {
	// Fails only for writers without a connection, as in some tests.
	_ = w.control.SetWriteDeadline(time.Now().Add(writeTimeout))
	return w.ResponseWriter.Write(p)
}

func (h *Handlers) stream(w http.ResponseWriter, r *http.Request) {
	var file File
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		err = ErrNotFound
	} else {
		file, err = h.c.Service.Open(r.Context(), id)
	}
	if errors.Is(err, storage.ErrNotFound) {
		h.c.Logger.Error("track file is missing from storage", "track_id", id)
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
	defer func() { _ = file.Content.Close() }()

	header := w.Header()
	header.Set("Content-Type", file.MimeType)
	header.Set("ETag", file.ETag)
	header.Set("Cache-Control", "private, max-age=86400") // private: needs a sign-in
	header.Set("X-Content-Type-Options", "nosniff")
	// ServeContent handles Range, 206, 416, HEAD and If-None-Match.
	out := deadlineWriter{ResponseWriter: w, control: http.NewResponseController(w)}
	http.ServeContent(out, r, "", file.ModTime, file.Content)
}
