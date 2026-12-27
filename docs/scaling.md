# Scaling

Users means registered users. Peak assumes 10% stream at once at 128 kbps.

| Tier | Users | Streams | Bandwidth | Main changes |
|---|---|---|---|---|
| 1 | 50 | 5 | 0.6 Mbps | The laptop as designed, real friends |
| 2 | 1,000 | 100 | 13 Mbps | Caching, tuned queries and pools |
| 3 | 5,000 | 500 | 64 Mbps | Several `api` copies, load balancer, object storage, CDN |
| 4 | 25,000 | 2,500 | 320 Mbps | Cloud, read replicas, autoscaling workers, Kubernetes |

Tiers above 50 are **simulated** with k6, generated users and generated audio.

## Targets (every tier)
- API reads: 95th percentile under 300 ms
- Stream first byte: 95th percentile under 500 ms
- Server errors: under 0.5%

## Method
1. Seed data for the tier (users, tracks, history) with a seed command.
2. Run the k6 scenario: browse, search, stream with range requests, record plays.
3. Find the first thing that breaks (CPU, disk, pool, bandwidth) from the dashboards.
4. Fix one thing, run again.
5. Write the result below.

Spinning-disk reads are likely to limit the laptop before the processor does. Measure it.

Cloud tests cost money: set a budget alert, run briefly, delete everything afterwards.

Real users at tiers 2 to 4 would need public access instead of Tailscale (a new security review),
and only music you are licensed to share.

## Results
| Date | Tier | Change | p95 API | p95 first byte | Errors | First bottleneck |
|---|---|---|---|---|---|---|
