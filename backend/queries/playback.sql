-- One statement for a whole batch. The join drops tracks that do not exist, and
-- the clamps mean a wrong client clock or counter cannot store nonsense.
-- name: InsertPlayEvents :execrows
INSERT INTO play_events (id, user_id, track_id, started_at, ms_played, skipped, source, context_id)
SELECT e.id, sqlc.arg(user_id)::uuid, t.id, LEAST(e.started_at, now()), LEAST(e.ms_played, t.duration_ms),
       e.skipped, e.source, e.context_id
FROM jsonb_to_recordset(sqlc.arg(events)::jsonb)
     AS e(id uuid, track_id uuid, started_at timestamptz, ms_played integer, skipped boolean, source text, context_id uuid)
JOIN tracks t ON t.id = e.track_id
ON CONFLICT (id) DO NOTHING;
