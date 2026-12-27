package auth

import (
	"encoding/hex"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/Stellin-15/Neiro/backend/internal/platform/db"
	"github.com/Stellin-15/Neiro/backend/internal/platform/httpx"
	"github.com/Stellin-15/Neiro/backend/internal/platform/logging"
)

// Login attempts allowed for one email, and for one address (docs/security.md).
const (
	loginLimit  = 5
	loginWindow = time.Minute
)

// HandlerConfig is what the handlers need.
type HandlerConfig struct {
	Service *Service
	Limiter *RateLimiter
	Origin  string // the address browsers use, such as https://host
	// TrustedProxies may say who the real client is. Empty trusts nobody.
	TrustedProxies []netip.Prefix
	Logger         *slog.Logger
}

// Handlers turn HTTP requests into Service calls and back.
type Handlers struct {
	service *Service
	limiter *RateLimiter
	origin  string
	proxies []netip.Prefix
	logger  *slog.Logger
}

// NewHandlers builds the handlers.
func NewHandlers(c HandlerConfig) *Handlers {
	return &Handlers{service: c.Service, limiter: c.Limiter, origin: c.Origin, proxies: c.TrustedProxies, logger: c.Logger}
}

// Register adds the routes. Logins and invite links are open to everyone.
func (h *Handlers) Register(r chi.Router) {
	r.Post("/api/v1/auth/login", h.login)
	r.Post("/api/v1/auth/device-login", h.deviceLogin)
	r.Post("/api/v1/auth/invites/lookup", h.lookupInvite)
	r.Post("/api/v1/auth/accept", h.accept)
	r.Group(func(r chi.Router) {
		r.Use(h.Authenticate)
		r.Post("/api/v1/auth/logout", h.logout)
		r.Get("/api/v1/auth/me", h.me)
		r.Group(func(r chi.Router) {
			r.Use(h.RequireOwner)
			r.Post("/api/v1/auth/invites", h.createInvite)
			r.Get("/api/v1/auth/invites", h.listInvites)
			r.Delete("/api/v1/auth/invites/{id}", h.revokeInvite)
		})
	})
}

type userBody struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
}

func toBody(u db.User) userBody {
	return userBody{ID: u.ID.String(), Email: u.Email, DisplayName: u.DisplayName, Role: u.Role}
}

type sessionBody struct {
	User      userBody `json:"user"`
	CSRFToken string   `json:"csrf_token,omitempty"`
}

func (h *Handlers) login(w http.ResponseWriter, r *http.Request) {
	// There is no session yet, so no CSRF token. The Origin check stops another
	// site from signing a visitor into an account of its choosing.
	if r.Header.Get("Origin") != h.origin {
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, "request could not be verified")
		return
	}
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !h.decode(w, r, &body) || !h.allowLogin(w, r, body.Email) {
		return
	}
	token, session, user, err := h.service.Login(r.Context(), body.Email, body.Password)
	if err != nil {
		h.loginFailed(w, r, err)
		return
	}
	http.SetCookie(w, cookie(token, int(SessionMaxAge.Seconds())))
	noStore(w)
	httpx.WriteJSON(w, http.StatusOK, sessionBody{User: toBody(user), CSRFToken: session.CSRFToken})
}

func (h *Handlers) deviceLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email      string `json:"email"`
		Password   string `json:"password"`
		DeviceName string `json:"device_name"`
		Platform   string `json:"platform"`
	}
	if !h.decode(w, r, &body) {
		return
	}
	fields := map[string]string{}
	name := strings.TrimSpace(body.DeviceName)
	if n := utf8.RuneCountInString(name); n < 1 || n > 80 {
		fields["device_name"] = "must be 1 to 80 characters"
	}
	if body.Platform != "android" && body.Platform != "ios" {
		fields["platform"] = "must be android or ios"
	}
	if len(fields) > 0 {
		httpx.WriteInvalid(w, r, fields)
		return
	}
	if !h.allowLogin(w, r, body.Email) {
		return
	}
	token, user, err := h.service.DeviceLogin(r.Context(), body.Email, body.Password, name, body.Platform)
	if err != nil {
		h.loginFailed(w, r, err)
		return
	}
	noStore(w)
	httpx.WriteJSON(w, http.StatusCreated, struct {
		Token string   `json:"token"`
		User  userBody `json:"user"`
	}{token, toBody(user)})
}

func (h *Handlers) logout(w http.ResponseWriter, r *http.Request) {
	user, _ := UserFrom(r.Context())
	cred := CredentialFrom(r.Context())
	if err := h.service.Logout(r.Context(), user, cred); err != nil {
		h.internal(w, r, err)
		return
	}
	if cred.SessionToken != "" {
		http.SetCookie(w, cookie("", -1))
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) me(w http.ResponseWriter, r *http.Request) {
	user, _ := UserFrom(r.Context())
	profile, err := h.service.Profile(r.Context(), user.ID)
	if err != nil {
		h.internal(w, r, err)
		return
	}
	noStore(w)
	httpx.WriteJSON(w, http.StatusOK, sessionBody{User: toBody(profile), CSRFToken: CredentialFrom(r.Context()).CSRFToken})
}

// allowLogin counts the attempt against the email and against the address,
// before any password work is done. It writes the reply when refusing.
func (h *Handlers) allowLogin(w http.ResponseWriter, r *http.Request, email string) bool {
	// The email is hashed so that Redis does not hold a list of addresses.
	account := hex.EncodeToString(HashToken(strings.ToLower(strings.TrimSpace(email))))
	var wait time.Duration
	for _, key := range []string{
		"login:email:" + account,
		"login:address:" + httpx.ClientAddress(r, h.proxies),
	} {
		ok, retry, err := h.limiter.Allow(r.Context(), key, loginLimit, loginWindow)
		if err != nil {
			h.internal(w, r, err)
			return false
		}
		if !ok {
			wait = max(wait, retry, time.Second)
		}
	}
	if wait == 0 {
		return true
	}
	tooMany(w, r, wait)
	return false
}

// tooMany sends a 429 saying when to try again.
func tooMany(w http.ResponseWriter, r *http.Request, wait time.Duration) {
	w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(max(wait, time.Second).Seconds()))))
	httpx.WriteError(w, r, http.StatusTooManyRequests, httpx.CodeRateLimited, "too many attempts, try again shortly")
}

func cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: SessionCookie, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	}
}

// noStore keeps replies that hold tokens out of every cache.
func noStore(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
}

func (h *Handlers) decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	err := httpx.DecodeJSON(w, r, dst)
	switch {
	case err == nil:
		return true
	case errors.Is(err, httpx.ErrTooLarge):
		httpx.WriteError(w, r, http.StatusRequestEntityTooLarge, httpx.CodeTooLarge, err.Error())
	default:
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidRequest, err.Error())
	}
	return false
}

func (h *Handlers) loginFailed(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, ErrBadCredentials) {
		httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated, err.Error())
		return
	}
	h.internal(w, r, err)
}

// internal logs the detail and tells the client nothing about it.
func (h *Handlers) internal(w http.ResponseWriter, r *http.Request, err error) {
	h.logger.Error("request failed", "request_id", logging.FromContext(r.Context()).RequestID, "error", err)
	httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, "something went wrong")
}
