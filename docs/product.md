# Product

## Purpose
Replace Spotify for the owner and invited friends, with music they control.

## Users and roles
| Role | Can |
|---|---|
| Owner | Everything a member can, plus invite and remove users, reset passwords, edit or delete any track, see operations dashboards |
| Member | Listen, search, add music, edit or delete tracks they added, manage own playlists, likes and devices |

## Core decisions
- **One shared library.** Every user sees every track.
- **Playlists, likes, history and recommendations are private** to each user.
- **Invite only.** There is no sign-up page.

## Scope
**In:** upload, YouTube download, library, search, playlists, likes, streaming, offline on phone,
recommendations, invite-only accounts, logs, metrics, backups.

**Out for now:** public sign-up, app store release, social features, sharing playlists,
YouTube playlist import, microservices, video, iPhone app (until it can be tested).

## Getting a friend in
1. The owner shares the laptop with them in Tailscale.
2. They install Tailscale, make their own free account and accept the share.
3. The owner creates a Neiro invite and sends the link (there is no email server).
4. They open the link, choose a name and password, and are in.

## Screen map
| Screen | Web | Phone | Spec |
|---|---|---|---|
| Login, accept invite, reset password | yes | login only | 01 |
| Home (recent, most played, recommended) | yes | yes | 07 |
| Library (tracks, artists, albums) | yes | yes | 03 |
| Search | yes | yes | 03 |
| Add music (upload, paste link, job status) | yes | paste link only | 02 |
| Track editing | yes | no | 02 |
| Now playing and queue | yes | yes | 04 |
| Playlists and liked songs | yes | yes | 05 |
| Downloads and storage | no | yes | 06 |
| Settings (profile, password, devices) | yes | yes | 01 |
| Admin (users, invites) | yes, owner | no | 01 |

Every screen defines loading, empty, error and offline states in its spec.

## Flows and build order
| Stage | Delivers | Spec | Done when |
|---|---|---|---|
| 0 | Server | [00](specs/00-server-setup.md) | SSH works over Tailscale; a home-network scan shows nothing open |
| 1 | First song, CI, backup script | [01](specs/01-accounts.md), [02](specs/02-adding-music.md) upload, [04](specs/04-playback.md) | A logged-in user plays an upload; a logged-out request is refused |
| 2 | Downloads | [02](specs/02-adding-music.md) | A pasted link appears in the library; a failure shows why |
| 3 | Web player and visibility | [03](specs/03-library-search.md), [05](specs/05-playlists-likes.md), [08](specs/08-operations.md) | Used daily; a failed request can be traced |
| 4 | Android app | [06](specs/06-mobile-offline.md) | Plays with the screen locked and no internet |
| 5 | Caching | [architecture](architecture.md#caching) | Before and after numbers written down |
| 6 | Recommendations | [07](specs/07-recommendations.md) | Home shows ranked suggestions with reasons |
| 7 | Automatic deploy and backups | [08](specs/08-operations.md) | A merge deploys itself; a restore is tested |
| 8 | Kubernetes | [08](specs/08-operations.md) | Runs on k3s with a tested rollback |

Scaling tiers run after stage 5 and are described in [scaling.md](scaling.md).

## Learning track
Learn the core of an area when a stage needs it; at most one optional extra per stage.
Networking, security, backend, data, delivery, observability, frontend, design, system design.
