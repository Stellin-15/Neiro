# 9 · Library, search, playlists and likes (planned)

Specs: [03](../specs/03-library-search.md), [05](../specs/05-playlists-likes.md).

## Pagination
Never send 10,000 tracks at once.
```
offset:  ... ORDER BY created_at DESC LIMIT 50 OFFSET 5000
keyset:  ... WHERE (created_at, id) < ($last_time, $last_id)
             ORDER BY created_at DESC, id DESC LIMIT 51
```
**Offset** reads and throws away 5,000 rows, and items shift when new ones arrive. **Keyset** jumps
through an index; it cannot jump to "page 37", which infinite scroll does not need. `id` breaks
ties. Asking for 51 tells you whether there is a next page. The cursor is the last item's values,
encoded so clients do not depend on its contents.

## The N+1 problem
Listing 50 tracks then querying artists for each is 51 queries. Fetch all their artists in one
query (`WHERE track_id = ANY($1)`) and join in Go.

## Search
`LIKE '%abc%'` cannot use a normal index. **pg_trgm** splits text into three-letter pieces and
indexes them, so partial words and small typos match. **unaccent** makes "beyonce" find "Beyoncé".
Rank: exact, then starts-with, then similar. Escape `%` and `_` typed by users.

Alternatives: Postgres **full-text search** (words and stemming, better for prose), or
**Meilisearch** / **Elasticsearch** (excellent, and another copy of data to keep in step).

In the browser: wait 250 ms after typing (**debounce**) and cancel the older request, or a slow old
answer can replace a new one.

## Playlists
Items have their own id (a song may appear twice) and a position.
```
change: begin; lock the playlist row; apply; renumber; version = version + 1; commit
reorder: client sends all item ids and the version it saw; mismatch -> 409
```
The unique position rule is checked at commit (**deferrable**), so swaps work. Alternatives for
order: gaps (10, 20, 30) or fractional keys, which move one row but are subtler. With hundreds of
items, renumbering is fine.

Every query filters by owner. Forgetting this is **broken object level authorisation**, among the
most common real API holes: guessing an id shows someone else's data.

## Likes
`PUT` and `DELETE` are **idempotent**: repeating changes nothing, so retries are safe.
An unlike keeps a row with `liked = false` and a time. A change applies only if newer
(**last write wins**), so an old offline action cannot undo a newer choice. Such a kept "deleted"
row is a **tombstone**.

## Check yourself
1. Why must the cursor include `id` as well as the time?
2. What would the app show if optimistic likes failed and you never rolled back?

**Go deeper:** [library search playlists, in depth](deep/09-library-search-playlists.md)
