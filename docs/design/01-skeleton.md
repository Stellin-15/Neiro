# Skeleton (spec 01, task 1; stage 1 PR 1)

## Goal
An `api` program that starts, logs, answers health checks and returns errors in one shape.
**Out of scope:** database, Redis, login.

## Approach
`cmd/api` wires small packages in `internal/platform`; `chi` routes. The alternative, a single
`main.go`, is quicker now but cannot be tested in parts.

## Files
`config`, `logging`, `httpx`, `health`, `auth/context.go`, `cmd/api`, Dockerfile, Compose, CI.

## Failure and security points
- A bad setting stops startup with a message naming it.
- Request ids are made by the server, never taken from the client.
- Logs hold the route pattern, not the path or query, so tokens cannot leak into them.
- A panic returns `internal` without detail and the server keeps running.
- The container runs as non-root and is published on `127.0.0.1` only (Caddy takes over in PR 10).
- No write timeout on the server: it would cut off long streams later.

## Tests
- Defaults load; a bad log level or address is refused
- Errors have code, message and request id
- JSON bodies that are too large, not JSON, or have unknown fields are refused
- Access log has route, status, duration and user id, and no query string
- `/healthz` is 200; `/readyz` is 503 when a required check fails, 200 when only an optional one does
- Unknown route 404, wrong method 405, panic 500, all in the error shape

## Review against the specs
- `/readyz` has no real checks until PR 2 adds Postgres and Redis. Compose gains them then.
- Added a `method_not_allowed` code, missing from the conventions.
- `user_id` must reach a log line written outside the login middleware, so the request context
  holds a small record that login fills in.
