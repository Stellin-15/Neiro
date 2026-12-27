# 5 · Login, sessions and permissions, in depth

[Overview](../05-login-and-sessions.md) · Code: `backend/internal/auth/session.go`

The Go below is shortened to show the logic; the files in `backend/internal/auth/` are the truth.
Rate limiting is not built yet.

## `Create`, line by line
```go
token, hash, err := NewToken()        // token: cookie. hash: Redis key
csrf, _, err := NewToken()            // second secret, for forged-request defence
session := Session{UserID, CSRFToken: csrf, CreatedAt: s.now().UTC()}
data, err := json.Marshal(session)    // struct -> bytes
s.rdb.TxPipelined(ctx, func(tx) error {
    tx.Set(ctx, SessionKey(hash), data, SessionIdleTimeout)
    tx.SAdd(ctx, UserSessionsKey(userID), hex.EncodeToString(hash))
    tx.Expire(ctx, UserSessionsKey(userID), SessionMaxAge)
})
```
`s.now` instead of `time.Now` lets a test jump 91 days. `TxPipelined` sends `MULTI ... EXEC`, so no
other command runs between them. A Redis transaction does not roll back a command that fails while
executing; it guarantees they run together.

## `Get`
```go
data, err := rdb.Get(ctx, SessionKey(HashToken(token))).Bytes()
if errors.Is(err, redis.Nil) { return Session{}, ErrNoSession }
if err != nil               { return Session{}, fmt.Errorf("read session: %w", err) }
json.Unmarshal(data, &session)
left := SessionMaxAge - now().Sub(session.CreatedAt)
if left <= 0 { delete; return ErrNoSession }
rdb.Expire(ctx, key, min(SessionIdleTimeout, left))
```
## A timeline
```
day 0    login           expires day 30
day 25   request         expires day 55
day 80   request         expires day 90   (capped, not 110)
day 91   request         refused
```

## Login as a whole
```go
if !limiter.Allow(email, ip) { return 429 }
user, err := queries.GetUserByEmail(ctx, email)
hash := user.PasswordHash
if errors.Is(err, pgx.ErrNoRows) { hash = dummyHash }   // same work either way
else if err != nil { return 500 }

select { case slots <- struct{}{}: defer func(){ <-slots }()
         case <-ctx.Done(): return }
ok, err := VerifyPassword(password, hash)
if !ok || user is missing || user.DisabledAt != nil { return 401 }
```
`slots := make(chan struct{}, 4)` is the semaphore: the fifth send blocks until someone receives.

A new session at every login prevents **session fixation**, where an attacker plants a known id
before you log in.

## CSRF, concretely
`evil.example` contains a form that posts to Neiro. Your browser would attach Neiro's cookie.
- `SameSite=Lax` stops the cookie on cross-site POSTs.
- "Site" is broader than origin (subdomains count as the same site), so also require `Origin` to
  match and `X-CSRF-Token` to equal the session's. Another origin cannot read your token.

## XSS beats CSRF defences
Script running *inside* your page can read the CSRF token and send requests as you. `HttpOnly`
stops it stealing the cookie, not using it. So the real defence is never rendering input as HTML,
plus a **Content Security Policy** restricting which scripts run.

## Authorisation: put it in the query
```go
// fragile: fetch, then remember to compare the owner
// sturdy:  SELECT ... WHERE id = $1 AND owner_id = $2
```
Models you will meet:
| Model | Rule | Seen in |
|---|---|---|
| Ownership | yours or not | Neiro playlists |
| **RBAC** (roles) | owners may invite | Neiro's two roles, GitHub organisations, AWS groups |
| **ABAC** (attributes) | if department matches and it is office hours | AWS IAM conditions |
| **ReBAC** (relationships) | editor of a folder, so editor of its files | Google Drive (Google's Zanzibar paper) |

## In other systems
- **Banks** use short idle timeouts; **Gmail** keeps you signed in for months and watches for unusual
  activity. Same mechanism, different numbers for different risk.
- **"Sign out of all devices"** in Netflix or Google is `DeleteAllForUser`.
- **JWT at scale:** services issue a short access token (minutes) plus a revocable **refresh token**,
  accepting that revocation takes a few minutes in exchange for no lookups.
- **OAuth** lets one app act for you without your password; **OpenID Connect** adds identity on top.

## Try it
After login exists, copy the cookie into `curl`, log out in the browser, and run it again.

## Questions, with answers
1. *Redis is down. 401 or 500?* 500. A 401 would log everyone out on screen and hide the fault.
2. *Why is the role not stored in the session?* A demotion would not apply until the session ended.
