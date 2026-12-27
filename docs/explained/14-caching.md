# 14 · Caching (planned, stage 5)

A **cache** is a second copy kept close to speed things up. It costs you one question: when is it
wrong?

## Layers, nearest first
| Where | What | Kept fresh by |
|---|---|---|
| Phone | Downloaded audio | Sync checks checksum |
| Browser memory | API replies | Refetch and invalidation |
| Browser HTTP cache | Audio, artwork | ETag; hashed artwork URLs never change |
| redis-cache | Home, search | Expiry, and delete on change |
| Operating system | File contents | Automatic |
| Postgres memory | Table pages | Automatic |

## Cache-aside
```
value = redis.get(key)
if found: return it
value = query Postgres
redis.set(key, value, expiry)
return value
on a change: update Postgres, then delete the key
on any Redis error: just query Postgres
```
| Pattern | Note |
|---|---|
| Cache-aside (chosen) | Simple, survives cache loss |
| Write-through | Cache updated on every write; fresher, more coupling |
| Write-behind | Write cache first; fast and can lose data |

## Traps
- **Stale data:** deleting on change plus an expiry as a safety net.
- **Stampede:** a popular key expires and every request hits the database at once. Fix: let one
  rebuild while others wait (`singleflight`), and vary expiry times.
- **Leaks:** put the user id in the key for private data: `neiro:v1:home:{user_id}`.
- **Format change:** bump `v1`.
- **Eviction:** when full, `allkeys-lru` drops the least recently used. Sessions live in the other
  Redis so they are never evicted.

## Measure first
Record latency with k6, add one cache, measure again. A cache that does not move the numbers is
only a new source of bugs.

## Check yourself
1. Someone adds a track. Which cached things are now wrong?
2. Why not put audio files in Redis?

**Go deeper:** [caching, in depth](deep/14-caching.md)
