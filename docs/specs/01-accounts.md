# 01 · Accounts

**Goal:** only invited people get in; each can sign in on web and phone and be removed.
Rules in [security.md](../security.md). Tables: users, invites, password_resets, device_tokens.

## User flows
1. **First owner:** on the server, run `api owner create`. It asks for email, name and password
   (never as command arguments). Refused if an owner already exists.
2. **Invite:** Admin → Invite → enter email → copy the link, shown once. Valid 7 days.
3. **Accept:** open `/invite#<token>` → see the email → enter name and password → signed in.
4. **Web login / logout.**
5. **Phone login:** server address, email, password. The phone stores a device token.
6. **Forgot password:** ask the owner, who makes a reset link (valid 1 hour) → `/reset#<token>`.
   If the owner is locked out: `api user reset-password` on the server.
7. **Devices:** Settings lists phones with last use; revoke any.
8. **Remove a user:** Admin → Disable. All their sessions and tokens end at once.

Tokens sit after `#` so they are never sent in a URL or written to server logs.

No email is ever sent. An address is only the name someone signs in with; links are passed on by
the owner.

## Endpoints
| Method and path | Who | Request | Success | Errors |
|---|---|---|---|---|
| POST /auth/login | anyone | email, password | 200 user, csrf_token; cookie | 401, 429 |
| POST /auth/device-login | anyone | email, password, device_name, platform | 201 token, user | 401, 429 |
| POST /auth/logout | user | | 204; ends this session or device token | |
| GET /auth/me | user | | 200 user, csrf_token | 401 |
| POST /auth/invites | owner | email | 201 id, url, expires_at | 403, 409 email already a user |
| GET /auth/invites | owner | | 200 pending invites | |
| DELETE /auth/invites/{id} | owner | | 204 | 404 |
| POST /auth/invites/lookup | anyone | token | 200 email | 404 |
| POST /auth/accept | anyone | token, display_name, password | 201 user; cookie | 400, 404, 409 email taken, 429 |
| GET /auth/devices | user | | 200 devices | |
| DELETE /auth/devices/{id} | user | | 204 | 404 |
| PATCH /auth/me | user | display_name, or current_password and new_password | 200 | 400, 401 |
| GET /users | owner | | 200 users | 403 |
| POST /users/{id}/disable, /enable | owner | | 204 | 409 last owner |
| POST /users/{id}/password-reset | owner | | 201 url, expires_at | 404 |
| POST /auth/reset-password | anyone | token, new_password | 204 | 400, 404, 429 |

## Backend logic
- **Login:** check the rate limit; load the user by lower-cased email; verify argon2id. For an
  unknown email, verify against a dummy hash so timing matches. Unknown, wrong and disabled all
  give the same 401.
- **Web session:** stored in `redis-durable` at `neiro:v1:session:{hash}` with user id, CSRF token
  and creation time; refresh the idle expiry on use. Keep a set of each user's session hashes so
  all can be ended. A new session is made at every login.
- **Middleware order:** request id → logging → recover → authenticate (cookie or bearer) →
  CSRF (cookie requests that change data) → role check → handler.
- Every request checks `disabled_at`.
- Update `last_used_at` at most once every 5 minutes.
- **Accept:** in one transaction, mark the invite used only if unused, unexpired and unrevoked,
  then create the user. Two simultaneous accepts create one account.

Signed-out requests (login, accept, reset) have no CSRF token yet. They require a same-origin
`Origin` and a JSON body instead.
Device login is the exception to the `Origin` rule: phones send none, and it sets no cookie.

## Frontend logic
- On start call `GET /auth/me`; 401 shows login, keeping the page asked for.
- Any later 401 clears cached data and returns to login.
- The CSRF token is held in memory and added by the API client.
- Phone: token in Expo SecureStore; 401 removes it and shows login.

## Screens and states
| Screen | Loading | Errors |
|---|---|---|
| Login | button disabled with spinner | "Email or password is wrong"; "Try again in N seconds"; "Cannot reach the server. Is Tailscale on?" |
| Accept, reset | checking the link | "This link has expired or was already used. Ask the owner for a new one." |
| Devices | skeleton list | retry button; empty: "No phones signed in" |
| Admin users | skeleton list | retry button; confirm before disabling |

## Failure cases
| Case | Behaviour |
|---|---|
| `redis-durable` down | Web login and requests fail with 500; `/readyz` fails |
| Invite link opened while signed in | Offer to sign out first |
| Disabled while a song plays | The next request fails with 401 |
| Password changed elsewhere | Other sessions and tokens end |

## Tasks
1. `[agent]` Skeleton: config, logging, error format, health checks, Compose, migrations
2. `[you]` Password hashing and token helpers
3. `[you]` Sessions, login, logout, middleware, CSRF
4. `[you]` Device tokens
5. `[agent]` `owner create`, invites, accept
6. `[agent]` Plain login and invite pages
7. `[agent]` Rate limiting
8. `[agent]` Password reset, user disable, devices screen

## Tests
- [ ] Every protected endpoint refuses signed-out requests (table test over the routes)
- [ ] Member gets 403 on owner endpoints; missing CSRF token gets 403
- [ ] Used, expired and revoked invites are refused; concurrent accept makes one user
- [ ] Revoked device token and disabled user are refused at once
- [ ] Sixth login in a minute gets 429
- [ ] No token or password appears in captured logs
