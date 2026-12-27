# 05 · Playlists and likes (stage 3)

**Goal:** each user organises music privately. Tables: playlists, playlist_items, likes.

## User flows
1. Create, rename and delete a playlist.
2. Add tracks from any list; reorder and remove them.
3. Like or unlike; see Liked songs, newest first.
4. Play a playlist or Liked songs.

## Endpoints
| Method and path | Request | Success | Errors |
|---|---|---|---|
| GET /playlists | | own playlists | |
| POST /playlists | name (1 to 100) | 201 | 400 |
| GET /playlists/{id} | | playlist with version | 404 |
| PATCH /playlists/{id} | name | 200 | 404 |
| DELETE /playlists/{id} | | 204 | 404 |
| GET /playlists/{id}/tracks | cursor | items in order | 404 |
| POST /playlists/{id}/tracks | track_ids (max 500) | 201 version | 404 |
| DELETE /playlists/{id}/tracks/{item_id} | | 204 version | 404 |
| PUT /playlists/{id}/order | item_ids, version | 200 version | 400, 404, 409 |
| GET /me/likes | cursor | liked tracks | |
| PUT, DELETE /tracks/{id}/like | changed_at (optional) | 204 | 404 |

## Backend logic
- Every playlist query filters by `owner_id`; someone else's is 404. The owner role is no exception.
- Items have their own id, so a track can appear twice.
- Changes lock the playlist row, renumber positions and raise `version` in one transaction.
- Reorder must list exactly the current items; a stale version is 409.
- Likes are idempotent. Apply a change only if `changed_at` is newer than the stored one, so an old
  offline action cannot undo a newer choice. Missing or future times mean now.
- Limits: 500 playlists a user, 5,000 items a playlist.

## Frontend
- Like and reorder update the screen at once and roll back with a notice if the server refuses.
- On 409 reload the playlist and say it changed elsewhere.
- Drag to reorder, with move up and down buttons for keyboard users.
- Confirm before deleting.

| State | Shown |
|---|---|
| Loading | skeleton |
| No playlists | "Create your first playlist" |
| Empty playlist | "Add tracks from your library" |
| No likes | "Songs you like appear here" |
| Error | message and retry |

## Failure cases
| Case | Behaviour |
|---|---|
| Track deleted from library | Its items disappear |
| Double click on add | Button disabled while saving |
| Offline on phone | Likes queue up and sync; playlist editing is disabled |

## Tasks
1. `[agent]` Playlist endpoints
2. `[agent]` Likes
3. `[agent]` Screens

## Tests
- [ ] Another user gets 404 on every playlist endpoint
- [ ] Positions stay unique and continuous after add, remove, reorder and concurrent adds
- [ ] Stale reorder gets 409
- [ ] Older like change is ignored
