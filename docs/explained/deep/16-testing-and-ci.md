# 16 · Testing and CI, in depth

[Overview](../16-testing-and-ci.md)

## Anatomy of a table test
```go
tests := []struct{ name, password string; want error }{ {...}, {...} }
for _, tc := range tests {
    if err := ValidatePassword(tc.password); !errors.Is(err, tc.want) {
        t.Errorf("%s: got %v, want %v", tc.name, err, tc.want)
    }
}
```
Arrange, act, assert. `Errorf` continues so you see every failing case; `Fatal` stops when the rest
would be meaningless. Add a row for each new edge case.

## Choose cases at the edges
11, 12, 128, 129. Empty. Accented letters. Twice. At the same time. Someone else's. Expired.
Most bugs live at boundaries.

## The test database trick
```go
CREATE DATABASE neiro_test_<random>
run migrations
t.Cleanup: drop it
```
Tests can run in any order, in parallel, and leave nothing behind.

## Fakes, mocks and real things
| Kind | Meaning |
|---|---|
| Fake | a working simple version (a fake yt-dlp script) |
| Stub | returns fixed answers |
| Mock | checks it was called in a certain way |

Heavy mocking tests your guesses about a system, and passes when they are wrong.

## Flaky tests
Causes: real clocks, sleeping, order dependence, shared data, network. A flaky test trains people to
ignore red, which is worse than no test. Inject the clock, as `SessionStore` does.

## What coverage cannot tell you
It shows which lines ran, not whether anything was checked.

## Reading your pipeline
`.github/workflows/ci.yml`: `on` says when; each `job` is a fresh machine; `services` start databases
beside it; `concurrency` cancels superseded runs; `permissions: contents: read` gives the job as
little power as it needs.

## In other systems
- **Google** describes test sizes (small, medium, large) by what resources they may touch.
- **Trunk-based development** merges to main many times a day behind **feature flags**; Meta and
  Google work this way.
- **Canary release:** send 1% of users the new version first.
- **Netflix Chaos Monkey** kills servers on purpose to prove failure is survivable. Your version:
  stop Redis during a test.
- **Fuzzing** (built into Go) throws random input at a function; `decodeHash` is a good target.
- **Knight Capital, 2012:** a deploy that updated only some servers lost hundreds of millions of
  dollars in under an hour. Automate deploys.

## Try it
Break `UseInvite` by removing `used_at IS NULL` (then regenerate) and watch which test catches it.

## Questions, with answers
1. *Why run CI if tests pass locally?* A clean machine has none of your accidental setup.
2. *When is a test not worth writing?* When it only repeats the code, such as testing a getter.
