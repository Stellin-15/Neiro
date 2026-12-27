# Database design

PostgreSQL. This is the detailed form of the data model in [architecture.md](architecture.md).
Migrations (goose) are the truth once written; change this file in the same pull request.

## Conventions
- Primary keys: `uuid` with `default gen_random_uuid()`, unless stated.
- Times: `timestamptz`. Every table has `created_at timestamptz not null default now()`.
- Every column is `not null` unless marked "null".
- Fixed sets of values use `text` with a `check`, which is easier to change than an enum type.
- Tokens are stored as `bytea` SHA-256 hashes, never in plain form.
- Sessions and rate limits are in Redis, not here.

## Diagram
```mermaid
erDiagram
    users ||--o{ invites : creates
    users ||--o{ password_resets : has
    users ||--o{ device_tokens : has
    users ||--o{ tracks : adds
    artists ||--o{ albums : has
    albums |o--o{ tracks : contains
    tracks ||--|{ track_artists : credits
    artists ||--o{ track_artists : credited
    tracks ||--o{ track_genres : tagged
    genres ||--o{ track_genres : tags
    users ||--o{ playlists : owns
    playlists ||--o{ playlist_items : holds
    tracks ||--o{ playlist_items : appears
    users ||--o{ likes : sets
    tracks ||--o{ likes : receives
    users ||--o{ play_events : records
    tracks ||--o{ play_events : of
    users ||--o| playback_state : resumes
    users ||--o{ downloads : requests
    tracks |o--o{ downloads : produces
    users ||--o{ recommendations : receives
    tracks ||--o{ recommendations : suggested
```

## Migrations
| File | Stage | Tables |
|---|---|---|
| 00001_accounts | 1 | users, invites, password_resets, device_tokens |
| 00002_library | 1 | artists, albums, tracks, track_artists |
| 00003_play_events | 1 | play_events |
| 00004_downloads | 2 | downloads |
| 00005_organise | 3 | genres, track_genres, playlists, playlist_items, likes, playback_state, search indexes |
| 00006_recommendations | 6 | recommendations |

## Accounts

### users
| Column | Type | Rules |
|---|---|---|
| id | uuid | primary key |
| email | text | unique on `lower(email)` |
| display_name | text | 1 to 80 characters |
| password_hash | text | argon2id encoded string, which carries its parameters |
| role | text | `owner` or `member` |
| disabled_at | timestamptz | null |

Users are disabled, never deleted, so their uploads keep an owner.

### invites
| Column | Type | Rules |
|---|---|---|
| id | uuid | primary key |
| token_hash | bytea | unique |
| email | text | |
| created_by | uuid | users, on delete restrict |
| expires_at | timestamptz | |
| used_at, revoked_at | timestamptz | null |

### password_resets
| Column | Type | Rules |
|---|---|---|
| id | uuid | primary key |
| user_id | uuid | users, on delete cascade |
| token_hash | bytea | unique |
| expires_at | timestamptz | |
| used_at | timestamptz | null |

### device_tokens
| Column | Type | Rules |
|---|---|---|
| id | uuid | primary key |
| user_id | uuid | users, on delete cascade |
| token_hash | bytea | unique |
| device_name | text | 1 to 80 characters |
| platform | text | `android` or `ios` |
| last_used_at, revoked_at | timestamptz | null |

## Library

### artists
| Column | Type | Rules |
|---|---|---|
| id | uuid | primary key |
| name | text | not empty |
| name_key | text | unique; lower case, accents removed, spaces collapsed (made in Go) |
| musicbrainz_id | uuid | null |

### albums
| Column | Type | Rules |
|---|---|---|
| id | uuid | primary key |
| artist_id | uuid | artists, on delete restrict |
| title | text | not empty; unique on `(artist_id, lower(title))` |
| year | smallint | null |
| artwork_hash | text | null |

### tracks
| Column | Type | Rules |
|---|---|---|
| id | uuid | primary key |
| title | text | not empty |
| album_id | uuid | null; albums, on delete set null |
| duration_ms | integer | greater than 0 |
| file_key | text | unique; storage key, never an absolute path |
| mime_type | text | |
| size_bytes | bigint | greater than 0 |
| checksum | bytea | unique SHA-256 of the file; blocks duplicates |
| source_url | text | null |
| source_key | text | null; YouTube video id; unique when present |
| artwork_hash | text | null |
| added_by | uuid | users, on delete restrict |
| edited_fields | text[] | default empty; jobs never overwrite these |
| updated_at | timestamptz | default now(); used to detect stale edits |

### track_artists
| Column | Type | Rules |
|---|---|---|
| track_id | uuid | tracks, on delete cascade |
| artist_id | uuid | artists, on delete restrict |
| position | smallint | 0 is the main credit |
| role | text | `main` or `featured` |

Primary key `(track_id, artist_id)`; unique `(track_id, position)`.

### genres and track_genres
`genres(id, name)` with unique `lower(name)`. `track_genres(track_id, genre_id)` is the primary key;
both cascade.

## Listening and organising

### play_events
| Column | Type | Rules |
|---|---|---|
| id | uuid | primary key, **made by the client**, so resending is safe |
| user_id | uuid | users, on delete cascade |
| track_id | uuid | tracks, on delete cascade |
| started_at | timestamptz | |
| ms_played | integer | 0 or more |
| skipped | boolean | |
| source | text | `library`, `search`, `playlist`, `album`, `recommendation` |
| context_id | uuid | null; the playlist or album |

### playback_state
| Column | Type | Rules |
|---|---|---|
| user_id | uuid | primary key; users, cascade |
| queue | jsonb | array of track ids, at most 500 |
| current_index | integer | 0 or more |
| position_ms | integer | 0 or more |
| updated_at | timestamptz | last write wins |

The queue is one value read and written whole, so it is not a separate table.

### playlists and playlist_items
`playlists(id, owner_id users cascade, name 1 to 100, version integer default 1, updated_at)`.

`playlist_items(id, playlist_id cascade, track_id cascade, position integer)`. Unique
`(playlist_id, position)`, **deferrable initially deferred**, so a reorder can swap positions inside
one transaction. The same track may appear twice.

### likes
`likes(user_id cascade, track_id cascade, liked boolean, changed_at)`. Primary key
`(user_id, track_id)`. An unlike keeps the row with `liked = false`, so an older offline "like"
cannot undo it.

## Jobs and results

### downloads
| Column | Type | Rules |
|---|---|---|
| id | uuid | primary key; also the job's task id |
| user_id | uuid | users, cascade |
| url | text | rebuilt canonical URL |
| video_id | text | unique while status is `queued` or `running` (partial index) |
| status | text | `queued`, `running`, `done`, `failed` |
| error_code | text | null; see spec 02 |
| attempts | integer | default 0 |
| track_id | uuid | null; tracks, on delete set null |
| updated_at | timestamptz | default now() |

### recommendations
`recommendations(user_id cascade, track_id cascade, score double precision, reason_code text,
reason_track_id null on delete set null, computed_at)`. Primary key `(user_id, track_id)`.

## Indexes
Primary keys and unique rules above already create indexes. These are extra:

| Index | Serves |
|---|---|
| device_tokens (user_id) | list a user's devices |
| password_resets (user_id) | revoke a user's resets |
| tracks (created_at desc, id desc) | recently added, keyset paging |
| tracks (lower(title), id) | sort by title |
| tracks (album_id) | album page |
| track_artists (artist_id) | artist page |
| play_events (user_id, started_at desc) | recent history |
| play_events (track_id) | cascade on track delete |
| playlists (owner_id) | a user's playlists |
| playlist_items (track_id) | cascade |
| likes (user_id, changed_at desc) where liked | liked songs |
| likes (track_id) | cascade |
| downloads (user_id, created_at desc) | download list |
| downloads (status, updated_at) | reconcile job |
| recommendations (user_id, score desc) | home page |

Search (stage 3) adds `pg_trgm` GIN indexes on track titles, artist name keys and album titles.
Indexing an unaccented value needs an immutable wrapper around `unaccent`.

## Checking
- Migration test: up, down, up on an empty database.
- Constraint tests: duplicate email in another case, duplicate checksum, bad role are refused.
- From stage 3, seed 10,000 tracks and read `EXPLAIN ANALYZE` for each listed query. Remove indexes
  nothing uses.

## Open for later
- Sorting by artist joins `track_artists`; measure it in stage 3 before adding a copied column.
- `play_events` grows fastest. At higher tiers, consider partitioning by month.
