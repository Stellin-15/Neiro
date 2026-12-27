# 8 · Downloads and queues, in depth

[Overview](../08-downloads-and-queues.md) · Go below is a sketch.

## The states
```
queued -> running -> done
             |-----> failed (permanent)
             '-----> queued (retry)
running for 15 minutes with no update -> queued (reconcile)
```

## Parsing a link safely
```go
u, err := url.Parse(input)
switch u.Hostname() {                    // exact match, never "contains"
case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com":
    id = u.Query().Get("v")
case "youtu.be":
    id = strings.TrimPrefix(u.Path, "/")
}
if !videoID.MatchString(id) { refuse }   // ^[A-Za-z0-9_-]{11}$
```
`youtube.com.evil.test` contains "youtube.com". Exact comparison refuses it. When a server fetches
URLs chosen by users without such checks, they can point it at internal addresses: **SSRF**.

## Running a program
```go
ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
cmd := exec.CommandContext(ctx, "yt-dlp", "--no-playlist", "--max-filesize", "200M",
    "-f", "bestaudio[ext=m4a]/bestaudio", "-o", dir+"/audio.%(ext)s", "--", url)
```
Each argument is delivered separately. No shell reads them, so `;` or `$( )` are just characters.

## What a queue does underneath
```
pending list -> a worker moves a job to "active" (atomically) -> runs it
   success: delete      failure: put in "retry" with a time      too many: "archived"
worker dies: the job's lease runs out and it becomes pending again
```
The lease is why delivery is **at least once**. **Exactly once** is not available across a crash:
you get at least once plus idempotent work, which looks the same from outside.

## Backoff with jitter
```
wait = min(cap, base * 2^attempt) * random(0.5 .. 1.5)
```
Without randomness, a hundred jobs that failed together retry together (**thundering herd**).

## The dual write, and the outbox
```
reconcile (now):   sweep old 'queued' rows, add their jobs
outbox (textbook): insert the row and an 'outbox' row in ONE transaction;
                   a relay reads the outbox and publishes
```
Both accept duplicates and rely on idempotency.

## Saga thinking
Download, convert, tag, store: each step may fail, so each needs a way to redo or undo. Temporal
records the progress of such workflows so they resume at the failed step. With asynq, the job
starts over, which is fine while steps are cheap and idempotent.

## Back-pressure
Concurrency 1 means jobs wait in the queue instead of overloading the disk, network or YouTube.
Watch **queue depth** and **age of the oldest job**; a growing number means you produce faster than
you consume.

## In other systems
| System | The same idea |
|---|---|
| **AWS SQS** | "Visibility timeout" is the lease; dead-letter queues |
| **Kafka** | A log that consumers read at their own offset; replayable |
| **Sidekiq, Celery, BullMQ** | asynq's cousins in Ruby, Python and Node |
| **GitHub Actions** | Your CI run is a queued job with states and retries |
| **Video sites** | Upload, then "processing": queued transcoding |
| **Stripe webhooks** | Delivered at least once; receivers must ignore repeats |

## Try it
Make the fake downloader fail with a network error and watch the retry times. Then stop Redis, post
a link, start Redis, and watch reconcile.

## Questions, with answers
1. *Why mark private videos permanent?* Retrying cannot succeed and only annoys YouTube.
2. *Where is the source of truth, the queue or the table?* The table. The queue can be rebuilt.
