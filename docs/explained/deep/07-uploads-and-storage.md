# 7 · Uploads and storage, in depth

[Overview](../07-uploads-and-storage.md) · Go below is simplified; the real code is in
`internal/library/service.go`.

## What an upload looks like on the wire
`multipart/form-data`: the body is split into parts by a boundary string, each with its own headers
(including a file name the client invented).

## Copy and hash in one pass
```go
r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
part := nextFilePart(r.MultipartReader())
tmp  := os.CreateTemp(uploadDir, "up-*")
defer os.Remove(tmp.Name())          // harmless once renamed
hash := sha256.New()
n, err := io.Copy(io.MultiWriter(tmp, hash), part)
tmp.Sync(); tmp.Close()
```
`io.Reader` and `io.Writer` are Go's plumbing: data moves in small buffers, so memory use is the
same for 3 MB or 3 GB. `MultiWriter` sends each chunk to the file and the hash together.

## Checking the content
```
ffprobe -v error -print_format json -show_format -show_streams <file>
```
Accept exactly one audio stream. Cover art appears as a "video" stream flagged as an attached
picture. Run it with a timeout: parsers are a common place for crashes and vulnerabilities.

## The two-system problem, step by step
| Order | Crash in the middle leaves |
|---|---|
| file, then row (chosen) | an orphan file, harmless, swept later |
| row, then file | a track that cannot play, visible to users |

General rule: do the step whose leftover is harmless first, and make a sweeper for leftovers.

## Atomic rename
`rename` within one filesystem swaps the name in one step: the final path has the whole file or
nothing. Across filesystems it becomes a copy and loses that, so the temp folder is on the music
disk.

## Duplicates
The unique index on `checksum` is the real guard. A pre-check only gives a friendlier message.
Note what a checksum cannot see: the same song at another bitrate is a different file. Matching by
sound needs **acoustic fingerprinting** (Chromaprint and AcoustID; Shazam is the famous relative).

## Edits and lost updates
```
A reads (updated_at 10:00)          B reads (updated_at 10:00)
A saves -> updated_at 10:05
B saves "WHERE updated_at = 10:00" -> 0 rows -> 409
```
Without the condition, B silently erases A's change (**lost update**).

## In other systems
| System | Related idea |
|---|---|
| **Git** | Stores every file under the hash of its content; duplicates cost nothing |
| **Dropbox** | Splits files into blocks and hashes each, so only changed blocks upload |
| **S3 multipart, YouTube resumable upload** | Upload in pieces and resume after a drop |
| **S3 pre-signed URLs** | The client sends the file straight to storage; your server only signs |
| **Wikipedia edit conflict** | Optimistic locking you have probably met |
| **HTTP `If-Match`** | The standard header form of the same check |

At tier 3, pre-signed uploads stop large bodies passing through `api`.

## Try it
Upload a text file renamed to `.mp3`. Then pull the plug (stop the server) mid-upload and look in
the temp folder.

## Questions, with answers
1. *Why not trust `Content-Type`?* The client chooses it.
2. *Why check free space first?* A full disk also stops Postgres writing, which breaks everything.
