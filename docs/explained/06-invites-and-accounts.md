# 6 · Invites and accounts (invites built; reset and disable planned)

Spec: [01](../specs/01-accounts.md). Code: `internal/auth/invites.go`, `invite_handlers.go`,
`cmd/api/owner.go`. Queries: `queries/users.sql`, `invites.sql`.

## First owner
Nobody can invite the first user, so it is a command on the server:
```
api owner create
  ask email, name, password (never as arguments: they show in process lists and history)
  refuse if an owner exists
  hash, insert with role owner
```
**Bootstrap problem:** every access system needs one trusted way in from outside itself.
Alternative: "first visitor becomes admin", which a stranger can win.

## Invite
```
owner: create token; store hash, email, expiry (7 days); show the link once
link:  https://<server>/invite#<token>
```
The part after `#` is never sent to a server, so it stays out of access logs. The page reads it and
posts it in a request body. There is no email server: the owner sends the link themself.
Alternative: send email, which needs a provider, a domain and spam handling.

## Accept
```
begin transaction
  invite = UseInvite(hash)        none -> "link expired or already used"
  create user with invite's email, their name and password
commit
start a session
```
If creating the user fails, the rollback leaves the invite unused.

## Password reset
The owner makes a one hour link; using it sets a new hash, marks the reset used, and ends every
session and device token, because a reset often means something leaked.
Alternative: security questions, which are guessable. Avoid them.

## Removing a user
Set `disabled_at` and end all sessions and tokens. This is a **soft delete**: their tracks stay and
it can be undone. The last owner cannot be disabled.

## Rate limiting (built for login)
See `ratelimit.go`. Counting and expiry run as one Redis script, so a crash cannot leave a counter
that never expires. The client address is read by `httpx.ClientAddress`, taking
`X-Forwarded-For` from the right and only from trusted proxies.

```
key = neiro:v1:limit:login:{email}
count = INCR key; if count == 1: EXPIRE key 60s
if count > 5: 429 with Retry-After
```
| Algorithm | Note |
|---|---|
| Fixed window (above) | Simple; allows a burst at the window edge |
| Sliding window | Smoother, stores more |
| Token bucket | Allows short bursts at a steady average |

Limit by address as well as email, and trust `X-Forwarded-For` only from Caddy, since clients can
write anything in it.

## Check yourself
1. Why is the email taken from the invite, not from the accept form?
2. How could someone misuse an email-only login limit against a friend?

**Go deeper:** [invites and accounts, in depth](deep/06-invites-and-accounts.md)
