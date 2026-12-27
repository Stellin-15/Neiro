package tests

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
)

func (a app) makeOwner(t *testing.T) (cookie, csrf string) {
	t.Helper()
	if _, err := a.pool.Exec(context.Background(), "UPDATE users SET role = 'owner'"); err != nil {
		t.Fatal(err)
	}
	return a.webLogin(t)
}

// invite creates an invite as the owner and returns its id and secret token.
func (a app) invite(t *testing.T, cookie, csrf, address string) (id, token string) {
	t.Helper()
	w := a.do("POST", "/api/v1/auth/invites", `{"email":"`+address+`"}`,
		"Cookie", cookie, "Origin", origin, "X-CSRF-Token", csrf)
	var out struct{ ID, URL string }
	if err := json.NewDecoder(w.Body).Decode(&out); err != nil || w.Code != 201 {
		t.Fatalf("invite: %d %v %s", w.Code, err, w.Body)
	}
	token, ok := strings.CutPrefix(out.URL, origin+"/invite#")
	if !ok {
		t.Fatalf("link: %s", out.URL)
	}
	return out.ID, token
}

func (a app) accept(token, name, pass string) int {
	body, _ := json.Marshal(map[string]string{"token": token, "display_name": name, "password": pass})
	return a.do("POST", "/api/v1/auth/accept", string(body), "Origin", origin).Code
}

func (a app) lookup(token string) (int, string) {
	w := a.do("POST", "/api/v1/auth/invites/lookup", `{"token":"`+token+`"}`, "Origin", origin)
	return w.Code, w.Body.String()
}

func TestInviteAcceptAndSignIn(t *testing.T) {
	a := newApp(t)
	cookie, csrf := a.makeOwner(t)
	_, token := a.invite(t, cookie, csrf, "Ben@Example.com")

	if code, body := a.lookup(token); code != 200 || !strings.Contains(body, "ben@example.com") {
		t.Errorf("lookup: %d %s", code, body)
	}
	body := `{"token":"` + token + `","display_name":"Ben","password":"` + password + `"}`
	w := a.do("POST", "/api/v1/auth/accept", body, "Origin", origin)
	if w.Code != 201 || len(w.Result().Cookies()) != 1 || decode(t, w.Body).User.Role != "member" {
		t.Fatalf("accept: %d %s", w.Code, w.Body)
	}
	if w := a.do("POST", "/api/v1/auth/login", loginBody("ben@example.com", password), "Origin", origin); w.Code != 200 {
		t.Errorf("login afterwards: %d", w.Code)
	}
	if code := a.accept(token, "Again", password); code != 404 {
		t.Errorf("second use: %d", code)
	}
	if code, _ := a.lookup(token); code != 404 {
		t.Errorf("lookup after use: %d", code)
	}
}

func TestInviteRefusals(t *testing.T) {
	a := newApp(t)
	cookie, csrf := a.makeOwner(t)
	headers := []string{"Cookie", cookie, "Origin", origin, "X-CSRF-Token", csrf}

	if w := a.do("POST", "/api/v1/auth/invites", `{"email":"ana@example.com"}`, headers...); w.Code != 409 {
		t.Errorf("already a user: %d", w.Code)
	}
	if w := a.do("POST", "/api/v1/auth/invites", `{"email":"Ben <b@example.com>"}`, headers...); w.Code != 400 {
		t.Errorf("bad address: %d", w.Code)
	}

	id, revoked := a.invite(t, cookie, csrf, "r@example.com")
	if w := a.do("GET", "/api/v1/auth/invites", "", "Cookie", cookie); w.Code != 200 ||
		!strings.Contains(w.Body.String(), id) || strings.Contains(w.Body.String(), revoked) {
		t.Errorf("list: %d %s", w.Code, w.Body)
	}
	if w := a.do("DELETE", "/api/v1/auth/invites/"+id, "", headers...); w.Code != 204 {
		t.Errorf("revoke: %d", w.Code)
	}
	if w := a.do("DELETE", "/api/v1/auth/invites/"+id, "", headers...); w.Code != 404 {
		t.Errorf("revoke twice: %d", w.Code)
	}

	_, expired := a.invite(t, cookie, csrf, "e@example.com")
	if _, err := a.pool.Exec(context.Background(), "UPDATE invites SET expires_at = now() - interval '1 second'"); err != nil {
		t.Fatal(err)
	}
	for name, token := range map[string]string{"revoked": revoked, "expired": expired, "made up": "nonsense"} {
		if code := a.accept(token, "X", password); code != 404 {
			t.Errorf("%s: %d", name, code)
		}
	}

	_, short := a.invite(t, cookie, csrf, "s@example.com")
	if code := a.accept(short, "", "short"); code != 400 {
		t.Errorf("weak details: %d", code)
	}
	if code := a.accept(short, "Sam", password); code != 201 {
		t.Errorf("a refused attempt must not burn the invite: %d", code)
	}
}

func TestOnlyTheOwnerInvites(t *testing.T) {
	a := newApp(t)
	cookie, csrf := a.webLogin(t) // a member
	headers := []string{"Cookie", cookie, "Origin", origin, "X-CSRF-Token", csrf}
	for _, route := range [][2]string{
		{"POST", "/api/v1/auth/invites"}, {"GET", "/api/v1/auth/invites"},
		{"DELETE", "/api/v1/auth/invites/00000000-0000-0000-0000-000000000000"},
	} {
		if w := a.do(route[0], route[1], `{"email":"x@example.com"}`, headers...); w.Code != 403 {
			t.Errorf("%v: %d", route, w.Code)
		}
	}
}

func TestAcceptAtTheSameTimeMakesOneAccount(t *testing.T) {
	a := newApp(t)
	cookie, csrf := a.makeOwner(t)
	_, token := a.invite(t, cookie, csrf, "c@example.com")

	codes := make([]int, 4)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Go(func() { codes[i] = a.accept(token, "C", password) })
	}
	wg.Wait()

	created := 0
	for _, code := range codes {
		if code == 201 {
			created++
		}
	}
	if created != 1 {
		t.Errorf("accounts created: %d (%v)", created, codes)
	}
}

func TestCreateOwner(t *testing.T) {
	ctx := context.Background()
	a := newApp(t)
	if _, err := a.service.CreateOwner(ctx, "o@example.com", "O", "short"); !errors.Is(err, auth.ErrPasswordLength) {
		t.Errorf("weak password: %v", err)
	}
	if _, err := a.service.CreateOwner(ctx, "not an email", "O", password); !errors.Is(err, auth.ErrInvalidEmail) {
		t.Errorf("bad email: %v", err)
	}
	if _, err := a.service.CreateOwner(ctx, "O@Example.com", "O", password); err != nil {
		t.Fatal(err)
	}
	if _, err := a.service.CreateOwner(ctx, "p@example.com", "P", password); !errors.Is(err, auth.ErrOwnerExists) {
		t.Errorf("second owner: %v", err)
	}
}
