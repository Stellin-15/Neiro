# Architecture

## Services
```
Phone app / Web app
        |  Tailscale
Laptop (Ubuntu Server LTS)
  tailscale serve (HTTPS)
    Caddy (published on 127.0.0.1 only; serves web app, proxies /api)
      api (Go) ----> PostgreSQL        source of truth
        |  |-------> redis-cache       disposable
        |  |-------> redis-durable     jobs, sessions, rate limits
        |  '-------> storage           audio and artwork (/data/music)
      worker (Go, yt-dlp, ffmpeg) <--- jobs from redis-durable
  Alloy -> Loki (logs)   Prometheus (metrics)   Grafana (view)
```

## Repository layout
```
api/openapi.yaml          contract; client types are generated from it
backend/
  cmd/api  cmd/worker     startup and wiring only
  internal/
    auth library stream download playlist recommend   business rules
    cache storage platform                            shared plumbing
  migrations/  queries/   goose migrations, sqlc SQL
web/  mobile/  deploy/{compose,k8s}  docs/  scripts/  .github/
```
Handlers parse and respond. Rules live in the feature package. SQL lives in `queries/`.
A feature package does not import another feature's internals; it uses a small interface.

## Two rules that make scaling possible
1. **`api` keeps no state of its own.** Sessions, rate limits and jobs live in Redis, data in
   Postgres. Any copy of `api` can answer any request.
2. **Files go through a storage interface** (`Put`, `Open` returning a seekable reader, `Delete`).
   Local disk first; object storage later. The database stores keys, never absolute paths.

## Data model
Column types, indexes and migrations are in [database.md](database.md).

All ids are UUIDs. All tables have `created_at`. Times are `timestamptz` in UTC.

| Table | Main columns and constraints |
|---|---|
| users | email (unique, case-insensitive), display_name, password_hash, role (owner, member), disabled_at |
| invites | token_hash (unique), email, created_by, expires_at, used_at, revoked_at |
| password_resets | user_id, token_hash (unique), expires_at, used_at |
| device_tokens | user_id, token_hash (unique), device_name, platform, last_used_at, revoked_at |
| artists | name, name_key (unique, normalised), musicbrainz_id |
| albums | artist_id, title, year, artwork_hash; unique (artist_id, lower(title)) |
| tracks | title, album_id, duration_ms, file_key, mime_type, size_bytes, checksum (unique), source_url, source_key, artwork_hash, added_by, updated_at, edited_fields (never overwritten by jobs) |
| track_artists | track_id, artist_id, position, role (main, featured) |
| genres, track_genres | name (unique); track_id, genre_id |
| playlists | owner_id, name, version, updated_at |
| playlist_items | id, playlist_id, track_id, position |
| likes | user_id, track_id, liked, changed_at; primary key (user_id, track_id) |
| play_events | id (made by the client), user_id, track_id, started_at, ms_played, skipped, source, context_id |
| playback_state | user_id (primary key), queue (jsonb), current_index, position_ms, updated_at |
| downloads | user_id, url, video_id, status, error_code, attempts, track_id, updated_at |
| recommendations | user_id, track_id, score, reason_code, reason_track_id, computed_at |

Deleting a track removes its likes, playlist items, play events and recommendations (cascade).
Deleting a user is a soft disable; their tracks stay in the library.

Add indexes for real queries and check them with `EXPLAIN ANALYZE`.

## Connection pooling
- `api` and `worker` each create one `pgxpool.Pool` at startup and share it.
- Sizes come from configuration (start: api 10, worker 4). The sum across all copies must stay
  below Postgres `max_connections`. At tier 3 and above, consider PgBouncer.
- Every query takes a request context with a timeout.
- **Never hold a connection or transaction while sending a file or calling an outside service.**
- `go-redis` pools by default; asynq manages its own connections.
- Export pool statistics as metrics.

## Caching
| Layer | What | Rule |
|---|---|---|
| Phone | Downloaded tracks | User chooses; size limit |
| Web and phone | API responses | TanStack Query |
| HTTP | Audio, artwork | `Cache-Control: private`, ETag; artwork URLs hold a hash and are immutable |
| Redis | Home, recommendations, search | Cache-aside with expiry; delete on change |
| Operating system | Audio files | Automatic; never put audio in Redis |

- Keys look like `neiro:v1:home:{user_id}`.
- `redis-cache` uses `allkeys-lru`. `redis-durable` uses `noeviction` with AOF.
- If `redis-cache` is down, read from Postgres and carry on.
- Measure latency and hit rate before and after each cache (stage 5).

## Queues
| Job | Started by | Safe to repeat because |
|---|---|---|
| download | POST /downloads | unique video id and file checksum |
| fetch_metadata | new track | overwrites only fields the user has not edited |
| delete_files | track deletion | deleting a missing file succeeds |
| build_recommendations | nightly | replaces one user's rows in a transaction |
| reconcile | every minute | re-adds lost jobs under the same task id |
| backup | nightly (stage 7) | writes a new dated file |

A database row is written before its job is added. If adding fails or Redis loses it,
`reconcile` adds it again. Failed jobs stay visible in asynqmon.
