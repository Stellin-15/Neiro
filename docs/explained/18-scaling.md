# 18 · Scaling to 25,000 (planned)

Plan and results: [scaling.md](../scaling.md). Larger tiers are simulated with k6.

## The arithmetic
```
25,000 users x 10% at once = 2,500 streams
2,500 x 128 kbps           = 320 Mbps
```
Do this **back-of-envelope** sum before choosing technology. It shows bandwidth is the first wall
for a home connection, not the Go code.

## Up and out
**Vertical:** a bigger machine; simple, with a ceiling. **Horizontal:** more machines; needs
stateless programs and shared storage.

## What changes, and why
| Step | Solves | New problem |
|---|---|---|
| Cache | Repeated queries | Staleness |
| Several `api` copies and a load balancer | CPU, and one copy failing | Shared state (already in Redis) |
| Object storage | Copies need the same files | Another service |
| CDN | Bandwidth and distance | Protecting private audio (signed, expiring links) |
| PgBouncer | Too many connections | Some session features stop working |
| Read replicas | Read load | **Replication lag**: you may not see your own write |
| More workers | Job backlog | Jobs must be idempotent |
| Partitioning `play_events` | A huge table | Queries must use the partition key |

## Method
Load test, find the **bottleneck**, fix that one thing, test again. Improving anything else changes
nothing.

## What never scales by itself
Anything with one writer: the primary database. Delay splitting it (**sharding**) as long as you
can; it makes joins and transactions hard.

## Targets
p95 API under 300 ms, first audio byte under 500 ms, errors under 0.5%. A target turns "fast" into
something you can check (a **service level objective**).

## Check yourself
1. At tier 3, which part from chapter 2 lets you add copies without code changes?

**Go deeper:** [scaling, in depth](deep/18-scaling.md)
