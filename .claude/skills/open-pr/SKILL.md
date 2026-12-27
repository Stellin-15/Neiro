---
name: open-pr
description: Use when opening a pull request in Neiro. Sets the branch, title and description format.
---

# Open a pull request

1. Run the `check` skill. Do not open a pull request with failing checks.
2. Check `git status`, `git diff main...HEAD` and the commit list: no secrets, music, dumps,
   personal network names or unrelated changes.
3. Title: Conventional Commit style, under 70 characters, e.g. `feat(auth): add device login`.
4. Body: fill in every part of `.github/pull_request_template.md`. Write "None" rather than
   deleting a part. Only tick boxes that are true.
5. Push the branch and run `gh pr create --base main`.
6. Never merge it. The owner reviews and merges.
