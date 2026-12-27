package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
	"github.com/Stellin-15/Neiro/backend/internal/platform/db"
	"github.com/Stellin-15/Neiro/backend/internal/platform/dbtest"
	"github.com/Stellin-15/Neiro/backend/internal/platform/logging"
)

const (
	origin   = "https://neiro.test"
	email    = "ana@example.com"
	password = "correct horse battery"
)

type app struct {
	router  *chi.Mux
	pool    *pgxpool.Pool
	logs    *bytes.Buffer
	service *auth.Service
}

// newApp builds the real handlers on a fresh database with one member.
func newApp(t *testing.T) app {
	t.Helper()
	rdb := testRedis(t)
	pool := dbtest.New(t)
	queries := db.New(pool)
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := queries.CreateUser(context.Background(), db.CreateUserParams{
		Email: email, DisplayName: "Ana", PasswordHash: hash, Role: "member",
	}); err != nil {
		t.Fatal(err)
	}
	service, err := auth.NewService(pool, auth.NewSessionStore(rdb, nil))
	if err != nil {
		t.Fatal(err)
	}
	logs := &bytes.Buffer{}
	logger := logging.New(logs, slog.LevelDebug)
	handlers := auth.NewHandlers(auth.HandlerConfig{
		Service: service,
		Limiter: auth.NewRateLimiter(rdb, "neiro:test:"+uuid.NewString()+":"),
		Origin:  origin,
		Logger:  logger,
	})
	router := chi.NewRouter()
	router.Use(logging.Requests(logger))
	handlers.Register(router)
	router.With(handlers.Authenticate, handlers.RequireOwner).Get("/owner-only", func(http.ResponseWriter, *http.Request) {})
	return app{router: router, pool: pool, logs: logs, service: service}
}

func (a app) do(method, path, body string, headers ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, r)
	return w
}

func decode(t *testing.T, r io.Reader) (out struct {
	CSRFToken string `json:"csrf_token"`
	Token     string `json:"token"`
	User      struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	} `json:"user"`
}) {
	t.Helper()
	if err := json.NewDecoder(r).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

func loginBody(email, password string) string {
	data, _ := json.Marshal(map[string]string{"email": email, "password": password})
	return string(data)
}

// webLogin returns the Cookie header value and the CSRF token.
func (a app) webLogin(t *testing.T) (cookie, csrf string) {
	t.Helper()
	w := a.do("POST", "/api/v1/auth/login", loginBody("ANA@example.com", password), "Origin", origin)
	if w.Code != 200 {
		t.Fatalf("login: %d %s", w.Code, w.Body)
	}
	c := w.Result().Cookies()[0]
	if c.Name != "__Host-neiro_session" || !c.HttpOnly || !c.Secure || c.Path != "/" || c.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie flags: %+v", c)
	}
	return c.Name + "=" + c.Value, decode(t, w.Body).CSRFToken
}

func (a app) deviceLogin(t *testing.T) string {
	t.Helper()
	body := `{"email":"` + email + `","password":"` + password + `","device_name":"Pixel","platform":"android"}`
	w := a.do("POST", "/api/v1/auth/device-login", body)
	if w.Code != 201 {
		t.Fatalf("device login: %d %s", w.Code, w.Body)
	}
	return "Bearer " + decode(t, w.Body).Token
}

func TestWebLoginMeLogout(t *testing.T) {
	a := newApp(t)
	cookie, csrf := a.webLogin(t)

	w := a.do("GET", "/api/v1/auth/me", "", "Cookie", cookie)
	if me := decode(t, w.Body); w.Code != 200 || me.User.Email != email || me.CSRFToken != csrf {
		t.Errorf("me: %d %+v", w.Code, me)
	}
	for name, headers := range map[string][]string{
		"no csrf token": {"Cookie", cookie, "Origin", origin},
		"wrong token":   {"Cookie", cookie, "Origin", origin, "X-CSRF-Token", "nope"},
		"other site":    {"Cookie", cookie, "Origin", "https://evil.example", "X-CSRF-Token", csrf},
		"no origin":     {"Cookie", cookie, "X-CSRF-Token", csrf},
	} {
		if w := a.do("POST", "/api/v1/auth/logout", "", headers...); w.Code != 403 {
			t.Errorf("%s: got %d", name, w.Code)
		}
	}
	w = a.do("POST", "/api/v1/auth/logout", "", "Cookie", cookie, "Origin", origin, "X-CSRF-Token", csrf)
	if w.Code != 204 || w.Result().Cookies()[0].MaxAge >= 0 {
		t.Errorf("logout: %d %v", w.Code, w.Result().Cookies())
	}
	if w := a.do("GET", "/api/v1/auth/me", "", "Cookie", cookie); w.Code != 401 {
		t.Errorf("after logout: %d", w.Code)
	}
}

func TestLoginFailuresLookTheSame(t *testing.T) {
	a := newApp(t)
	try := func(body string) string {
		w := a.do("POST", "/api/v1/auth/login", body, "Origin", origin)
		var out struct {
			Error struct{ Code, Message string }
		}
		if err := json.NewDecoder(w.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return http.StatusText(w.Code) + "|" + out.Error.Code + "|" + out.Error.Message
	}
	wrong := try(loginBody(email, "wrong password here"))
	unknown := try(loginBody("nobody@example.com", password))
	if _, err := a.pool.Exec(context.Background(), "UPDATE users SET disabled_at = now()"); err != nil {
		t.Fatal(err)
	}
	disabled := try(loginBody(email, password))
	if !strings.HasPrefix(wrong, "Unauthorized|unauthenticated|") || unknown != wrong || disabled != wrong {
		t.Errorf("answers differ: %q %q %q", wrong, unknown, disabled)
	}
	if w := a.do("POST", "/api/v1/auth/login", loginBody(email, password), "Origin", "https://evil.example"); w.Code != 403 {
		t.Errorf("login from another site: %d", w.Code)
	}
}

func TestDeviceLogin(t *testing.T) {
	a := newApp(t)
	bearer := a.deviceLogin(t)
	if w := a.do("GET", "/api/v1/auth/me", "", "Authorization", bearer); w.Code != 200 {
		t.Errorf("me: %d", w.Code)
	}
	cookie, _ := a.webLogin(t)
	if w := a.do("GET", "/api/v1/auth/me", "", "Authorization", "Bearer wrong", "Cookie", cookie); w.Code != 401 {
		t.Errorf("a bad token must not fall back to the cookie: %d", w.Code)
	}
	// No CSRF token or Origin: a browser never sends this header by itself.
	if w := a.do("POST", "/api/v1/auth/logout", "", "Authorization", bearer); w.Code != 204 {
		t.Errorf("logout: %d", w.Code)
	}
	if w := a.do("GET", "/api/v1/auth/me", "", "Authorization", bearer); w.Code != 401 {
		t.Errorf("revoked token: %d", w.Code)
	}
	w := a.do("POST", "/api/v1/auth/device-login",
		`{"email":"`+email+`","password":"`+password+`","device_name":"","platform":"windows"}`)
	if w.Code != 400 || !strings.Contains(w.Body.String(), `"platform"`) || !strings.Contains(w.Body.String(), `"device_name"`) {
		t.Errorf("bad device: %d %s", w.Code, w.Body)
	}
}

func TestDisabledUserIsRefusedAtOnce(t *testing.T) {
	a := newApp(t)
	cookie, _ := a.webLogin(t)
	bearer := a.deviceLogin(t)
	if _, err := a.pool.Exec(context.Background(), "UPDATE users SET disabled_at = now()"); err != nil {
		t.Fatal(err)
	}
	for _, headers := range [][]string{{"Cookie", cookie}, {"Authorization", bearer}} {
		if w := a.do("GET", "/api/v1/auth/me", "", headers...); w.Code != 401 {
			t.Errorf("%s: got %d", headers[0], w.Code)
		}
	}
}

func TestRolesAreReadEveryTime(t *testing.T) {
	a := newApp(t)
	cookie, _ := a.webLogin(t)
	if w := a.do("GET", "/owner-only", "", "Cookie", cookie); w.Code != 403 {
		t.Errorf("member: %d", w.Code)
	}
	if _, err := a.pool.Exec(context.Background(), "UPDATE users SET role = 'owner'"); err != nil {
		t.Fatal(err)
	}
	if w := a.do("GET", "/owner-only", "", "Cookie", cookie); w.Code != 200 {
		t.Errorf("promoted: %d", w.Code)
	}
}

// Every route is protected unless it is on this list, so a new one cannot be
// left open by accident.
func TestSignedOutRequestsAreRefused(t *testing.T) {
	a := newApp(t)
	public := map[string]bool{
		"POST /api/v1/auth/login": true, "POST /api/v1/auth/device-login": true,
		"POST /api/v1/auth/invites/lookup": true, "POST /api/v1/auth/accept": true,
	}
	err := chi.Walk(a.router, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if w := a.do(method, route, ""); !public[method+" "+route] && w.Code != 401 {
			t.Errorf("%s %s: got %d", method, route, w.Code)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSecretsStayOutOfLogs(t *testing.T) {
	a := newApp(t)
	cookie, csrf := a.webLogin(t)
	bearer := a.deviceLogin(t)
	a.do("POST", "/api/v1/auth/login", loginBody(email, "wrong password here"), "Origin", origin)
	a.do("GET", "/api/v1/auth/me", "", "Cookie", cookie)
	secrets := []string{password, "wrong password here", csrf,
		strings.SplitN(cookie, "=", 2)[1], strings.TrimPrefix(bearer, "Bearer ")}
	for _, secret := range secrets {
		if strings.Contains(a.logs.String(), secret) {
			t.Errorf("a secret was logged: %s", a.logs)
		}
	}
}

// doFrom is do with a chosen client address.
func (a app) doFrom(address, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", origin)
	r.RemoteAddr = address + ":1000"
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, r)
	return w
}

func TestLoginIsRateLimited(t *testing.T) {
	a := newApp(t)
	wrong := loginBody(email, "wrong password here")
	for i := 1; i <= 5; i++ {
		if w := a.doFrom("192.0.2.1", wrong); w.Code != 401 {
			t.Fatalf("attempt %d: got %d", i, w.Code)
		}
	}
	// The sixth is refused even with the right password.
	w := a.doFrom("192.0.2.1", loginBody(email, password))
	seconds, err := strconv.Atoi(w.Header().Get("Retry-After"))
	if w.Code != 429 || err != nil || seconds < 1 || seconds > 60 {
		t.Errorf("sixth attempt: %d, Retry-After %q", w.Code, w.Header().Get("Retry-After"))
	}
	// Changing address does not help against one account, however it is written.
	if w := a.doFrom("192.0.2.2", loginBody("  ANA@Example.com ", password)); w.Code != 429 {
		t.Errorf("same email, new address: got %d", w.Code)
	}
	// Changing account does not help from one address.
	if w := a.doFrom("192.0.2.1", loginBody("someone@example.com", password)); w.Code != 429 {
		t.Errorf("new email, same address: got %d", w.Code)
	}
	// Both logins share the count.
	body := `{"email":"` + email + `","password":"` + password + `","device_name":"Pixel","platform":"android"}`
	if w := a.do("POST", "/api/v1/auth/device-login", body); w.Code != 429 {
		t.Errorf("device login: got %d", w.Code)
	}
	// Someone else is not affected.
	if w := a.doFrom("192.0.2.3", loginBody("other@example.com", password)); w.Code != 401 {
		t.Errorf("unrelated login: got %d", w.Code)
	}
}
