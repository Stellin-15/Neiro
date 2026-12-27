-- +goose Up
CREATE TABLE play_events (
    id         uuid PRIMARY KEY, -- made by the client, so resending is safe
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    track_id   uuid NOT NULL REFERENCES tracks (id) ON DELETE CASCADE,
    started_at timestamptz NOT NULL,
    ms_played  integer NOT NULL CHECK (ms_played >= 0),
    skipped    boolean NOT NULL,
    source     text NOT NULL CHECK (source IN ('library', 'search', 'playlist', 'album', 'recommendation')),
    context_id uuid,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX play_events_user_started_idx ON play_events (user_id, started_at DESC);
CREATE INDEX play_events_track_id_idx ON play_events (track_id);

-- +goose Down
DROP TABLE play_events;
