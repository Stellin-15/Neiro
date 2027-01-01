# Neiro

Neiro (音色, "tone colour") is a self-hosted music player for its owner and invited users.
It is also a learning project: the owner wants to grow toward principal engineer, so
understanding matters as much as shipping.

## Where things are
- `docs/product.md`: who it is for, scope, screens, flows
- `docs/architecture.md`: services, layout, data model, pooling, caching, queues
- `docs/conventions.md`: API, code, logging, branches, commits
- `docs/security.md`: rules every change must keep
- `docs/testing.md`: what to test and how to run it
- `docs/scaling.md`: user tiers from 50 to 25,000
- `docs/specs/`: one file per flow. **Code is written from these.**
- `docs/explained/`: the whole system explained for the owner. Update the chapter with the code.
- `docs/adr/`: decisions already made. `docs/design/`: feature plans.

## Never commit secrets
- No passwords, tokens, keys, cookies or `.env` files. Use `.env.example` with fake values.
- No music, artwork, database dumps or personal network names (including the real `*.ts.net` name).
- This applies to code, tests, docs, logs and commit messages.
- If a secret is committed, say so at once: it must be rotated, not just deleted.

## How to work with the owner
- The owner is assumed new to Go. Explain why before writing code, including the main alternative.
- Work on one stage at a time, in small steps that each run. Do not start a stage until the
  previous "done when" is met.
- The owner asked Claude to write all the code, including the parts specs mark `[you]`. The owner
  learns by reviewing each pull request against `docs/explained/`, and merges every one.
- Keep going one pull request at a time; ask when a decision is theirs. Update docs with the code.

## The development cycle
1. New feature: use the `new-feature` skill (read specs, write plan, review, approve, build).
2. Bug: use the `fix-bug` skill (reproduce with a failing test first).
3. Before saying something works: use the `check` skill (`bash scripts/check.sh`).
4. Pull request: use the `open-pr` skill.

If code and a spec disagree, stop and ask. Change the spec in the same pull request as the code.

## Rules
- Every change in behaviour comes with tests. Run them before saying it works.
- Commit often: one logical change per commit, each leaving the project working.
- Never push to `main`. Branch, open a pull request, and merge only when checks pass.
- Check current documentation before using a library's API or pinning a version.
- Record significant decisions in `docs/adr/NNN-title.md` (context, options, decision, consequences).
- Keep "Current status" below up to date.

## Stack
Go (chi, pgx/pgxpool, sqlc, goose, asynq, slog) · PostgreSQL · Redis · React, Vite, TypeScript,
TanStack Query, Tailwind · React Native with Expo · OpenAPI · yt-dlp, ffmpeg ·
Docker Compose, later k3s · GitHub Actions.

One Go module, two programs (`api`, `worker`). No microservices.

## Server and clients
Dell Inspiron 5000, 16 GB RAM, 1 TB hard disk, reached over Tailscale.
Web first, then Android. iPhone app later (it cannot be tested yet); iPhone users use the web app.

## Current status
Stage 1: API skeleton built. Passwords and tokens (PR 3) written by Claude at the owner's request, for the owner to review.
Database, queries and connection pool built (PR 2). Login and sessions built (PR 4; written by Claude at the owner's request).
Login is rate limited. Invites and `owner create` built (PR 5).
Upload and track list built (PR 6).
Streaming built (PR 7).
Play history built (PR 8); resume position waits for stage 3.
Next: backup script and web pages.
When Caddy arrives (PR 10), set `NEIRO_TRUSTED_PROXIES`, or everyone shares one address limit.
Stage 0 (the server) runs in parallel, an agreed exception to the one-stage rule.
Plans are in `docs/design/`.
