# 07 · Home and recommendations (stage 6)

**Goal:** a home page with ranked suggestions that say why. Plays are recorded from stage 1.

## Home sections
Recently played · Recently added · Most played (90 days) · Recommended for you.

## Endpoint
`GET /home` → {recently_played, recently_added, most_played, recommended: [{track, reason}]},
up to 20 each.

## Steps
1. Rules only: recently added, most played, liked but not heard for 60 days.
2. Scoring, below.
3. Optional later: audio embeddings in pgvector.

## Score
```
score = 0.30 artist + 0.20 genre + 0.20 together + 0.10 fresh
        - 0.15 recent - 0.25 skip
```
Every feature is between 0 and 1. Weights are configuration.

| Feature | Meaning |
|---|---|
| artist, genre | User's share of listening to this artist or genre; a play's weight halves every 30 days; likes add weight |
| together | How often played in the same session (gaps under 30 minutes) or playlist as recent favourites |
| fresh | 1 when just added, falling to 0 over 30 days |
| recent | 1 if heard today, falling to 0 over 14 days |
| skip | skips / (plays + 3), so one skip does not bury a track |

- Candidates: tracks by liked artists or genres, co-played tracks, new additions.
- At most 3 tracks per artist. Break ties by track id so results are stable.
- Reason: the largest positive part, stored as `reason_code` and `reason_track_id`, shown as
  "Because you played ...", "You like <artist>" or "New in the library".
- Uses only the user's own history. Never reveal what another user listened to.

## Job
Nightly, one user at a time, replacing that user's rows in a transaction. A failure for one user
does not stop the others. Delete the `home` cache key afterwards.

## Frontend
| State | Shown |
|---|---|
| Loading | skeleton rows |
| New user | recently added, with "Play a few songs to get suggestions" |
| Empty library | "Add music" |
| Error | retry; other pages still work |

## Failure cases
| Case | Behaviour |
|---|---|
| Job has not run | Serve rules-based results |
| Recommended track deleted | Cascade removes it |
| Library under 20 tracks | Show what there is |

## Judging it
Compare skip rate and likes of recommended plays with other plays, before and after a change.

## Tasks
1. `[agent]` Home endpoint with rules
2. `[you]` Scoring as pure functions
3. `[agent]` Nightly job and storage
4. `[agent]` Home screen

## Tests
- [ ] Table tests for each feature and the total, with a fixed clock
- [ ] New user, single track and all-skipped cases
- [ ] Running the job twice gives the same rows
- [ ] One user's history never changes another's results
