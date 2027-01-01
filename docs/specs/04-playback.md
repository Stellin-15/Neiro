# 04 · Playback (stage 1 basic, stage 3 full)

**Goal:** music starts quickly, keeps going, resumes where it stopped, and listening is recorded.
Tables: play_events, playback_state.

## User flows
1. Tap a track: it plays, and the list it came from becomes the queue.
2. Play, pause, seek, next, previous, shuffle, repeat (off, all, one), volume (web).
3. Add to queue, play next, reorder, remove.
4. Close and reopen: same queue and position, paused.
5. Control from the lock screen and headphones.

## Endpoints
| Method and path | Request | Reply |
|---|---|---|
| GET /tracks/{id}/stream | `Range` | 200 or 206 audio; 401, 404, 416 |
| GET /me/playback | | state, or 204 |
| PUT /me/playback | queue (track ids, max 500), current_index, position_ms | 204 |
| POST /plays | events[] (max 100) | 200 accepted, ignored |

A play event: id (client UUID), track_id, started_at, ms_played, skipped, source
(library, search, playlist, album, recommendation), context_id.

## Streaming logic
- Authenticate, look up the track, **release the database connection**, open from storage, then
  `http.ServeContent` (handles ranges, `If-Range` and ETag).
- Headers: stored content type, `ETag` = checksum, `Cache-Control: private, max-age=86400`,
  `X-Content-Type-Options: nosniff`.
- No global server write timeout that would cut long songs; set a per-response deadline and
  extend it while data flows.
- Web `<audio>` sends the cookie; the phone player must send the bearer header.
- File missing on disk: 404 and log an error (count a metric once metrics exist).
- `HEAD` works too.

## Play events
- One event per listen, sent when the track ends, is skipped, or the player closes.
- `ms_played` counts time actually heard, not the seek position.
- `skipped` is true when the user moves on before 30 s or half the track, whichever is shorter.
- Insert with `ON CONFLICT (id) DO NOTHING`, so resending is safe. Ignore unknown tracks. Clamp
  ms_played to the duration and future times to now. The user comes from the session, never the body.
- A single bad event (unknown source, negative time, missing id or start) is ignored, not an error,
  so it cannot block the client's queue. More than 100 events is a 400.
- Stage 1 has `POST /plays` only. Playback state and resume arrive in stage 3.

## Frontend logic
- One player instance for the whole app, a state machine:
  `idle → loading → playing ⇄ paused → ended`, plus `error`.
- Preload the next track in the last 20 s.
- Previous restarts the track if past 3 s.
- Shuffle reorders the upcoming queue and can be undone.
- Save state on pause, track change and every 10 s while playing; last write wins.
- Media Session API for lock screen and headphones.
- Keep unsent events in local storage and retry with backoff.

## Failure cases
| Case | Behaviour |
|---|---|
| Network drops | Show buffering; retry from the same position 3 times, then pause with a message |
| Session expired | Save position locally, go to login, resume after |
| Track deleted or file missing | Notice, skip; stop after 3 failures in a row |
| Autoplay blocked by browser | Stay paused and show play |
| Two devices playing | Both play; the latest saved state wins |
| Format the browser cannot play | Error, skip |

## Tasks
1. `[you]` Stream endpoint with ranges and headers
2. `[agent]` Plain player page (stage 1)
3. `[agent]` `POST /plays` and playback state
4. `[agent]` Player state machine, queue, shuffle, repeat
5. `[agent]` Media Session and resume

## Tests
- [ ] Full, partial, open-ended and suffix ranges; impossible range gets 416
- [ ] Signed-out stream gets 401
- [ ] Streaming holds no pool connection (pool of 1 serves a second request during a stream)
- [ ] Sending an event twice stores it once
- [ ] Queue and state machine unit tests; Playwright: log in, play, reload, resume
