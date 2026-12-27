---
name: new-feature
description: Use when building a new feature or a spec task in Neiro. Read the specs, write a plan, review it, get approval, then build with tests.
---

# New feature

Do the steps in order. Do not write application code before step 4 is approved.

## 1. Read
- `CLAUDE.md`, then the spec in `docs/specs/` for this feature.
- `docs/architecture.md`, `docs/conventions.md`, `docs/security.md`, `docs/testing.md`.
- The existing code it touches.
- If the spec is missing or unclear, ask, and fix the spec first.
- If the task is marked `[you]`, explain the approach and let the owner write it.

## 2. Plan
Write `docs/design/<spec>-<name>.md`, about one page:
- Goal and what is out of scope
- Approach, the main alternative and why not
- Files to change, API and database changes
- Failure cases and security points from the spec
- Tests, written as a list of behaviours
- Small steps, each of which runs and can be committed

## 3. Review the plan
Check it against the spec and record what changed:
- Is every failure case and test from the spec covered?
- Signed-out and other-user access handled?
- Is a database connection held during slow work?
- Is every step safe to repeat where it needs to be?
- Is anything added that the spec did not ask for?
- Is a current library API or version needed? Check its documentation.

## 4. Approval
Show the owner the plan and wait.

## 5. Build
- Branch `feat/<spec>-<name>` from an up-to-date `main`.
- For each step: write the test, see it fail, write the code, see it pass, commit.
- Update `api/openapi.yaml` before handlers.

## 6. Finish
- Run the `check` skill.
- Review the whole diff (the `code-review` skill).
- Update the spec if behaviour differs, and "Current status" in `CLAUDE.md`.
- Use the `open-pr` skill.
