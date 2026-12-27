---
name: check
description: Use before saying work in Neiro is done, and before any push or pull request. Runs the same checks as CI and reports the real result.
---

# Check

1. Run `bash scripts/check.sh` from the repository root. Docker must be running for integration
   tests and the secret scan.
2. On failure, read the output, fix the cause and run again. Never skip, weaken or delete a test to
   make it pass, and never use `--no-verify`.
3. For behaviour a test cannot cover (screens, audio, a phone), run it and say what you tried.
4. Report plainly: what passed, what failed, what was skipped and why. "Skipped" is not "passed".
