# 8 · YouTube downloads and job queues (planned)

Spec: [02](../specs/02-adding-music.md). Downloading breaks YouTube's terms and can infringe
copyright; keep the library private.

## Why a queue
A download takes minutes and often fails. A web request should answer in under a second.
```
api:    save a row "queued" -> add a job -> reply 202 Accepted with the id
worker: take the job -> "running" -> work -> "done" or "failed"
client: poll the list every 3 seconds while anything is unfinished
```
The row is what users see; the job is only the instruction to work.

| Queue option | Trade-off |
|---|---|
| asynq on Redis (chosen) | Retries, scheduling and a dashboard; small |
| Table in Postgres (`SKIP LOCKED`) | One system, no lost-job gap; you write retries yourself |
| Temporal | Durable multi-step workflows; heavy to run |
| RabbitMQ, NATS, Kafka | For many services or huge event streams |

Polling alternative: **server-sent events** or **WebSockets** push updates; more moving parts.

## Accepting a link
```
allow only YouTube hosts; reject playlists and channels
take out the video id; rebuild https://www.youtube.com/watch?v=ID
already a track? reply 200 with it
already queued or running? return that one
insert; add job with task id = download id
```
Rebuilding the URL means nothing odd the user typed reaches the program.

## The worker
```
if the row is done: stop                       (safe to repeat)
read video info; refuse live or over 20 minutes
run yt-dlp as a program with a list of arguments, URL after "--"
verify, checksum, store (same code as upload)
mark done; always remove the temporary folder
```
**Never build a shell command string** from input: `; rm -rf` would run. Passing arguments as a
list prevents **command injection**, and `--` stops a value being read as an option. A timeout
through `context` kills a stuck process.

## Delivery guarantees
Queues give **at least once** delivery: a crash after finishing but before acknowledging runs the
job again. So every job must be **idempotent**: running twice has the same effect as once. Here,
unique video id and checksum do it.

## Retries
Retry what may pass (network, blocked), not what will not (private video). Wait longer each time
(**exponential backoff**), with some randomness so retries do not arrive together. After the limit,
keep the job visible (a **dead letter** list).

## The dual-write gap
The row is saved, then Redis is down and the job never added. Fix: a **reconcile** job each minute
re-adds old `queued` rows. The textbook form is the **transactional outbox**.

To verify when building: asynq may refuse a reused task id while an old failed task is kept, which
affects manual retry.

## Check yourself
1. Why is concurrency 1 or 2, not 20?
2. The worker is killed at 90% of a download. What happens next?

**Go deeper:** [downloads and queues, in depth](deep/08-downloads-and-queues.md)
