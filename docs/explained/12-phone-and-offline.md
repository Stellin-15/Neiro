# 12 · The phone app and offline (planned)

Spec: [06](../specs/06-mobile-offline.md). Android first.

## Why React Native with Expo
One language with the web and most code usable for iPhone later. Alternatives: **Kotlin** (best
Android control, Android only), **Flutter** (cross-platform, another language), a **PWA** (no
install; weak background audio and storage control).

## Offline first
The phone keeps its own small database and audio files, and treats the network as optional.
```
tables: tracks, downloads(path, size, state), collections, outbox
play:   local file complete? use it : stream it
```

## Downloading
```
to name.part, resume with Range if it exists
check size and checksum, then rename
stop at the size limit
```
The same temp-then-rename idea as uploads.

## Sync and the outbox
Actions made offline are written to an **outbox** and sent later.
```
for each entry, oldest first:
  send it
  success -> remove
  no network or 5xx -> stop, try later with backoff
  other 4xx -> it will never succeed: drop and log
then ask which downloaded tracks still exist or changed
```
This is safe only because the server accepts repeats (chapter 10) and compares times for likes.
The result is **eventual consistency**: devices disagree for a while, then agree.

| Conflict approach | Note |
|---|---|
| Last write wins (chosen) | Simple; a clock that is wrong can win |
| Server versions | Detects clashes; someone must resolve |
| CRDTs | Merge automatically; for collaborative editing |

## Running in the background
Android stops idle apps to save battery. Audio must run as a **foreground service** with a
notification. Libraries change often, so choosing one starts with a small experiment (a **spike**).

## Security on the phone
Token in secure storage, not ordinary files. Revoking stops sync and deletes data at next contact;
a phone that never reconnects keeps its files. Say such limits honestly.

## Install
Build the APK yourself and keep the signing key backed up and out of git.

## Check yourself
1. You like a song offline, then unlike it on the web. The phone reconnects. What should happen?
2. Why resume downloads instead of restarting them?

**Go deeper:** [phone and offline, in depth](deep/12-phone-and-offline.md)
