# Neiro

**Neiro** (音色, "tone colour") is a self-hosted, invite-only music player with a web app and a
phone app. It runs on an old laptop and is reached privately over Tailscale.

It is also a learning project: build a real system end to end, then scale it in tiers from
50 to 25,000 simulated users.

## Status
Early development: the API starts and answers health checks. Login and playback come next.

## Planned features
- Upload your own audio files, or add a track from a YouTube link
- One shared library with search, plus private playlists and likes
- Streaming with a play queue that remembers where you were
- Offline listening on the phone
- Recommendations that say why ("because you played ...")
- Invite-only accounts, logs, metrics and tested backups

## Architecture
```
Phone app / Web app
        |  Tailscale (private, encrypted)
Laptop: tailscale serve -> Caddy -> api (Go) -> PostgreSQL, Redis, audio files
                                    worker (Go + yt-dlp + ffmpeg) <- job queue
```

## Documentation
| Read | For |
|---|---|
| [Explained](docs/explained/README.md) | The whole system, in plain logic, with the reasons |
| [Product](docs/product.md) | Users, scope, screens and flows |
| [Architecture](docs/architecture.md) | Services, data model, caching, queues |
| [Specs](docs/specs/) | Detailed behaviour of each flow |
| [Security](docs/security.md) | Access, sessions, input rules |
| [Testing](docs/testing.md) | How code is checked |
| [Scaling](docs/scaling.md) | User tiers and load tests |
| [Decisions](docs/adr/) | Why things are the way they are |

## Working on it
```bash
git config core.hooksPath .githooks   # once per clone: check before every push
bash scripts/check.sh                 # the same checks CI runs
eval "$(bash scripts/testdb.sh start)"   # throwaway databases for tests
docker compose --env-file .env -f deploy/compose/compose.yaml up --build   # run everything
```
Changes go through a branch and a pull request. See [conventions](docs/conventions.md).

## A note on downloading
Downloading from YouTube breaks its terms of service and can infringe copyright. Keep your
library private, and prefer uploading files you own. This repository contains no music.
