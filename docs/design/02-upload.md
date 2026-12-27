# Upload and track list (stage 1, PR 6)

Spec: [02](../specs/02-adding-music.md), tasks 1, 2 and the list part of 3.

**Out of scope:** edit and delete, artwork, genres, metadata jobs, YouTube links, streaming.

## Approach
`api` streams the upload to a temporary file on the music disk while hashing it, checks it with
ffprobe, renames it to a server-made key, then writes the rows in one transaction.

Alternative: accept the file and check it later in the worker. It answers faster, but the queue does
not exist yet and "not a music file" would arrive after the upload looked successful.

## Failure and security points
- Content decides the type. ffprobe is limited to local files and audio containers, so a playlist
  cannot make it read other files or fetch URLs, and it has a timeout.
- File names from the client are used only as a fallback title.
- Same file at the same moment: the unique checksum picks one winner.
- Insert fails: the stored file is removed. Crash: day-old temporary files go at the next start.
- 30 uploads an hour per user; uploads stop when free space is under the minimum.

## Later
ffprobe runs with the program's own access. A sandbox is worth considering before strangers upload.
