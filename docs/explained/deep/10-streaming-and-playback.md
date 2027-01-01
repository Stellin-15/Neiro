# 10 · Streaming and playback, in depth

[Overview](../10-streaming-and-playback.md) · Code below is simplified; the real handler is in
`internal/library/stream.go`.

## Numbers first
128 kbps is 16 KB a second. A 4 minute song is about 3.8 MB. On a 20 Mbps link it downloads in under
2 seconds, so "streaming" here means: start before the whole file arrives, and jump anywhere.

## A range conversation
```
> GET /tracks/42/stream        Range: bytes=0-
< 206   Content-Range: bytes 0-3839999/3840000   ETag: "9f2c..."
  (the user drags to the middle; the player closes and asks again)
> Range: bytes=1920000-        If-Range: "9f2c..."
< 206   Content-Range: bytes 1920000-3839999/3840000
```
`If-Range` says: give me the part only if the file is unchanged, else the whole file. The ETag value
must be in quotes.

## The handler
```go
track, err := q.GetTrack(ctx, id)              // connection returned when this line ends
f, info, err := store.Open(ctx, track.FileKey)
defer f.Close()
w.Header().Set("Content-Type", track.MimeType)
w.Header().Set("ETag", `"`+hex.EncodeToString(track.Checksum)+`"`)
w.Header().Set("Cache-Control", "private, max-age=86400")
http.ServeContent(w, r, "", info.ModTime, f)
```
`ServeContent` needs only something that can **seek**, which is why `Open` returns that. On Linux,
Go can hand a file to the network using `sendfile`, without copying it through the program, when no
wrapper gets in the way.

Slow clients are handled by **back-pressure**: if the phone reads slowly, writes block, so memory
does not fill.

## Deadlines that move
```go
func (w deadlineWriter) Write(p []byte) (int, error) {
    _ = w.control.SetWriteDeadline(time.Now().Add(writeTimeout))
    return w.ResponseWriter.Write(p)
}
```
This is an **idle timeout** rather than a total one. The cost: wrapping the writer gives up `sendfile`,
which hardly matters at this scale.

## The player as transitions
```
idle    --play(track)-->  loading
loading --canplay------>  playing
loading --error-------->  error
playing --pause-------->  paused
playing --waiting------>  loading
playing --ended-------->  ended --next--> loading
error   --skip--------->  loading   (stop after 3 in a row)
```
Write it as `next(state, event) -> state`. Pure, so every path is testable without audio.

## Counting time truly
```
on each time update:
    delta = position - lastPosition
    if 0 < delta < 2 seconds: listened += delta     // a jump is a seek, not listening
    lastPosition = position
```

## Exactly-once counting from at-least-once sending
```
client: id = uuid(); add to local queue; send; remove on success
server: INSERT ... ON CONFLICT (id) DO NOTHING
```
On tab close, `fetch(..., {keepalive: true})` can still deliver. `navigator.sendBeacon` would not
work here: it cannot set the CSRF header.

The whole batch is one statement, `INSERT ... SELECT FROM jsonb_to_recordset(...)`, so 100 events
cost one round trip to the database. See `queries/playback.sql`.

## In other systems
| System | What differs |
|---|---|
| **Netflix, YouTube** | Adaptive bitrate (DASH/HLS): many qualities cut into seconds-long pieces; the player picks by measured bandwidth |
| **Netflix Open Connect** | Their own CDN boxes placed inside internet providers |
| **Spotify** | Caches audio on the device and prefetches, so playback feels instant |
| **Live radio** | HLS playlists that keep growing |
| **Zoom, WhatsApp calls** | WebRTC over UDP: drop late audio instead of waiting |
| **Stripe** | Idempotency keys on payments: the same idea as your play event id |
| **Google Analytics** | Events batched and sent with beacons |

## Try it
`curl -I` the stream, then `curl -H "Range: bytes=0-99" -o part.bin -D -` and read the headers.

## Questions, with answers
1. *Why not load the file into memory and send it?* Memory per listener, and ranges by hand.
2. *Why can TCP be bad for a phone call but fine for music?* Waiting to resend adds delay; music can
   buffer ahead, a conversation cannot.
