package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
	"github.com/Stellin-15/Neiro/backend/internal/library"
	"github.com/Stellin-15/Neiro/backend/internal/platform/db"
	"github.com/Stellin-15/Neiro/backend/internal/platform/dbtest"
	"github.com/Stellin-15/Neiro/backend/internal/platform/redistest"
	"github.com/Stellin-15/Neiro/backend/internal/storage"
)

const maxUpload = 1 << 20

type app struct {
	router *chi.Mux
	pool   *pgxpool.Pool
	root   string
	store  storage.Store
	rdb    *redis.Client
	userID uuid.UUID
}

// newApp builds the real library with a signed-in member.
func newApp(t *testing.T) app {
	t.Helper()
	requireFFmpeg(t)
	rdb := redistest.New(t)
	pool := dbtest.New(t)
	user, err := db.New(pool).CreateUser(context.Background(), db.CreateUserParams{
		Email: "a@example.com", DisplayName: "A", PasswordHash: "x", Role: "member",
	})
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	store, err := storage.NewLocal(root)
	if err != nil {
		t.Fatal(err)
	}
	a := app{pool: pool, root: root, store: store, rdb: rdb, userID: user.ID}
	a.router = a.withPool(t, pool).router
	return a
}

// withPool builds the routes over a given connection pool.
func (a app) withPool(t *testing.T, pool *pgxpool.Pool) app {
	t.Helper()
	rdb, store, userID := a.rdb, a.store, a.userID
	handlers := library.NewHandlers(library.HandlerConfig{
		Service:  library.NewService(pool, store, 0),
		Limiter:  auth.NewRateLimiter(rdb, "neiro:test:"+uuid.NewString()+":"),
		MaxBytes: maxUpload,
		Logger:   slog.New(slog.DiscardHandler),
	})
	router := chi.NewRouter()
	handlers.Register(router, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := auth.WithUser(r.Context(), auth.User{ID: userID, Role: auth.RoleMember})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	a.router = router
	return a
}

func requireFFmpeg(t *testing.T) {
	t.Helper()
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			if os.Getenv("CI") == "true" {
				t.Fatal(tool + " is required in CI")
			}
			t.Skip(tool + " is not installed")
		}
	}
}

// makeAudio generates a short tone, so no music is ever committed.
func makeAudio(t *testing.T, name string, args ...string) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	all := append([]string{"-v", "error", "-f", "lavfi", "-i", "sine=duration=1"}, args...)
	if out, err := exec.Command("ffmpeg", append(all, path)...).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg: %v %s", err, out)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func (a app) upload(filename string, data []byte) *httptest.ResponseRecorder {
	body := &bytes.Buffer{}
	form := multipart.NewWriter(body)
	part, _ := form.CreateFormFile("file", filename)
	_, _ = part.Write(data)
	_ = form.Close()
	r := httptest.NewRequest("POST", "/api/v1/uploads", body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, r)
	return w
}

func (a app) get(path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w
}

type track struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Album   string `json:"album"`
	Artists []struct {
		Name string `json:"name"`
		Role string `json:"role"`
	} `json:"artists"`
	DurationMs int    `json:"duration_ms"`
	MimeType   string `json:"mime_type"`
}

func decodeInto[T any](t *testing.T, r io.Reader) (out T) {
	t.Helper()
	if err := json.NewDecoder(r).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

// noLeftovers checks that no temporary file stayed behind.
func (a app) noLeftovers(t *testing.T) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(a.root, "tmp"))
	if err != nil || len(entries) != 0 {
		t.Errorf("temporary files left: %v %v", entries, err)
	}
}

func TestEachFormatUploads(t *testing.T) {
	a := newApp(t)
	for name, mime := range map[string]string{
		"a.mp3": "audio/mpeg", "a.m4a": "audio/mp4", "a.flac": "audio/flac", "a.opus": "audio/ogg",
	} {
		w := a.upload(name, makeAudio(t, name))
		if w.Code != 201 {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
			continue
		}
		got := decodeInto[track](t, w.Body)
		if got.MimeType != mime || got.DurationMs < 900 || got.DurationMs > 1200 || got.Title != "a" ||
			len(got.Artists) != 1 || got.Artists[0].Name != "Unknown artist" {
			t.Errorf("%s: %+v", name, got)
		}
	}
	a.noLeftovers(t)
}

func TestTagsArtistsAndAlbums(t *testing.T) {
	a := newApp(t)
	for i, artist := range []string{"Beyoncé feat. Jay-Z, Nas", "beyonce  "} {
		data := makeAudio(t, "s.mp3", "-metadata", "title=Song "+string(rune('A'+i)),
			"-metadata", "artist="+artist, "-metadata", "album=Lemonade", "-metadata", "date=2016-04-23")
		if w := a.upload("s.mp3", data); w.Code != 201 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	}
	list := decodeInto[struct{ Items []track }](t, a.get("/api/v1/tracks").Body)
	first := list.Items[1]
	if first.Title != "Song A" || first.Album != "Lemonade" || len(first.Artists) != 3 ||
		first.Artists[1].Name != "Jay-Z" || first.Artists[1].Role != "featured" {
		t.Errorf("tags: %+v", first)
	}
	var artists, albums int
	err := a.pool.QueryRow(context.Background(),
		"SELECT (SELECT count(*) FROM artists), (SELECT count(*) FROM albums)").Scan(&artists, &albums)
	if err != nil || artists != 3 || albums != 1 {
		t.Errorf("spelling variants must be one artist: %d artists, %d albums, %v", artists, albums, err)
	}
}

func TestBadUploadsAreRefused(t *testing.T) {
	a := newApp(t)
	video := makeAudio(t, "v.mp4", "-f", "lavfi", "-i", "color=duration=1:size=32x32", "-c:v", "mpeg4")
	tests := []struct {
		name string
		data []byte
		want int
	}{
		{"text called mp3", []byte("this is not music"), 415},
		{"empty", nil, 415},
		// A playlist could make a naive probe read other files or fetch URLs.
		{"playlist", []byte("#EXTM3U\n#EXTINF:1,\nfile:///etc/passwd\n"), 415},
		{"video", video, 415},
		{"wrong codec", makeAudio(t, "a.wav"), 415},
		{"too large", make([]byte, maxUpload+1), 413},
	}
	for _, tc := range tests {
		if w := a.upload("x.mp3", tc.data); w.Code != tc.want {
			t.Errorf("%s: got %d %s", tc.name, w.Code, w.Body)
		}
	}
	a.noLeftovers(t)
}

func TestSameFileTwiceIsOneTrack(t *testing.T) {
	a := newApp(t)
	data := makeAudio(t, "a.mp3")
	first := decodeInto[track](t, a.upload("a.mp3", data).Body)
	w := a.upload("../../other-name.mp3", data)
	body := decodeInto[struct {
		Error struct {
			Code    string `json:"code"`
			TrackID string `json:"track_id"`
		}
	}](t, w.Body)
	if w.Code != 409 || body.Error.TrackID != first.ID {
		t.Errorf("duplicate: %d %+v", w.Code, body)
	}
	stored, err := filepath.Glob(filepath.Join(a.root, "audio", "*", "*"))
	if err != nil || len(stored) != 1 || !strings.Contains(stored[0], first.ID) {
		t.Errorf("stored files: %v %v", stored, err)
	}
}

func TestPagingSeesEveryTrackOnce(t *testing.T) {
	a := newApp(t)
	var want []string
	for i := range 5 {
		data := makeAudio(t, "a.mp3", "-metadata", "title="+string(rune('A'+i)))
		want = append(want, decodeInto[track](t, a.upload("a.mp3", data).Body).ID)
	}
	// Make two rows share a creation time: the id must break the tie.
	if _, err := a.pool.Exec(context.Background(),
		"UPDATE tracks SET created_at = (SELECT max(created_at) FROM tracks) WHERE title IN ('B','C')"); err != nil {
		t.Fatal(err)
	}
	var got []string
	path := "/api/v1/tracks?limit=2"
	for pages := 0; path != "" && pages < 10; pages++ {
		page := decodeInto[struct {
			Items      []track `json:"items"`
			NextCursor string  `json:"next_cursor"`
		}](t, a.get(path).Body)
		for _, item := range page.Items {
			got = append(got, item.ID)
		}
		path = ""
		if page.NextCursor != "" {
			path = "/api/v1/tracks?limit=2&cursor=" + page.NextCursor
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	for _, bad := range []string{"cursor=nonsense", "limit=0", "limit=abc"} {
		if w := a.get("/api/v1/tracks?" + bad); w.Code != 400 {
			t.Errorf("%s: %d", bad, w.Code)
		}
	}
	if w := a.get("/api/v1/tracks/" + want[0]); w.Code != 200 {
		t.Errorf("one track: %d", w.Code)
	}
	for _, id := range []string{uuid.NewString(), "nonsense"} {
		if w := a.get("/api/v1/tracks/" + id); w.Code != 404 {
			t.Errorf("%s: %d", id, w.Code)
		}
	}
}

func TestSignedOutRequestsAreRefused(t *testing.T) {
	signIn := auth.NewHandlers(auth.HandlerConfig{Logger: slog.New(slog.DiscardHandler)})
	router := chi.NewRouter()
	library.NewHandlers(library.HandlerConfig{}).Register(router, signIn.Authenticate)
	err := chi.Walk(router, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, strings.ReplaceAll(route, "{id}", "x"), nil))
		if w.Code != 401 {
			t.Errorf("%s %s: got %d", method, route, w.Code)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestArtistAndTitleFromFileName(t *testing.T) {
	a := newApp(t)
	got := decodeInto[track](t, a.upload("Nina Simone - Sinnerman.mp3", makeAudio(t, "x.mp3")).Body)
	if got.Title != "Sinnerman" || len(got.Artists) != 1 || got.Artists[0].Name != "Nina Simone" {
		t.Errorf("%+v", got)
	}
}

func TestInterruptedUploadLeavesNothing(t *testing.T) {
	a := newApp(t)
	body := "--b\r\nContent-Disposition: form-data; name=\"file\"; filename=\"a.mp3\"\r\n\r\nhalf a fi"
	r := httptest.NewRequest("POST", "/api/v1/uploads", strings.NewReader(body))
	r.Header.Set("Content-Type", "multipart/form-data; boundary=b")
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Errorf("got %d %s", w.Code, w.Body)
	}
	a.noLeftovers(t)
}

func TestSameFileAtTheSameTime(t *testing.T) {
	a := newApp(t)
	data := makeAudio(t, "a.mp3")
	codes := make([]int, 4)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Go(func() { codes[i] = a.upload("a.mp3", data).Code })
	}
	wg.Wait()
	slices.Sort(codes)
	if !slices.Equal(codes, []int{201, 409, 409, 409}) {
		t.Errorf("got %v", codes)
	}
	stored, err := filepath.Glob(filepath.Join(a.root, "audio", "*", "*"))
	if err != nil || len(stored) != 1 {
		t.Errorf("stored files: %v %v", stored, err)
	}
}
