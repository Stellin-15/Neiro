# 10 · Streaming and playback (streaming and play events built; player planned)

Spec: [04](../specs/04-playback.md). Code: `internal/library/stream.go`, `internal/playback`.

## Range requests
The player does not fetch a whole file before starting.
```
request:  Range: bytes=1000000-
reply:    206 Partial Content, Content-Range: bytes 1000000-4999999/5000000
```
Seeking is just another range. Go's `http.ServeContent` implements this, including 416 for an
impossible range.

| Option | Use when |
|---|---|
| Range requests on one file (chosen) | Good connections, simple |
| **HLS / DASH** (many short segments, several qualities) | Slow or changing networks, live audio |
| WebRTC | Real-time, two-way |

## The handler
```
authenticate
track = look up          (the database connection is returned here)
file  = storage.Open(track.file_key)
set Content-Type, ETag = checksum, Cache-Control: private
ServeContent(file)
```
A song can stream for minutes. Holding a connection that long with a pool of 10 means ten
listeners freeze the whole app. An **ETag** lets the client ask "still the same?" and get 304.
`private` stops shared caches keeping protected audio.

There is no server-wide write timeout, because it would cut off long songs. Instead each piece sent
moves a 2 minute deadline forward, so a connection that stopped reading is eventually dropped.

## The player is a state machine
```
idle -> loading -> playing <-> paused -> ended
            \__________ error __________/
```
Naming the states rules out nonsense such as "playing and loading and errored", which separate
true/false flags allow.

- The **queue** is the list you started from; shuffle reorders what is left and can be undone.
- Preload the next track near the end to shorten the gap.
- Save `{queue, index, position}` on pause, change and every 10 seconds, to resume anywhere.
- **Media Session API** gives lock screen and headphone buttons.

## Play events
```
{id (made by client), track_id, started_at, ms_played, skipped, source}
server: INSERT ... ON CONFLICT (id) DO NOTHING
```
If the reply is lost the client sends again, and the same id means it counts once. This is an
**idempotency key**. `ms_played` is time heard, not position. Skipped: moved on before 30 seconds
or half. The server takes the user from the session, never the body, and clamps impossible values:
**never trust client data**. One bad event is ignored rather than refusing the batch, or the client
would retry it forever and block everything behind it (a **poison message**).

## Failures
Network drop: retry from the same place three times, then pause. Missing file: skip, but stop after
three in a row so a broken disk does not spin through the library.

## Check yourself
1. Why record events rather than only a play count on the track?
2. What would two devices playing at once do to saved position?

**Go deeper:** [streaming and playback, in depth](deep/10-streaming-and-playback.md)
