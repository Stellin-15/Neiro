# 13 · Recommendations (planned)

Spec: [07](../specs/07-recommendations.md).

## Approaches
| Approach | Idea | Fit |
|---|---|---|
| Rules | "Liked but not heard in 60 days" | Start here: works with no data |
| **Content-based** | More like what you play (artist, genre) | Works with few users |
| **Collaborative filtering** | People like you also played | Needs many users |
| Embeddings | Compare the sound itself | Needs models and compute |

With a few friends, collaborative filtering has too little to learn from. This is the **cold start**
problem.

## The score
```
score = 0.30 artist + 0.20 genre + 0.20 together + 0.10 fresh - 0.15 recent - 0.25 skip
```
Each feature is scaled to 0..1 so the weights mean something.

- **Decay:** a play's weight halves every 30 days: `weight = 0.5 ^ (age_days / 30)`.
- **Skip with smoothing:** `skips / (plays + 3)`. One skip out of one play should not mean 100%.
- **Variety:** at most 3 per artist, or one favourite fills the page.
- **Reason:** keep the largest positive part, to show "because you played ...".

## As pure functions
```
score(features, weights) -> number, reason
```
No database, no clock inside: pass `now` in. Then tests give exact inputs and expect exact outputs.

## Batch, not live
A nightly job computes and stores results; the home page just reads them. Alternative: compute per
request, always fresh and much more costly.

## Knowing whether it works
Compare skip rate and likes of recommended plays against other plays. Without a measure, changing
weights is guessing. Careful: you only learn about what you showed (**feedback loop**).

## Check yourself
1. What should a brand new user see?
2. Which weight would you change if suggestions felt repetitive?

**Go deeper:** [recommendations, in depth](deep/13-recommendations.md)
