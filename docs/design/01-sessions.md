# Login and sessions (stage 1 PR 4, spec 01 tasks 3 and 4)

## Goal
Web login with a cookie and CSRF token, phone login with a bearer token, logout, and middleware.
**Out of scope:** invites (PR 5), password reset (PR 11). Login rate limiting was added here
afterwards, at the owner's request.

## Approach
Sessions are random tokens looked up in `redis-durable` (ADR 007). The alternative, signed tokens
(JWT), needs no lookup but cannot be revoked at once.

## Steps, one commit each, written in turns
1. `SessionStore.Create` (Claude)
2. `SessionStore.Get` (owner)
3. `Delete` (Claude) and `DeleteAllForUser` (owner)
4. `Service.Login` and `DeviceLogin`, with a limit on simultaneous hashing
5. Middleware: authenticate, CSRF and `Origin`, require owner
6. Handlers and OpenAPI

## Redis keys
- `neiro:v1:session:{hex of token hash}`: user id, CSRF token, creation time. Expires after 30
  idle days, and never lives past 90 days.
- `neiro:v1:user_sessions:{user id}`: set of that user's hashes, to end them all.

## Failure and security points
- Only the token's hash is stored.
- Redis being down is a 500, never "not signed in".
- The role and `disabled_at` are read from the database on every request, not kept in the session.
- Unknown email, wrong password and disabled account give the same 401 in the same time.

## Tests
From spec 01: signed-out refused, CSRF 403, revoked and disabled refused, expiry, no secrets in logs.
