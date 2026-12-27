-- +goose Up
CREATE TABLE artists (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name           text NOT NULL CHECK (name <> ''),
    name_key       text NOT NULL UNIQUE,
    musicbrainz_id uuid,
    created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE albums (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    artist_id    uuid NOT NULL REFERENCES artists (id) ON DELETE RESTRICT,
    title        text NOT NULL CHECK (title <> ''),
    year         smallint,
    artwork_hash text,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX albums_artist_title_key ON albums (artist_id, lower(title));

CREATE TABLE tracks (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title         text NOT NULL CHECK (title <> ''),
    album_id      uuid REFERENCES albums (id) ON DELETE SET NULL,
    duration_ms   integer NOT NULL CHECK (duration_ms > 0),
    file_key      text NOT NULL UNIQUE,
    mime_type     text NOT NULL,
    size_bytes    bigint NOT NULL CHECK (size_bytes > 0),
    checksum      bytea NOT NULL UNIQUE,
    source_url    text,
    source_key    text UNIQUE, -- NULLs do not collide
    artwork_hash  text,
    added_by      uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    edited_fields text[] NOT NULL DEFAULT '{}',
    updated_at    timestamptz NOT NULL DEFAULT now(),
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX tracks_recent_idx ON tracks (created_at DESC, id DESC);
CREATE INDEX tracks_title_idx ON tracks (lower(title), id);
CREATE INDEX tracks_album_id_idx ON tracks (album_id);

CREATE TABLE track_artists (
    track_id   uuid NOT NULL REFERENCES tracks (id) ON DELETE CASCADE,
    artist_id  uuid NOT NULL REFERENCES artists (id) ON DELETE RESTRICT,
    position   smallint NOT NULL CHECK (position >= 0),
    role       text NOT NULL CHECK (role IN ('main', 'featured')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (track_id, artist_id),
    UNIQUE (track_id, position)
);
CREATE INDEX track_artists_artist_id_idx ON track_artists (artist_id);

-- +goose Down
DROP TABLE track_artists, tracks, albums, artists;
