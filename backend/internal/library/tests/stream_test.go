package tests

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// uploadTone adds a track and returns its id and bytes.
func (a app) uploadTone(t *testing.T) (string, []byte) {
	t.Helper()
	data := makeAudio(t, "a.mp3")
	w := a.upload("a.mp3", data)
	if w.Code != 201 {
		t.Fatalf("upload: %d %s", w.Code, w.Body)
	}
	return decodeInto[track](t, w.Body).ID, data
}

func (a app) stream(method, id string, headers ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "/api/v1/tracks/"+id+"/stream", nil)
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, r)
	return w
}

func TestStreamRanges(t *testing.T) {
	a := newApp(t)
	id, data := a.uploadTone(t)
	n := len(data)

	tests := []struct {
		name, rng string
		status    int
		want      []byte
	}{
		{"whole file", "", 200, data},
		{"part", "bytes=10-19", 206, data[10:20]},
		{"open ended", "bytes=100-", 206, data[100:]},
		{"last bytes", "bytes=-50", 206, data[n-50:]},
		{"past the end", "bytes=999999999-", 416, nil},
	}
	for _, tc := range tests {
		var headers []string
		if tc.rng != "" {
			headers = []string{"Range", tc.rng}
		}
		w := a.stream("GET", id, headers...)
		if w.Code != tc.status || (tc.want != nil && !bytes.Equal(w.Body.Bytes(), tc.want)) {
			t.Errorf("%s: status %d, %d bytes", tc.name, w.Code, w.Body.Len())
		}
	}
}

func TestStreamHeadersAndCaching(t *testing.T) {
	a := newApp(t)
	id, data := a.uploadTone(t)

	w := a.stream("GET", id)
	h := w.Header()
	if h.Get("Content-Type") != "audio/mpeg" || h.Get("X-Content-Type-Options") != "nosniff" ||
		h.Get("Cache-Control") != "private, max-age=86400" || h.Get("Accept-Ranges") != "bytes" || len(h.Get("ETag")) != 66 {
		t.Errorf("headers: %v", h)
	}
	if again := a.stream("GET", id, "If-None-Match", h.Get("ETag")); again.Code != 304 || again.Body.Len() != 0 {
		t.Errorf("cached copy: %d", again.Code)
	}
	head := a.stream("HEAD", id)
	if head.Code != 200 || head.Body.Len() != 0 || head.Header().Get("Content-Length") == "" {
		t.Errorf("HEAD: %d %v (file is %d bytes)", head.Code, head.Header(), len(data))
	}
}

func TestStreamMissing(t *testing.T) {
	a := newApp(t)
	for _, id := range []string{uuid.NewString(), "nonsense"} {
		if w := a.stream("GET", id); w.Code != 404 {
			t.Errorf("%s: %d", id, w.Code)
		}
	}
	id, _ := a.uploadTone(t)
	files, err := filepath.Glob(filepath.Join(a.root, "audio", "*", "*"))
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	if err := os.Remove(files[0]); err != nil {
		t.Fatal(err)
	}
	if w := a.stream("GET", id); w.Code != 404 {
		t.Errorf("file gone from disk: %d", w.Code)
	}
}

// stalled is a listener who stops reading after the first piece.
type stalled struct {
	*httptest.ResponseRecorder
	started, release chan struct{}
	deadlines        []time.Time
}

func (s *stalled) Write(p []byte) (int, error) {
	if s.started != nil {
		close(s.started)
		s.started = nil
		<-s.release
	}
	return s.ResponseRecorder.Write(p)
}

func (s *stalled) SetWriteDeadline(d time.Time) error {
	s.deadlines = append(s.deadlines, d)
	return nil
}

func TestStreamingHoldsNoDatabaseConnection(t *testing.T) {
	a := newApp(t)
	id, _ := a.uploadTone(t)

	// The same database through a pool of exactly one connection.
	config := a.pool.Config()
	config.MaxConns, config.MinConns = 1, 0
	single, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer single.Close()
	one := a.withPool(t, single)

	started, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	slow := &stalled{ResponseRecorder: httptest.NewRecorder(), started: started, release: release}
	go func() {
		defer close(done)
		one.router.ServeHTTP(slow, httptest.NewRequest("GET", "/api/v1/tracks/"+id+"/stream", nil))
	}()
	<-started

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	w := httptest.NewRecorder()
	one.router.ServeHTTP(w, httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/tracks/"+id, nil))
	if w.Code != 200 {
		t.Errorf("second request while streaming: %d", w.Code)
	}
	close(release)
	<-done

	// A listener who never reads again must not hold the request forever.
	if len(slow.deadlines) == 0 || time.Until(slow.deadlines[0]) <= 0 || time.Until(slow.deadlines[0]) > 5*time.Minute {
		t.Errorf("write deadlines: %v", slow.deadlines)
	}
}
