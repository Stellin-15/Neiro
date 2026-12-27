#!/usr/bin/env bash
# The checks run by CI, the pre-push hook and you. Parts that do not exist yet are skipped.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

GITLEAKS_VERSION=v8.30.1
skipped=()

step() { printf '\n== %s ==\n' "$1"; }

missing() {
  if [ "${CI:-}" = "true" ]; then
    echo "error: $1 is required in CI" >&2
    exit 1
  fi
  echo "warning: skipping, $1 is not available"
  skipped+=("$1")
}

python=""
for candidate in python3 python; do
  if "$candidate" -c "" >/dev/null 2>&1; then python=$candidate; break; fi
done

step "docs"
if [ -n "$python" ]; then
  "$python" -B -m unittest discover -s scripts -p 'test_*.py'
  "$python" -B scripts/check_docs.py
else
  missing python
fi

step "secret scan (committed history)"
if command -v gitleaks >/dev/null 2>&1; then
  gitleaks git --redact --no-banner .
elif docker info >/dev/null 2>&1; then
  root=$(pwd -W 2>/dev/null || pwd)
  MSYS_NO_PATHCONV=1 docker run --rm -v "$root:/repo:ro" \
    "ghcr.io/gitleaks/gitleaks:$GITLEAKS_VERSION" git --redact --no-banner /repo
else
  missing "gitleaks or a running Docker"
fi

if [ -f backend/go.mod ]; then
  step "backend"
  [ -n "${NEIRO_TEST_DATABASE_URL:-}" ] || missing "test database (scripts/testdb.sh)"
  [ -n "${NEIRO_TEST_REDIS_URL:-}" ] || missing "test Redis (scripts/testdb.sh)"
  (
    cd backend
    unformatted=$(gofmt -l .)
    if [ -n "$unformatted" ]; then echo "not gofmt'ed:"; echo "$unformatted"; exit 1; fi
    go vet ./...
    go test ./...
    go build ./...
  )
  if command -v sqlc >/dev/null 2>&1; then
    (cd backend && sqlc diff) # generated code must match the SQL
  else
    missing sqlc
  fi
  if command -v golangci-lint >/dev/null 2>&1; then
    (cd backend && golangci-lint run)
  else
    missing golangci-lint
  fi
fi

for app in web mobile; do
  if [ -f "$app/package.json" ]; then
    step "$app"
    (
      cd "$app"
      [ -d node_modules ] && [ "${CI:-}" != "true" ] || npm ci
      npm run lint --if-present
      npm test --if-present
      npm run build --if-present
    )
  fi
done

if [ ${#skipped[@]} -gt 0 ]; then
  printf '\nPassed, but SKIPPED: %s\n' "${skipped[*]}"
else
  printf '\nAll checks passed.\n'
fi
