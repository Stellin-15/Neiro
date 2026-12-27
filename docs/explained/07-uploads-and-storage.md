# 7 · Uploads and file storage (upload and list built; edit and delete planned)

Spec: [02](../specs/02-adding-music.md). Code: `internal/storage`, `internal/library`.

## Where files live
Files on disk, facts about them in Postgres. Alternative: store audio inside the database (backups
become huge and streaming awkward), or object storage such as S3 or MinIO (needed once there are
several servers).

## The storage interface
```
type Store interface {
    TempFile() (*os.File, error)
    Put(ctx, key, localPath) error
    Open(ctx, key) (seekable reader, info, error)
    Delete(ctx, key) error
    FreeBytes() (uint64, error)
}
```
An **interface** names what is needed, not how. Local disk now, S3 later, with no change to the
upload or streaming code. Do not invent interfaces for things with only one likely version.

## Upload
```
check signed in, rate limit, content length, free space
copy the body in chunks to a temporary file, updating a SHA-256 as it goes
ffprobe: one audio stream, allowed codec, no video
checksum already known? delete temp, 409 with the existing track
read tags (title, artist, album, year); no title or artist tag? try "Artist - Title"
key = audio/ab/<new id>.mp3         (made by the server)
move temp to key                    (rename on one disk is atomic)
transaction: artists, album, track, links
  if it fails: delete the file
```
| Idea | Why |
|---|---|
| **Streaming the body** | A 200 MB file must not sit in memory |
| **Never use the client's file name** | `../../etc/passwd` is **path traversal** |
| **Check content, not extension** | Anyone can rename anything `.mp3` |
| **Limit what ffprobe may open** | A playlist file is a list of other files and URLs it would follow |
| **Checksum** | The same file twice is one track (content addressing) |
| **Temp then rename** | Readers never see half a file |
| **Clean up on failure** | Disk and database cannot share a transaction, so order the steps and undo |

That last row is the general problem of **writing to two systems**. The worst case here is an
orphan file, which a sweep can remove. The other order could leave a track with no file.

## Which formats
MP3, AAC (M4A), FLAC, Opus, Vorbis play in current browsers (check Safari for Ogg). Nothing is
re-encoded: it costs CPU and loses quality.

## Artists and names
`name_key` = lower case, accents removed, spaces collapsed, so "Beyoncé" and "beyonce " are one
artist. "Artist A feat. B" becomes a main and a featured credit.

## Listing
Newest first, a page at a time. The cursor holds the last row's time and id (**keyset pagination**):
the next page starts after it, using the index, however deep you are. Artists for the whole page
come in one query, avoiding one query per track (the **N+1** problem).

## Editing and stale writes
`PATCH` sends the `updated_at` you read. If the row changed since, reply 409. This is **optimistic
locking**: assume no clash, detect it if there is. Alternative: lock the row while someone edits,
which gets stuck when they walk away. Fields a person edited go in `edited_fields`, so automatic
metadata never overwrites them.

## Deleting
Delete rows first, then queue file removal. A crash leaves a harmless orphan.

## Check yourself
1. What happens if the disk fills halfway through an upload?
2. Two people upload the same song at once. Which line of defence settles it?

**Go deeper:** [uploads and storage, in depth](deep/07-uploads-and-storage.md)
