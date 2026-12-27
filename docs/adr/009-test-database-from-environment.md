# 009 · Tests get their database from the environment

Status: accepted (2026-12-28)

## Context
Integration tests need real Postgres and Redis. The specs named testcontainers-go, which needs
Docker running on every machine that runs the tests.

## Options
testcontainers-go; servers whose address is given in environment variables; fakes.

## Decision
`NEIRO_TEST_DATABASE_URL` and `NEIRO_TEST_REDIS_URL`. CI starts them as service containers.
Locally, `scripts/testdb.sh` uses installed programs. Each test creates and drops its own database.

## Consequences
No Docker needed to develop. Without the variables these tests are skipped locally, and they fail
in CI. Local server versions can differ from CI, which has the final say.
