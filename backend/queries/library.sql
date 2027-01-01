-- Returns the existing artist when the key is already known.
-- name: UpsertArtist :one
INSERT INTO artists (name, name_key) VALUES ($1, $2)
ON CONFLICT (name_key) DO UPDATE SET name_key = excluded.name_key
RETURNING id;

-- name: UpsertAlbum :one
INSERT INTO albums (artist_id, title, year) VALUES ($1, $2, $3)
ON CONFLICT (artist_id, lower(title)) DO UPDATE SET title = albums.title
RETURNING id;

-- name: InsertTrack :exec
INSERT INTO tracks (id, title, album_id, duration_ms, file_key, mime_type, size_bytes, checksum, added_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: InsertTrackArtist :exec
INSERT INTO track_artists (track_id, artist_id, position, role) VALUES ($1, $2, $3, $4)
ON CONFLICT (track_id, artist_id) DO NOTHING;

-- name: GetTrackIDByChecksum :one
SELECT id FROM tracks WHERE checksum = $1;

-- name: GetTrack :one
SELECT sqlc.embed(tracks), albums.title AS album_title
FROM tracks LEFT JOIN albums ON albums.id = tracks.album_id
WHERE tracks.id = $1;

-- Newest first. The cursor is the last row already seen; comparing the pair
-- keeps rows added in the same instant from being skipped.
-- name: ListTracks :many
SELECT sqlc.embed(tracks), albums.title AS album_title
FROM tracks LEFT JOIN albums ON albums.id = tracks.album_id
WHERE sqlc.narg(before_time)::timestamptz IS NULL
   OR (tracks.created_at, tracks.id) < (sqlc.narg(before_time)::timestamptz, sqlc.narg(before_id)::uuid)
ORDER BY tracks.created_at DESC, tracks.id DESC
LIMIT sqlc.arg(page_size);

-- The artists for a whole page at once, instead of one query per track.
-- name: ArtistsForTracks :many
SELECT track_artists.track_id, artists.id, artists.name, track_artists.role
FROM track_artists JOIN artists ON artists.id = track_artists.artist_id
WHERE track_artists.track_id = ANY(sqlc.arg(track_ids)::uuid[])
ORDER BY track_artists.track_id, track_artists.position;

-- Only what streaming needs.
-- name: GetTrackFile :one
SELECT file_key, mime_type, checksum FROM tracks WHERE id = $1;
