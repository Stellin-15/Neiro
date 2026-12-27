# 17 · Running it

Built: Dockerfile, Compose, health checks, JSON logs, CI. Planned: the rest.
Specs: [00](../specs/00-server-setup.md), [08](../specs/08-operations.md).

## Containers
An **image** is a packaged program with its files; a **container** is a running one. It shares the
host's kernel, so it is far lighter than a virtual machine.

The Dockerfile has two stages: build with the Go toolchain, then copy only the binary into a small
Alpine image. Smaller, with less to attack.

**Compose** describes the set of containers, their order and their **volumes** (data that outlives
a container). `migrate` runs and exits before `api` starts.

## The server
Ubuntu Server, lid switch ignored, automatic security updates, SSH keys only, firewall, Tailscale.

## Observability
| Signal | Question | Tool |
|---|---|---|
| Logs | What happened in this request? | Alloy, Loki |
| Metrics | How often, how slow, how full? | Prometheus |
| Traces | Where did the time go? | OpenTelemetry |

Grafana shows all three. Watch the **four golden signals**: latency, traffic, errors, saturation.
Use percentiles (p95), since averages hide the slow ones. Alert only on things you would act on.

## Backups
Database dump plus music folder, to another drive, nightly. **3-2-1:** three copies, two media, one
elsewhere. A backup you never restored is a hope. A mirror is not a backup: deleting copies too.

## Deploying
```
merge -> CI builds an image tagged with the commit -> pushes it to a registry
laptop pulls -> migrate -> start -> check /readyz -> roll back if unhealthy
```
The laptop **pulls**, so nothing needs to reach into it. Migrations must work with the previous
version too: add a column in one release, remove the old one later (**expand and contract**).

## Kubernetes (stage 8)
You declare the wanted state (three copies of `api`); it keeps making reality match. Gives
self-healing, rolling updates and rollback. **k3s** is a small version. **Argo CD** applies whatever
is in git (**GitOps**). For one laptop it is more than needed; it is here to learn.

## Runbooks
Short written steps for bad days: disk full, restore, failed deploy.

## Check yourself
1. The disk dies tonight. What do you lose, and how long to be back?

**Go deeper:** [operations, in depth](deep/17-operations.md)
