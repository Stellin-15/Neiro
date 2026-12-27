# 14 · Caching, in depth

[Overview](../14-caching.md) · Go below is a sketch.

## Is it worth it?
```
average time = hit_rate * cache_time + (1 - hit_rate) * database_time
90% hits, 1 ms and 50 ms:  0.9 + 5.0 = 5.9 ms
```
At 50% hits it is 25.5 ms. Hit rate decides everything, and data read once per change never hits.

## Cache-aside with stampede protection
```go
if v, err := cache.Get(ctx, key).Bytes(); err == nil { return decode(v) }
v, err, _ := group.Do(key, func() (any, error) {   // singleflight: one builds, others wait
    data := queryDatabase(ctx)
    cache.Set(ctx, key, encode(data), ttl+jitter())
    return data, nil
})
```
A cache error falls through to the database. Give cache calls a short timeout, or a slow cache is
worse than none. And ask: can the database survive if the cache vanishes? If not, it is no longer
just a cache.

## A race that survives "delete on change"
```
R: miss; reads OLD value from the database
W: writes NEW value; deletes the key
R: stores OLD value in the cache           -> stale until expiry
```
Rare, and bounded by the TTL. That is why every entry has one. Stronger fixes use versions in keys.

## Choosing a key
`neiro:v1:search:{hash of normalised query}` has many distinct keys and few repeats.
`neiro:v1:home:{user}` repeats well. Measure before caching search.

## HTTP caching
| Header | Meaning |
|---|---|
| `Cache-Control: max-age=N` | reuse for N seconds without asking |
| `no-cache` | may store, must revalidate |
| `no-store` | never store |
| `private` | only the user's own browser |
| `immutable` | will never change at this URL |
| `ETag` / `If-None-Match` | "changed?" answered by 304 with no body |

**Content-hashed URLs** dodge invalidation: new content, new address.

## In other systems
- **Facebook** published how it scales memcache, including "leases" against stampedes and stale sets.
- **CDNs** (Cloudflare, Akamai, Fastly) are HTTP caches near users.
- **Twitter** famously precomputed home timelines at write time (fan-out), another kind of cache,
  with special handling for accounts with huge followings.
- **DNS** is a worldwide TTL cache, which is why changes take time to "propagate".
- **CPU caches** follow the same rule: keep what was used recently close by.

The old joke is that the hard things in computing are cache invalidation and naming.

## Try it
k6 the home endpoint, add the cache, run again, and write both p95 numbers in `scaling.md`. Then
kill `redis-cache` mid-test.

## Questions, with answers
1. *Delete or update the key on change?* Delete: two concurrent updates can leave the older value.
2. *Why should sessions not share the cache instance?* Eviction would log people out at random.
