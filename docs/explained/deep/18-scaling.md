# 18 · Scaling, in depth

[Overview](../18-scaling.md)

## Estimating, tier 4
```
streams      2,500 x 16 KB/s = 40 MB/s
plays        2,500 listeners / ~200 s a song = about 13 events a second
api requests say 5 per listener per minute = about 200 a second
storage      100,000 tracks x 4 MB = 400 GB
```
The request rate is small for Go and Postgres. Bandwidth and storage are the problem. Estimating
first stops you optimising the wrong thing.

## Little's law
`in flight = arrival rate x time each takes`. 200 requests a second at 50 ms is 10 at once: ten
connections suffice. If queries slow to 500 ms, you need 100, and the pool queues. Slowness, not
traffic, often exhausts systems.

## Why latency explodes near full
At 50% busy, little waiting. At 90%, queues grow sharply. Plan to run well under capacity.

## Amdahl, informally
If 80% of time is the database, a ten times faster Go program improves the whole by under 20%.

## Spinning disk
About 100 to 200 random reads a second. Many listeners each reading a different file cause seeking.
The operating system's file cache hides this for popular songs; the long tail hits the disk. Measure
with `iostat` during load.

## Read replicas and lag
```
you rename a playlist (primary) -> page reloads from a replica -> old name
```
Cure: read your own recent writes from the primary (**read-your-writes**).

## Failure spreads
A slow dependency holds requests, which hold connections, which blocks everything (**cascading
failure**). Defences: timeouts on every call, limits, **circuit breakers** (stop calling something
that is failing), and **load shedding** (refuse early with 503 rather than serve everyone badly).

Note **CAP**: when the network splits, a distributed system must choose between answering with
possibly old data and refusing. Likes can be old; an invite must not be used twice.

## In other systems
| System | Lesson |
|---|---|
| **Netflix** | Audio/video from a CDN; the API is a separate, much smaller load |
| **Instagram** | A small team scaled far on Postgres, caching and simple services |
| **Discord** | Moved a busy service from Go to Rust to remove latency spikes: measure before rewriting |
| **WhatsApp** | Very few engineers served hundreds of millions by keeping the system simple |
| **Amazon Prime Video, 2023** | One monitoring service cut costs sharply by moving from distributed steps to one process |

## Try it
Before the first load test, write down your guess of what breaks first. Comparing guess and result
is how intuition is built.

## Questions, with answers
1. *Which breaks first at tier 2 at home?* Probably upload bandwidth or disk seeks. Measure.
2. *Why are stateless copies easy and database copies hard?* Copies of state must be kept agreeing.
