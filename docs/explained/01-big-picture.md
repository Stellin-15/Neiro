# 1 · The big picture

## What Neiro is
A music server you own, with a web app and a phone app as **clients**. Clients show things and
ask; the **server** decides and remembers. Never trust a client to enforce a rule: anyone can send
the server any request they like.

## The pieces
```
Browser / phone
   |  HTTPS over Tailscale
tailscale serve   ends TLS
   |
Caddy             gives out the web app; passes /api to the Go program
   |
api  (Go) ---> PostgreSQL      facts that must never be lost
   |     ----> redis-durable   sessions, job queue, rate limits
   |     ----> redis-cache     copies that may be thrown away
   |     ----> disk            audio and artwork
worker (Go) <--- jobs          slow work: downloads, metadata, recommendations
```

## Life of one action: pressing play
1. The browser asks `GET /api/v1/tracks/{id}/stream` and sends its cookie.
2. Tailscale carries it, encrypted, to the laptop.
3. Caddy forwards it to `api`.
4. `api` checks the cookie in Redis: who is this?
5. It looks up the track in Postgres: which file?
6. It opens the file and sends the bytes the browser asked for.
7. When the song ends, the browser reports a **play event**, which later feeds recommendations.

## Why it is shaped like this
| Choice | Why | Alternative, and when it would win |
|---|---|---|
| One Go codebase, two programs | One person, one machine. A function call is simpler than a network call | **Microservices**: many teams needing to deploy separately |
| A separate worker | A 2 minute download must not slow or crash the API | Run jobs inside the API: fine for a toy, lost on restart |
| Go | Small memory use, easy concurrency, one binary to ship | **Node** or **Python**: quicker to start if you already know them |
| PostgreSQL | Data is related (users, tracks, playlists) and must stay correct | **SQLite**: excellent for one program; awkward with two writing. **MongoDB**: when records have no fixed shape |
| Redis | Fast, expiring keys for sessions, queue and cache | Keep all in Postgres: fewer parts, and a fair choice at this size |
| Tailscale | No port open to the internet, so strangers cannot even knock | **Port forwarding** with your own domain: needed for public users, and much more to secure |
| Caddy | Short config for serving files and proxying | **nginx**: more common, more verbose. **Traefik**: nice with Kubernetes |

## Concepts to hold on to
- **Source of truth:** for each fact, exactly one place is authoritative (Postgres). Every other
  copy, such as a cache or a phone's download list, must cope with being out of date.
- **Stateless service:** `api` remembers nothing between requests. That is why you can later run
  five copies.
- **Separate fast from slow:** answer quickly, and hand slow work to a queue.
- **Fail partially:** losing the cache should make Neiro slower, not broken.

## Check yourself
1. Which data could you delete with no harm? Which could you never get back?
2. If `worker` stops for an hour, what still works?

**Go deeper:** [big picture, in depth](deep/01-big-picture.md)
