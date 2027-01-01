# 02 · Adding and managing music

**Goal:** get audio into the shared library by upload (stage 1) or YouTube link (stage 2), and fix
its details. Tables: tracks, artists, albums, track_artists, genres, downloads.

## User flows
1. **Upload:** drag files → progress per file → each appears, or says why not.
2. **Link:** paste a YouTube link → queued → running → done (link to track) or failed (reason, retry).
3. **Edit:** change title, artists, album, year, genres, artwork.
4. **Delete:** confirm → gone for everyone. Only the uploader or owner can edit or delete.

## Endpoints
| Method and path | Request | Success | Errors |
|---|---|---|---|
| POST /uploads | multipart `file` | 201 track | 400, 409 duplicate (with `track_id`), 413, 415, 429, 507 disk nearly full |
| GET /tracks | cursor, limit | 200, newest first | 400 |
| GET /tracks/{id} | | 200 track | 404 |
| POST /downloads | url | 202 download; 200 if already there | 400 not a YouTube video link, 429 |
| GET /downloads | cursor | own downloads (owner: all) | |
| POST /downloads/{id}/retry | | 202 | 404, 409 not failed |
| PATCH /tracks/{id} | title, artists[], album, year, genres[], updated_at | 200 track | 403, 404, 409 stale |
| PUT /tracks/{id}/artwork | image, 10 MB max | 200 | 403, 415 |
| DELETE /tracks/{id} | | 204 | 403, 404 |

## Upload logic
1. Limit the body (200 MB) in Caddy and in `api`. Stream to a temporary file on the storage disk
   while computing SHA-256. Check free space first; keep at least 10 GB free.
2. ffprobe with a timeout: exactly one audio stream; codec MP3, AAC, FLAC, Vorbis or Opus. An
   attached picture is allowed; real video is refused.
3. Checksum already known: delete the temporary file, return 409.
4. Read tags. Fall back to the file name for the title and "Unknown artist".
5. Store under a server-made key `audio/<2 chars>/<track id>.<ext>`, then insert the rows in one
   transaction. If the insert fails, delete the file.
6. Add `fetch_metadata` (stage 2, when the queue exists).

## Download logic
**api:** accept `youtube.com`, `www.`, `m.`, `music.youtube.com` and `youtu.be`. Extract the video
id and rebuild `https://www.youtube.com/watch?v=<id>`. Playlist and channel links are refused.
If a track has this id, answer 200 with it. If a queued or running download has it (unique partial
index), return that one. Otherwise insert `queued` and add the job with task id = download id.

**worker:**
1. Set `running`, count the attempt. Stop if already `done`.
2. Read metadata first; refuse live streams and anything over 20 minutes.
3. Run yt-dlp with arguments (no shell): best M4A audio, else best audio; `--no-playlist`; size
   limit 200 MB; 10 minute timeout; a temporary folder per job; URL after `--`.
4. Convert with ffmpeg only if the codec is not accepted above (to AAC).
5. Run the same verify, checksum and store steps as upload. A known checksum links the existing
   track.
6. Set `done`; remove the temporary folder in every outcome.

| error_code | Meaning shown | Retry |
|---|---|---|
| unavailable | Video is private, removed or region blocked | no |
| age_restricted | Needs a signed-in YouTube account | no |
| too_long, too_large, live | Over the limits | no |
| blocked | YouTube refused the request; try later or update yt-dlp | 3 times, backoff |
| network | Could not reach YouTube | 3 times, backoff |
| disk_full | Server is out of space | no |
| internal | Something went wrong (see logs) | once |

Concurrency is 1 (at most 2). `reconcile` re-adds `queued` rows older than a minute and `running`
rows not updated for 15 minutes. yt-dlp breaks often: keep it easy to update.

## Metadata
- Take title and artists from tags or yt-dlp fields; else split "Artist - Title" and drop suffixes
  like "(Official Video)". "feat." names become featured artists.
- Match artists by normalised name (case, spacing, accents).
- MusicBrainz lookup: at most 1 request a second, a generic User-Agent with no personal details.
  Never overwrite a field the user edited.
- Artwork: check it is an image, resize to 512 px JPEG, name by hash.
- Delete: remove rows in a transaction, then `delete_files`. Remove artwork only if unused.

## Frontend
- Upload up to 2 files at once; show progress, cancel, per-file errors; warn before leaving.
- Downloads list polls every 3 s while anything is queued or running, then stops.
- On done, refresh the library queries.
- States: empty "No downloads yet"; 409 shows "Already in your library" with a link; 429 shows
  when to retry.

## Failure cases
| Case | Behaviour |
|---|---|
| Upload interrupted | Temporary file removed; old ones swept hourly |
| Same file uploaded twice at once | Unique checksum: one wins, the other gets 409 |
| Worker dies mid-download | Job retried; `reconcile` as backstop |
| Redis down on POST /downloads | Row stays `queued`, added later |
| Track deleted while playing | Current buffer finishes; next request 404, player skips |

## Tasks
1. `[agent]` Storage interface and local disk version
2. `[agent]` Upload with verification and tags
3. `[agent]` Track list, edit, delete and permissions
4. `[agent]` asynq setup, `reconcile`
5. `[agent]` URL parsing, download endpoints, worker with fake yt-dlp in tests
6. `[agent]` Metadata, artwork, MusicBrainz
7. `[agent]` Upload and download screens

## Tests
- [ ] Each accepted codec works; a text file renamed `.mp3` gets 415; oversize gets 413
- [ ] URL table test: hosts, tricks (`youtube.com.evil.test`), playlists, leading `-`
- [ ] Duplicate upload and duplicate link create one track
- [ ] Each error_code sets the right status and retry behaviour
- [ ] Member cannot edit or delete another's track
- [ ] A lost job is re-added
