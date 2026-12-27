# 13 · Recommendations, in depth

[Overview](../13-recommendations.md) · Go below is a sketch.

## The pipeline every large system shares
```
1. candidates   narrow thousands to a few hundred (cheap)
2. score        rank them (more careful)
3. re-rank      variety, filters, business rules
4. show         and record what happened
```

## A worked score
Track A: by your most played artist, not heard for two weeks.
Track B: new in the library, by an unknown artist.

| Feature | Weight | A | B |
|---|---|---|---|
| artist | 0.30 | 0.8 | 0.0 |
| genre | 0.20 | 0.5 | 0.3 |
| together | 0.20 | 0.4 | 0.0 |
| fresh | 0.10 | 0.0 | 1.0 |
| recent | -0.15 | 0.0 | 0.0 |
| skip | -0.25 | 0.1 | 0.0 |

A = 0.24 + 0.10 + 0.08 - 0.025 = **0.395**. B = 0.06 + 0.10 = **0.16**. A wins; its largest part is
artist, so the reason shown is "You like <artist>".

## The code
```go
func Score(f Features, w Weights) (float64, Reason) {
    parts := []part{{ArtistReason, w.Artist*f.Artist}, {GenreReason, w.Genre*f.Genre}, ...}
    total := 0.0; best := parts[0]
    for _, p := range parts { total += p.value; if p.value > best.value { best = p } }
    return total - w.Recent*f.Recent - w.Skip*f.Skip, best.reason
}
```

## Features from events
```
weight(play) = 0.5 ^ (age_days/30)
artist_share = sum(weights for this artist) / sum(all weights)
together(x)  = sessions containing x and a recent favourite / sessions containing a favourite
```
A **session** ends after 30 quiet minutes. Sorting a user's plays by time and cutting at gaps is
called sessionisation.

Popular songs co-occur with everything. Dividing by how common x is (**lift**) corrects that.

## Implicit feedback
A play is weak evidence, a finish stronger, a like strong, a skip negative. None is certain: someone
may have left the room.

## Explore and exploit
Only showing what is already liked traps the user. Reserve a slot or two for something new
(**epsilon-greedy** is the simplest form).

## Measuring
Offline: hide the last week of plays and see whether the ranking would have predicted them.
Online: skip rate of recommended plays. With a few users, **A/B tests** have too few samples to be
meaningful; say so instead of reading noise.

## In other systems
| System | Approach, as publicly described |
|---|---|
| **Netflix** | Candidate generation then ranking; many rows, each a different algorithm |
| **YouTube** | Two-stage neural candidate and ranking models (2016 paper) |
| **Amazon** | Item-to-item collaborative filtering: "also bought" |
| **Spotify** | Mixes collaborative filtering with analysis of audio and text |
| **Hacker News, Reddit** | A score with time decay, close in spirit to yours |

## Try it
Give `skip` weight 0 and then 1 on a made-up history, and see how the order changes.

## Questions, with answers
1. *Why keep scoring free of database calls?* It can be tested exactly and replayed on history.
2. *Why decay instead of "last 30 days only"?* No cliff where taste vanishes overnight.
