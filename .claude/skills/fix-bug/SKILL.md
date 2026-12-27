---
name: fix-bug
description: Use when something in Neiro is broken or behaves unlike its spec. Reproduce with a failing test, find the cause, fix it, open a pull request.
---

# Fix a bug

1. **Understand.** What happened, what should happen (cite the spec), how to trigger it. Use logs
   and the `request_id`. Never paste secrets or tokens from logs.
2. **Reproduce** with a test that fails for the reported reason. If it cannot be automated, write
   the manual steps and say why.
3. **Find the cause.** State it in one or two sentences with `file:line`. A symptom is not a cause.
4. **Look for the same mistake** elsewhere.
5. **Plan.** For a small fix, say it in a few lines. For a data, API or security change, write a
   plan as in the `new-feature` skill and get approval.
6. **Fix** on branch `fix/<name>`. Change only what the bug needs. The test now passes.
7. **Check** with the `check` skill. If the spec was wrong or silent, fix the spec.
8. **Pull request** with the `open-pr` skill, stating cause, fix and the test.

If the bug exposed a secret or another user's data, tell the owner first, before anything else.
