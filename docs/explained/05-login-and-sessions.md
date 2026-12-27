# 5 · Login, sessions and permissions

Built. Code in `backend/internal/auth/`:

| File | Holds |
|---|---|
| `session.go` | sessions in Redis: create, get, delete, delete all |
| `service.go` | the rules: check credentials, log in, resolve a token, log out |
| `middleware.go` | signed in? from our page? owner? |
| `handlers.go` | read the request, check the rate limit, call the service, write the reply |
| `ratelimit.go` | count attempts in Redis |

Read them in that order: each uses only the ones above it, plus the database.

**Authentication** asks "who are you?". **Authorisation** asks "may you do this?".

## Why sessions
HTTP remembers nothing between requests. After login the server hands out a token that the client
sends each time.

| Option | How | Trade-off |
|---|---|---|
| **Server session** (chosen) | Random token; server looks it up | One lookup per request; revoke instantly |
| **JWT** | Signed data the server can verify alone | No lookup; hard to revoke before expiry |
| **OAuth / Google sign-in** | Someone else checks identity | Less to build; depends on them; you learn less |
| **Passkeys** | Key pair on the device | No password to steal; a later addition |

## Web login
```
check rate limit for this email and address
user = find by email (ignoring case)
if no user: verify against a fixed dummy hash      (same time as a real check)
ok = VerifyPassword(...)
if not ok, or no user, or disabled: 401 "email or password is wrong"
token, session = sessions.Create(user)
set cookie; reply with user and CSRF token
```
One message for every failure, and equal timing, so nobody can learn which emails exist
(**user enumeration**).

**Limiting hashing:** a channel with, say, 4 slots. Take a slot, hash, give it back. Others wait,
and give up if the request is cancelled. This is a **semaphore**.

## `Create`
```
token = new random token; csrf = another
store at neiro:v1:session:{hash of token}: {user_id, csrf_token, created_at}, expires in 30 days
add the hash to neiro:v1:user_sessions:{user_id}
both writes in one Redis transaction
```
The set exists so "sign out everywhere" can find them all. Without the transaction a session could
exist outside the set and survive.

## `Get`
```
read the key; missing -> ErrNoSession; Redis failing -> that error (a 500, not a 401)
age past 90 days -> delete, ErrNoSession
push expiry back: min(30 days, time left to 90 days)
```
Two clocks: an **idle** timeout (forgotten devices end) and an **absolute** one (a stolen token
cannot live for ever). `Delete` removes the key and set entry. `DeleteAllForUser` is a small **Lua
script**: Redis runs it with nothing in between, so a login at the same moment cannot escape it.

## Cookies
`__Host-neiro_session=...; HttpOnly; Secure; SameSite=Lax; Path=/`

| Flag | Stops |
|---|---|
| HttpOnly | Page scripts reading it, limiting **XSS** (injected script) |
| Secure | Being sent unencrypted |
| SameSite=Lax | Most cross-site requests carrying it |
| `__Host-` | A subdomain overwriting it |

Alternative: keep a token in `localStorage`. Simple, and any injected script can steal it.

## CSRF
The browser attaches cookies automatically, so another site could make your browser send
`DELETE /tracks/...`. Defence: change requests must carry `X-CSRF-Token` matching the session, and
a same-origin `Origin`. The other site cannot read your token. Phone requests send the token
themselves, not automatically, so they need no CSRF check.

## Phones
`POST /auth/device-login` creates a row in `device_tokens` and returns the token once. The app keeps
it in secure storage and sends `Authorization: Bearer <token>`. It does not expire by itself; you
revoke it in Settings.

## Middleware
```
authenticate: bearer header? look up device token (joined to user, not revoked, not disabled)
              else cookie? sessions.Get, then load user, refuse if disabled
              neither -> 401
csrf:         cookie requests that change data
requireOwner: role must be owner, else 403
```
The role is read from the database each time, so demoting or disabling works at once.

## 401, 403, 404
401: not signed in. 403: signed in, not allowed. 404 for another user's private things, so their
existence stays hidden.

## Check yourself
1. Redis restarts and loses everything. What do users experience? Why is AOF on?
2. Why does `SameSite` not replace the CSRF token entirely?

**Go deeper:** [login and sessions, in depth](deep/05-login-and-sessions.md)
