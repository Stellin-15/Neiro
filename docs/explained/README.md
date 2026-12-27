# Neiro explained

The whole project in readable logic: what each part does, why, what else could have been done, and
the idea worth keeping. The [specs](../specs/) say what to build; this says how it works and why.

Each chapter is marked **Built** (walks through real code) or **Planned** (logic in pseudocode,
which may change when built). Update the chapter in the same pull request as the code.

Each chapter is a short overview with a link to its [deep dive](deep/README.md).

## Read in this order
| # | Chapter | Status |
|---|---|---|
| 1 | [The big picture](01-big-picture.md) | Design |
| 2 | [Go, startup and the request path](02-go-and-the-request-path.md) | Built |
| 3 | [The database](03-database.md) | Built (stage 1 tables) |
| 4 | [Passwords and tokens](04-passwords-and-tokens.md) | Built |
| 5 | [Login, sessions and permissions](05-login-and-sessions.md) | Partly built |
| 6 | [Invites and accounts](06-invites-and-accounts.md) | Planned (queries built) |
| 7 | [Uploads and file storage](07-uploads-and-storage.md) | Planned |
| 8 | [YouTube downloads and job queues](08-downloads-and-queues.md) | Planned |
| 9 | [Library, search, playlists and likes](09-library-search-playlists.md) | Planned |
| 10 | [Streaming and playback](10-streaming-and-playback.md) | Planned |
| 11 | [The web app](11-web-app.md) | Planned |
| 12 | [The phone app and offline](12-phone-and-offline.md) | Planned |
| 13 | [Recommendations](13-recommendations.md) | Planned |
| 14 | [Caching](14-caching.md) | Planned |
| 15 | [Security](15-security.md) | Design |
| 16 | [Testing and CI](16-testing-and-ci.md) | Built |
| 17 | [Running it: Docker, logs, backups, deploy, Kubernetes](17-operations.md) | Partly built |
| 18 | [Scaling to 25,000](18-scaling.md) | Planned |
| 19 | [Glossary](19-glossary.md) | |

## How to study a chapter
1. Read the flow and try to say it back without looking.
2. Open the files it names and follow one request through them.
3. Answer the questions at the end. If you cannot, ask.
4. Break something on purpose (delete a check) and see which test fails.
