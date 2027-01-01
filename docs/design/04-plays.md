# Play history (stage 1, PR 8)

Spec: [04](../specs/04-playback.md), the `POST /plays` part of task 3.

**Out of scope:** resume position (`playback_state` is a stage 3 table), the player, reading history.

## Approach
A batch goes to Postgres as one `INSERT ... SELECT` from JSON, joined to `tracks`. One round trip,
and the clamps sit next to the write. Alternative: insert events one by one, which is simpler to
read but costs up to 100 round trips.

## Failure and security points
- The event id comes from the client, so resending stores nothing new.
- A bad event, unknown track or repeat is counted as ignored. Refusing the batch would make the
  client retry it forever.
- The user comes from the session. A body with extra fields is refused.
