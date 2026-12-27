# 08 · Operations

## Health
- `GET /healthz`: the process is alive. No dependencies.
- `GET /readyz`: Postgres and `redis-durable` answer. `redis-cache` down is reported, not fatal.
- On shutdown, stop taking requests, give streams and jobs time to finish, then close pools.

## Logs and metrics
- JSON logs from stage 1 ([conventions](../conventions.md#logging)). Keep 14 days; rotate Docker logs.
- Stage 3: Alloy → Loki, Prometheus, Grafana, OpenTelemetry tracing. `/metrics` on an internal port.
- Metrics: requests, errors and latency by route; queue depth; failed downloads by reason; pool
  use; cache hit rate; disk, memory, temperature; last successful backup.

| Alert | When |
|---|---|
| Disk | over 85% |
| Backup | no success in 26 hours |
| API | down for 5 minutes |

## Backups
- **Stage 1:** `scripts/backup.sh` (written then, run by cron): `pg_dump` plus `rsync` of the music
  folder to the second drive. Keep 7 daily and 4 weekly dumps. Fail loudly if the drive is missing.
- Keep a copy of `.env` somewhere safe and offline.
- **Stage 7:** run as a job with an alert, and consider an off-site copy.
- A backup counts only after a restore test. Record it in `docs/runbooks/restore.md`.

## CI and delivery
- From stage 1, every pull request runs `scripts/check.sh`, then, once Dockerfiles exist, builds and scans images.
- Stage 7: a merge to `main` builds images tagged with the commit and pushes them to the registry.
  The laptop **pulls** (no inbound access). Run migrations, start, check `/readyz`, roll back to the
  previous tag on failure.
- Do not give a public repository a self-hosted runner: a stranger's pull request could run code
  on the laptop.
- Migrations must work with the previous version running: add first, remove in a later release.

## Kubernetes (stage 8)
k3s, manifests in `deploy/k8s`, Argo CD replacing the stage 7 deploy, resource limits,
readiness probes, a tested rollback.

## Runbooks to write as you go
Server setup · restore · update yt-dlp · disk full · a failed deploy · remove a user's access.

## Tasks
1. `[agent]` Backup script with tests, and restore runbook (stage 1)
2. `[agent]` Metrics and dashboards (stage 3)
3. `[you]` Cache and k6 baseline (stage 5)
4. `[agent]` Deploy (stage 7), k3s (stage 8)
