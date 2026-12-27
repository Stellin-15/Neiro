# 16 · Testing and CI (built)

## Why test
To change code later without fear. A test states a behaviour that must stay true.

## Kinds
| Kind | Checks | Speed | Example |
|---|---|---|---|
| Unit | One function | instant | password length rules |
| Integration | Code with real Postgres or Redis | seconds | an invite works once |
| End to end | The whole app as a user | slow | log in and play |
| Load | Behaviour under pressure | minutes | 100 listeners |

Many fast tests, fewer slow ones (the **test pyramid**).

## Habits
- Write the test first and **see it fail**. A test that never failed may test nothing.
- **Table tests:** one loop over many cases, the Go habit.
- Test what should be refused, not only what should work.
- Pass in the clock and the random source when results depend on them.
- Fake what you do not control (YouTube); use the real thing for what you do (the database).

## Isolation
Each database test creates and drops its own database. Redis tests use random keys. Without the
test server variables these are **skipped** locally; in CI that is a failure.

## The one command
`bash scripts/check.sh`: docs links, secret scan, format, vet, tests, build, and, where installed,
generated-code and lint checks. A skipped check is printed; it is not a pass.

## CI
Every pull request runs on a clean GitHub machine, so "works on my PC" is caught.
```
check job: start Postgres and Redis, run check.sh
image job: build, start all containers, ask /readyz, scan the image
```
**Continuous integration** merges small changes often, each verified. **Continuous delivery** (stage
7) also ships them.

## Git flow
Branch, small commits, pull request, checks, review, merge. A small pull request gets a real
review; a large one gets a glance.

## Check yourself
1. Why would a fake database let a duplicate-email bug through?

**Go deeper:** [testing and ci, in depth](deep/16-testing-and-ci.md)
