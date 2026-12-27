# 9 · Library, search, playlists and likes, in depth

[Overview](../09-library-search-playlists.md) · SQL below is a sketch.

## Keyset pagination, worked through
Newest first, two per page. Rows: (10:03,d) (10:02,c) (10:02,b) (10:01,a).
```sql
-- page 1
SELECT ... ORDER BY created_at DESC, id DESC LIMIT 3;          -- d, c, b
-- show d, c; the third row says "there is more"; cursor = (10:02, c)
-- page 2
SELECT ... WHERE (created_at, id) < ('10:02', 'c')
ORDER BY created_at DESC, id DESC LIMIT 3;                     -- b, a
```
With the time alone, `< 10:02` would skip `b`. The pair comparison orders by time, then id, matching
the index `(created_at DESC, id DESC)`.

```
cursor = base64(json{"t": "...", "id": "..."})
```
Encoding hides the format so it can change. It is not secret, so validate it.

## Solving N+1
```go
tracks  := listTracks(ctx, cursor)                 // 1 query
artists := artistsFor(ctx, ids(tracks))            // 1 query: WHERE track_id = ANY($1)
likes   := likedAmong(ctx, userID, ids(tracks))    // 1 query
byTrack := group(artists)                          // map in memory
```
3 queries for any page size.

## How trigram search works
"moon" becomes pieces like `"  m"`, `" mo"`, `"moo"`, `"oon"`, `"on "`. The index lists which rows
contain each piece. A typo such as "mooon" still shares most pieces, so similarity stays high.
An **inverted index** (piece or word to rows) is the core of every search engine.

```sql
SELECT title FROM tracks
WHERE title ILIKE '%' || $1 || '%' OR title % $1       -- % here is "similar to"
ORDER BY (lower(title) = lower($1)) DESC,
         (title ILIKE $1 || '%') DESC,
         similarity(title, $1) DESC
LIMIT 10;
```

## Reorder under concurrency
```sql
BEGIN;
SELECT version FROM playlists WHERE id=$1 AND owner_id=$2 FOR UPDATE;  -- lock
-- version differs -> ROLLBACK, 409
UPDATE playlist_items SET position = ... ;
UPDATE playlists SET version = version + 1;
COMMIT;                                     -- unique positions checked here
```
`FOR UPDATE` makes a second editor wait; the version tells them their view was old.

## Ordering strategies
| Strategy | Move one item costs | Catch |
|---|---|---|
| 1,2,3 renumber (chosen) | many rows | fine at hundreds |
| 10,20,30 gaps | one row | gaps run out |
| fractional keys ("a", "am", "b") | one row | keys grow; needs care |
| linked list | two or three rows | reading in order is awkward |

## In other systems
- **GitHub, Slack and Twitter/X APIs** use cursors for exactly these reasons.
- **Trello** and **Figma** order items with fractional positions.
- **Google Docs** and **Figma** merge concurrent edits instead of refusing (operational
  transformation and CRDT-like designs). Far more work than a 409, and right for live editing.
- **Elasticsearch** adds language analysis and relevance scoring across machines.
- **Spotify "Liked Songs"** is a playlist in the UI and likely stored differently; Neiro keeps likes
  as their own table so "is this liked?" is one key lookup.
- **IDOR** (guessing another id) has caused many real leaks; `AND owner_id = $2` is the cure.

## Try it
Seed 100,000 tracks. Compare `OFFSET 90000` with a keyset query under `EXPLAIN ANALYZE`.

## Questions, with answers
1. *What can keyset not do?* Jump straight to page 37.
2. *Why is liking a `PUT` and not a toggle `POST`?* A retried toggle undoes itself.
