package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/Stellin-15/Neiro/backend/internal/platform/httpx"
)

// SessionCookie is the web session cookie. The __Host- prefix makes browsers
// insist that it is Secure, has Path=/ and cannot be set by a subdomain.
const SessionCookie = "__Host-neiro_session"

// CSRFHeader carries the token that proves our own page sent the request.
const CSRFHeader = "X-CSRF-Token"

// Credential is how a request signed in: a browser session or a phone.
type Credential struct {
	SessionToken string
	CSRFToken    string
	DeviceID     uuid.UUID
}

type credentialKey struct{}

// CredentialFrom returns how the current request signed in.
func CredentialFrom(ctx context.Context) Credential {
	cred, _ := ctx.Value(credentialKey{}).(Credential)
	return cred
}

// Authenticate lets only signed-in requests through. For browser requests that
// change something it also checks that our own page sent them.
func (h *Handlers) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, cred, err := h.identify(r)
		if errors.Is(err, ErrUnauthenticated) {
			httpx.WriteError(w, r, http.StatusUnauthorized, httpx.CodeUnauthenticated, "please sign in")
			return
		}
		if err != nil {
			h.internal(w, r, err)
			return
		}
		if cred.SessionToken != "" && changesData(r.Method) && !h.fromOurPage(r, cred.CSRFToken) {
			httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, "request could not be verified")
			return
		}
		ctx := context.WithValue(WithUser(r.Context(), user), credentialKey{}, cred)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (h *Handlers) identify(r *http.Request) (User, Credential, error) {
	// A request with an Authorization header is judged by it alone.
	if header := r.Header.Get("Authorization"); header != "" {
		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || token == "" {
			return User{}, Credential{}, ErrUnauthenticated
		}
		user, device, err := h.service.DeviceUser(r.Context(), token)
		return user, Credential{DeviceID: device}, err
	}
	cookie, err := r.Cookie(SessionCookie)
	if err != nil || cookie.Value == "" {
		return User{}, Credential{}, ErrUnauthenticated
	}
	user, session, err := h.service.SessionUser(r.Context(), cookie.Value)
	return user, Credential{SessionToken: cookie.Value, CSRFToken: session.CSRFToken}, err
}

func changesData(method string) bool {
	return method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions
}

// fromOurPage needs both: the Origin the browser reports, and a token only our
// page could have read.
func (h *Handlers) fromOurPage(r *http.Request, csrf string) bool {
	return r.Header.Get("Origin") == h.origin &&
		subtle.ConstantTimeCompare([]byte(r.Header.Get(CSRFHeader)), []byte(csrf)) == 1
}

// RequireOwner allows only the owner. It must come after Authenticate.
func (h *Handlers) RequireOwner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, ok := UserFrom(r.Context()); !ok || user.Role != RoleOwner {
			httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, "only the owner can do this")
			return
		}
		next.ServeHTTP(w, r)
	})
}
