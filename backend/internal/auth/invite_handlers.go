package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Stellin-15/Neiro/backend/internal/platform/db"
	"github.com/Stellin-15/Neiro/backend/internal/platform/httpx"
)

// Guessing a link is hopeless, but each attempt costs a query.
const (
	linkLimit  = 10
	linkWindow = time.Hour
)

type inviteBody struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	ExpiresAt time.Time `json:"expires_at"`
	URL       string    `json:"url,omitempty"` // only when just created
}

func toInvite(i db.Invite) inviteBody {
	return inviteBody{ID: i.ID.String(), Email: i.Email, ExpiresAt: i.ExpiresAt}
}

func (h *Handlers) createInvite(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if !h.decode(w, r, &body) {
		return
	}
	user, _ := UserFrom(r.Context())
	invite, token, err := h.service.CreateInvite(r.Context(), user.ID, body.Email)
	if err != nil {
		h.accountError(w, r, err)
		return
	}
	out := toInvite(invite)
	// After "#", so the secret never reaches a server log.
	out.URL = h.origin + "/invite#" + token
	noStore(w)
	httpx.WriteJSON(w, http.StatusCreated, out)
}

func (h *Handlers) listInvites(w http.ResponseWriter, r *http.Request) {
	invites, err := h.service.OpenInvites(r.Context())
	if err != nil {
		h.internal(w, r, err)
		return
	}
	items := make([]inviteBody, len(invites))
	for i, invite := range invites {
		items[i] = toInvite(invite)
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handlers) revokeInvite(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err == nil {
		err = h.service.RevokeInvite(r.Context(), id)
	} else {
		err = ErrInviteInvalid
	}
	if err != nil {
		h.accountError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// signedOut checks what every request without a session must pass.
func (h *Handlers) signedOut(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.Header.Get("Origin") != h.origin {
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, "request could not be verified")
		return false
	}
	key := "link:address:" + httpx.ClientAddress(r, h.proxies)
	ok, retry, err := h.limiter.Allow(r.Context(), key, linkLimit, linkWindow)
	if err != nil {
		h.internal(w, r, err)
		return false
	}
	if !ok {
		tooMany(w, r, retry)
		return false
	}
	return h.decode(w, r, dst)
}

func (h *Handlers) lookupInvite(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token string `json:"token"`
	}
	if !h.signedOut(w, r, &body) {
		return
	}
	email, err := h.service.LookupInvite(r.Context(), body.Token)
	if err != nil {
		h.accountError(w, r, err)
		return
	}
	noStore(w)
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"email": email})
}

func (h *Handlers) accept(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token       string `json:"token"`
		DisplayName string `json:"display_name"`
		Password    string `json:"password"`
	}
	if !h.signedOut(w, r, &body) {
		return
	}
	token, session, user, err := h.service.Accept(r.Context(), body.Token, body.DisplayName, body.Password)
	if err != nil {
		h.accountError(w, r, err)
		return
	}
	http.SetCookie(w, cookie(token, int(SessionMaxAge.Seconds())))
	noStore(w)
	httpx.WriteJSON(w, http.StatusCreated, sessionBody{User: toBody(user), CSRFToken: session.CSRFToken})
}

// accountError turns the rules' errors into replies.
func (h *Handlers) accountError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrInvalidEmail):
		httpx.WriteInvalid(w, r, map[string]string{"email": err.Error()})
	case errors.Is(err, ErrInvalidName):
		httpx.WriteInvalid(w, r, map[string]string{"display_name": err.Error()})
	case errors.Is(err, ErrPasswordLength):
		httpx.WriteInvalid(w, r, map[string]string{"password": err.Error()})
	case errors.Is(err, ErrInviteInvalid):
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, err.Error())
	case errors.Is(err, ErrAlreadyUser):
		httpx.WriteError(w, r, http.StatusConflict, httpx.CodeConflict, err.Error())
	default:
		h.internal(w, r, err)
	}
}
