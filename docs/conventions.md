# Conventions

## API
- Base path `/api/v1`. JSON with `snake_case` fields. Times in RFC 3339 UTC.
- `api/openapi.yaml` is updated **before** the handler, and client types are generated from it.
- Errors: `{"error": {"code": "not_found", "message": "...", "request_id": "..."}}`

| Status | code | When |
|---|---|---|
| 400 | invalid_request | Bad input; add `fields` with a message per field |
| 401 | unauthenticated | No valid session or token |
| 403 | forbidden | Signed in but not allowed; also a bad CSRF token |
| 404 | not_found | Missing, or private to someone else |
| 405 | method_not_allowed | The path exists, not with this method |
| 409 | conflict | Duplicate or stale version |
| 413 | too_large | Upload over the limit |
| 415 | unsupported_media | Not an accepted audio type |
| 429 | rate_limited | Send `Retry-After` |
| 507 | insufficient_storage | Disk nearly full |
| 500 | internal | Log the detail; never return it |

- Lists: `?limit=` (default 50, max 200) and `?cursor=`. Reply `{"items": [], "next_cursor": null}`.
  The cursor is opaque and encodes the sort value and id of the last item.

## Go
- `gofmt` and `golangci-lint` clean. Pass `context.Context` first.
- Wrap errors with `fmt.Errorf("doing x: %w", err)`; handle or return, not both log and return.
- No global state; pass dependencies into constructors.

## TypeScript
- `strict` mode, ESLint and Prettier. No `any` without a comment saying why.
- Server data lives in TanStack Query, not in component state.

## Logging
- `log/slog`, JSON. Fields: `request_id`, `user_id`, `route`, `status`, `duration_ms`.
- The request id is stored in job payloads and logged by the worker.
- **Never log** passwords, tokens, cookies, invite or reset links, or request bodies for auth.

## Branches, commits, pull requests
- Branches: `feat/<spec>-<name>`, `fix/<name>`, `docs/<name>`, `chore/<name>`.
- Commits follow Conventional Commits: `feat(auth): add device login`.
- One logical change per commit, tests in the same commit as the code.
- Small pull requests (aim under 400 changed lines), one spec task or bug each.
- Template: `.github/pull_request_template.md`. Merge only with passing checks.
