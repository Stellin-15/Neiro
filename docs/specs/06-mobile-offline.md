# 06 · Android app and offline (stage 4)

**Goal:** play with the screen locked and no internet. Android first. Keep code cross-platform,
but iPhone is not built or claimed until it can be tested.

## User flows
1. Install the APK, turn on Tailscale, enter the server address, log in.
2. Download a track, playlist or Liked songs; see progress and space used.
3. Play offline, locked, with notification and headphone controls.
4. Back online, plays and likes sync by themselves.
5. Remove downloads, set a size limit (default 5 GB), allow mobile data (default off).

## Server needs
Device login (spec 01), streaming with ranges (04), `POST /plays` (04), likes with `changed_at`
(05), and `POST /tracks/check` {ids} → {existing: [{id, updated_at, checksum}]} (max 500).

## Local storage
- Token in SecureStore.
- SQLite: `tracks` (metadata), `downloads` (track_id, path, size, checksum, state),
  `collections` (what was marked for download), `outbox` (id, kind, payload, created_at).
- Audio in the app's private folder.

## Logic
**Downloading:** 2 at a time; to a `.part` file, resumed with `Range`; verify size and checksum,
then rename. Stop at the size limit and say so. Never delete user-chosen downloads silently.

**Playing:** use the local file if complete, otherwise stream. Offline, the queue holds only
downloaded tracks.

**Sync** (on reconnect, on app open, after a change while online):
1. Send the outbox oldest first: plays in batches (safe to repeat), likes with their original time.
2. Remove an entry only after success. On 5xx or no network, back off. On other 4xx, drop it and log.
3. Check downloaded ids: delete removed tracks, refresh changed ones, fetch tracks newly added to a
   marked playlist.

**Sign out or revoked (401):** delete the token, downloads and outbox. A phone that never
reconnects keeps its files; revoking cannot reach it.

## Screens and states
| Screen | States |
|---|---|
| Login | "Cannot reach the server. Is Tailscale on?" |
| Home, library, search | offline banner; downloaded items only |
| Downloads | empty; in progress; failed with retry; "Storage limit reached" |
| Now playing | buffering; "Not downloaded" when offline |

## Failure cases
| Case | Behaviour |
|---|---|
| App killed mid-download | Resume the `.part` file next start |
| Phone storage full | Stop, keep finished files, explain |
| Android battery saver | Playback runs as a foreground service with a notification |
| File corrupt | Delete and offer to download again |
| Incoming call | Pause; resume after |

## Build and install
Build the APK on your own computer to avoid paid build services. Keep the signing key out of git
and back it up: losing it means reinstalling the app.

## Tasks
1. `[agent]` Spike: compare current Expo-compatible audio libraries for background play, lock
   screen and auth headers. Record in an ADR.
2. `[agent]` App skeleton, login, library, search
3. `[agent]` Player and background controls
4. `[agent]` Download manager and storage screen
5. `[agent]` Outbox and sync

## Tests
- [ ] Unit: outbox order, retry, duplicate safety; size limit; download state machine
- [ ] By hand on a real phone: aeroplane mode, locked screen, call interruption, reboot
