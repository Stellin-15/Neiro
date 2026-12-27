# Database (stage 1 PR 2)

## Goal
The stage 1 tables, typed queries, one connection pool, two Redis clients, and a real `/readyz`.
**Out of scope:** queries for upload and plays (they arrive with those features), later tables.

## Approach
SQL migrations (goose) built into the program, and `sqlc` to turn SQL into typed Go. The
alternative, an ORM, hides the SQL, which is one of the things this project is for learning.

## Failure and security points
- Connecting is lazy, so the program starts while the database does, and `/readyz` reports it.
- A bad connection URL is reported without printing it, since it holds the password.
- Losing `redis-cache` is reported but does not make the program unready.
- Migrations run as a separate step before `api` starts.

## Tests
Up, down, up; duplicate email in another case; unknown role; invite used once and not after
expiry; another user cannot revoke a device; disabled user's token refused; duplicate checksum.

## Review
Tests use a server given by environment variables, not testcontainers
([ADR 009](../adr/009-test-database-from-environment.md)).
