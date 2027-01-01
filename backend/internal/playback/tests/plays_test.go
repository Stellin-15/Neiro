package tests

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
	"github.com/Stellin-15/Neiro/backend/internal/platform/db"
	"github.com/Stellin-15/Neiro/backend/internal/platform/dbtest"
	"github.com/Stellin-15/Neiro/backend/internal/playback"
)

const duration = 200_000

type app struct {
	router      *chi.Mux
	pool        *pgxpool.Pool
	user, track uuid.UUID
}

func newApp(t *testing.T) app {
	t.Helper()
	ctx := context.Background()
	pool := dbtest.New(t)
	q := db.New(pool)
	user, err := q.CreateUser(ctx, db.CreateUserParams{
		Email: "a@example.com", DisplayName: "A", PasswordHash: "x", Role: "member",
	})
	if err != nil {
		t.Fatal(err)
	}
	track := uuid.New()
	err = q.InsertTrack(ctx, db.InsertTrackParams{
		ID: track, Title: "T", DurationMs: duration, FileKey: "k", MimeType: "audio/mpeg",
		SizeBytes: 1, Checksum: []byte("c"), AddedBy: user.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	router := chi.NewRouter()
	playback.NewHandlers(playback.NewService(pool), slog.New(slog.DiscardHandler)).
		Register(router, func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				ctx := auth.WithUser(r.Context(), auth.User{ID: user.ID, Role: auth.RoleMember})
				next.ServeHTTP(w, r.WithContext(ctx))
			})
		})
	return app{router: router, pool: pool, user: user.ID, track: track}
}

// event is a valid play of the test track; change fields to break it.
func (a app) event(changes ...func(map[string]any)) map[string]any {
	e := map[string]any{
		"id": uuid.NewString(), "track_id": a.track.String(), "started_at": "2026-01-02T10:00:00Z",
		"ms_played": 120_000, "skipped": false, "source": "library",
	}
	for _, change := range changes {
		change(e)
	}
	return e
}

func set(key string, value any) func(map[string]any) {
	return func(e map[string]any) { e[key] = value }
}

func (a app) post(t *testing.T, body string) (status, accepted, ignored int) {
	t.Helper()
	r := httptest.NewRequest("POST", "/api/v1/plays", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, r)
	var out struct{ Accepted, Ignored int }
	if w.Code == 200 {
		if err := json.NewDecoder(w.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
	}
	return w.Code, out.Accepted, out.Ignored
}

func (a app) send(t *testing.T, events ...map[string]any) (status, accepted, ignored int) {
	t.Helper()
	body, err := json.Marshal(map[string]any{"events": events})
	if err != nil {
		t.Fatal(err)
	}
	return a.post(t, string(body))
}

func (a app) count(t *testing.T) (n int) {
	t.Helper()
	if err := a.pool.QueryRow(context.Background(), "SELECT count(*) FROM play_events").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSendingTwiceStoresOnce(t *testing.T) {
	a := newApp(t)
	event := a.event()
	if status, accepted, _ := a.send(t, event, event); status != 200 || accepted != 1 {
		t.Errorf("first: %d accepted %d", status, accepted)
	}
	if _, accepted, ignored := a.send(t, event); accepted != 0 || ignored != 1 {
		t.Errorf("again: accepted %d ignored %d", accepted, ignored)
	}
	var user, track uuid.UUID
	var ms int
	err := a.pool.QueryRow(context.Background(), "SELECT user_id, track_id, ms_played FROM play_events").
		Scan(&user, &track, &ms)
	if err != nil || user != a.user || track != a.track || ms != 120_000 {
		t.Errorf("stored: %v %v %d %v", user, track, ms, err)
	}
}

func TestOneBadEventDoesNotLoseTheRest(t *testing.T) {
	a := newApp(t)
	status, accepted, ignored := a.send(t,
		a.event(),
		a.event(set("track_id", uuid.NewString())), // unknown or deleted track
		a.event(set("source", "radio")),
		a.event(set("ms_played", -1)),
		a.event(set("id", uuid.Nil.String())),
		a.event(set("started_at", "0000-01-01T00:00:00Z")),
		a.event(func(e map[string]any) { delete(e, "started_at") }),
	)
	if status != 200 || accepted != 1 || ignored != 6 || a.count(t) != 1 {
		t.Errorf("got %d: accepted %d, ignored %d", status, accepted, ignored)
	}
}

func TestImpossibleValuesAreClamped(t *testing.T) {
	a := newApp(t)
	a.send(t, a.event(set("ms_played", 99_000_000_000), set("started_at", "2999-01-01T00:00:00Z")))
	var ms int
	var started time.Time
	err := a.pool.QueryRow(context.Background(), "SELECT ms_played, started_at FROM play_events").Scan(&ms, &started)
	if err != nil || ms != duration || time.Since(started).Abs() > time.Minute {
		t.Errorf("ms %d, started %v, %v", ms, started, err)
	}
}

func TestBatchLimits(t *testing.T) {
	a := newApp(t)
	events := make([]map[string]any, 101)
	for i := range events {
		events[i] = a.event(set("context_id", uuid.NewString()))
	}
	if status, _, _ := a.send(t, events...); status != 400 {
		t.Errorf("101 events: %d", status)
	}
	if status, accepted, _ := a.send(t, events[:100]...); status != 200 || accepted != 100 {
		t.Errorf("100 events: %d, accepted %d", status, accepted)
	}
	if status, accepted, _ := a.post(t, `{"events":[]}`); status != 200 || accepted != 0 {
		t.Errorf("none: %d", status)
	}
	// The user comes from the session, so a body naming one is refused.
	for _, body := range []string{`{"events":[{"user_id":"` + uuid.NewString() + `"}]}`, `not json`} {
		if status, _, _ := a.post(t, body); status != 400 {
			t.Errorf("%s: %d", body, status)
		}
	}
}

func TestSignedOutRequestsAreRefused(t *testing.T) {
	signIn := auth.NewHandlers(auth.HandlerConfig{Logger: slog.New(slog.DiscardHandler)})
	router := chi.NewRouter()
	playback.NewHandlers(nil, nil).Register(router, signIn.Authenticate)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/plays", nil))
	if w.Code != 401 {
		t.Errorf("got %d", w.Code)
	}
}
