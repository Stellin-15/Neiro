# 03 · Library and search (stage 3)

**Goal:** find any track quickly. The library is shared and read-only here.

## User flows
1. Browse Tracks, Artists or Albums; sort by recently added, title or artist.
2. Open an artist or album and play it, or add tracks to the queue or a playlist.
3. Type in search and see results as you type, grouped by tracks, artists and albums.

## Endpoints
| Method and path | Query | Reply |
|---|---|---|
| GET /tracks | sort=added\|title\|artist, artist_id, album_id, genre, cursor, limit | page of tracks |
| GET /tracks/{id} | | track |
| GET /artists, GET /artists/{id} | cursor | artists with track counts; one with albums |
| GET /albums, GET /albums/{id} | cursor | albums; one with ordered tracks |
| GET /search | q, limit (10 per group) | {tracks, artists, albums} |
| GET /artwork/{hash} | | image, immutable |

A track includes id, title, artists, album, duration_ms, artwork_url, liked, added_by, updated_at.

## Backend logic
- Keyset pagination on (sort value, id); never OFFSET. A bad cursor is 400.
- Load artists and likes for a page in one query each, not one per track.
- Search: trim; 1 to 100 characters; `unaccent` and `pg_trgm` with GIN indexes. Rank exact,
  then prefix, then similarity. Escape `%` and `_`. Parameters only.
- Check plans with `EXPLAIN ANALYZE` on at least 10,000 seeded tracks.
- Caching of search comes in stage 5.

## Frontend
- Infinite scroll with a virtual list so large libraries stay smooth.
- Search waits 250 ms after typing, cancels the older request, keeps previous results meanwhile.
- The query and sort live in the URL.
- Keyboard: `/` focuses search; arrows and Enter pick a result.

| State | Shown |
|---|---|
| Loading | skeleton rows |
| Empty library | "No music yet" with Add music button |
| No results | "Nothing matches '...'" |
| Error | message and retry |
| Offline (phone) | search and browse downloaded tracks only |

## Failure cases
| Case | Behaviour |
|---|---|
| Track deleted while listed | 404 on action; show a notice and refresh |
| Artwork missing | Placeholder |
| Items added while scrolling | Keyset pages give no duplicates |

## Tasks
1. `[agent]` List endpoints and pagination
2. `[agent]` Search with indexes and seed command
3. `[agent]` Artwork endpoint with cache headers
4. `[agent]` Design the screens, then library and search pages

## Tests
- [ ] Paging through everything gives each track once, including equal sort values
- [ ] Search handles accents, small typos, `%`, quotes and empty input
- [ ] Artwork needs a user
- [ ] Query count per list request does not grow with page size
