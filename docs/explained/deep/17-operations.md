# 17 · Running it, in depth

[Overview](../17-operations.md)

## What a container really is
An ordinary Linux process with **namespaces** (its own view of processes, network, files),
**cgroups** (limits on CPU and memory) and a layered filesystem. No second operating system.

Image **layers** are cached: the Dockerfile copies `go.mod` and downloads modules *before* copying
the code, so a code change does not download everything again.

## Compose startup order
```
postgres healthy -> migrate runs, exits 0 -> api starts
redis-durable healthy ------------------->'
```
"Started" is not "ready", hence health checks.

## Logs, metrics, traces on one failure
```
alert:   error rate over 2%                  (metric: something is wrong)
panel:   only /uploads, since 14:00          (metric: where)
log:     request_id=abc "disk full"          (log: what)
trace:   8 s in storage.Put                  (trace: where the time went)
```

## Metric types
**Counter** only rises (requests). **Gauge** goes up and down (disk used). **Histogram** counts into
buckets, giving percentiles. Keep labels to few values: a label per user id creates millions of
series (**cardinality**).

## Why percentiles
99 requests at 10 ms and 1 at 5 s: average 60 ms, which describes nobody.

## Recovery numbers
**RPO**: how much data you may lose (nightly backup: up to 24 hours). **RTO**: how long to be back
(reinstall and restore: hours). Choose them, then design. Point-in-time recovery with Postgres WAL
archiving shrinks RPO to minutes.

## Deploy strategies
| Strategy | How | Cost |
|---|---|---|
| Recreate (Neiro's first) | stop old, start new | brief outage |
| Rolling | replace copies one at a time | versions coexist |
| Blue-green | run both, switch | double resources |
| Canary | a small share first | needs good metrics |

## Kubernetes in one loop
```
forever:
    desired = what the manifests say
    actual  = what is running
    act to reduce the difference
```
A **Deployment** manages copies (**Pods**); a **Service** gives them one address; an **Ingress**
lets traffic in; **Secrets** and **ConfigMaps** hold settings. This **reconcile loop** is the same
idea as your download reconcile job. k3s runs containers with containerd, not Docker.

## In other systems
- **GitLab, 2017:** data was deleted and several backup methods turned out not to work. They
  published the whole account. Read it, then test your restore.
- **AWS S3, 2017:** a mistyped maintenance command removed far more servers than intended. Make
  dangerous commands hard to get wrong.
- **Google SRE** defines **error budgets**: if you promised 99.9%, you may spend 0.1% on risk.
- **Blameless postmortems:** ask how the system allowed it, not who did it.

## Try it
Once running: `docker compose stop redis-cache` and see the app stay ready. Then stop Postgres and
watch `/readyz`.

## Questions, with answers
1. *Is a second copy on the same disk a backup?* No.
2. *Why tag images with the commit, not `latest`?* You know what runs and can go back exactly.
