# Testing

## The rule
No behaviour changes without a test. A bug fix starts with a test that fails.

## Layers
| Layer | Tool | Covers | Runs |
|---|---|---|---|
| Unit | Go `testing`, Vitest | Business rules, no network | Locally and CI |
| Integration | Go `testing` | Handlers and SQL against real Postgres and Redis | Locally and CI |
| End to end | Playwright | Login, upload, play | CI, from stage 3 |
| Load | k6 | Latency and errors under load | By hand, see scaling.md |

- Test audio is generated with ffmpeg during the test. No music is committed. Upload tests need
  `ffmpeg` and `ffprobe` installed; without them they are skipped locally and fail in CI.
- Outside services (YouTube, MusicBrainz) are faked. CI never calls them.
- Every private resource has a test that another user gets 404.
- Every endpoint has a test that a signed-out request gets 401.

## Where tests go
Auth, Postgres and Redis tests are in a `tests/` folder inside the package and use only its public
functions. The others keep `_test.go` files beside the code, which is the Go default.

## One command
```bash
bash scripts/check.sh
```
Integration tests need a database. Without Docker:
```bash
eval "$(bash scripts/testdb.sh start)"
bash scripts/check.sh
bash scripts/testdb.sh stop
```

It runs the docs checks, the secret scan, and lint, tests and build for each part that exists.
CI runs the same script, so local and CI results agree. Locally a missing scanner is a warning;
in CI it is a failure.

## Keeping it free
- Run `check.sh` locally first; the pre-push hook does this (`git config core.hooksPath .githooks`).
- CI uses GitHub's standard runners, which are free for public repositories. Private repositories
  get a monthly allowance, so there the workflow's path filters and cancelling of old runs matter.
- Load tests at large tiers are the only planned cost; run them briefly and delete the servers.
