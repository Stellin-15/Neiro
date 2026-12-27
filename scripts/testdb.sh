#!/usr/bin/env bash
# Throwaway Postgres and Redis for tests, without Docker. Uses the programs
# installed on this machine and listens on 127.0.0.1 only.
#   eval "$(bash scripts/testdb.sh start)"     then: bash scripts/check.sh
#   bash scripts/testdb.sh stop
set -euo pipefail

PG_BIN=${PG_BIN:-"/c/Program Files/PostgreSQL/18/bin"}
REDIS_DIR=${REDIS_DIR:-"/c/Program Files/Redis"}
PG_PORT=55432
REDIS_PORT=56379
data="${TMPDIR:-/tmp}/neiro-testdb"

case "${1:-}" in
  start)
    [ -d "$data/pg" ] || "$PG_BIN/initdb" -D "$data/pg" -U postgres -A trust -E UTF8 >/dev/null
    "$PG_BIN/pg_ctl" -D "$data/pg" status >/dev/null 2>&1 ||
      "$PG_BIN/pg_ctl" -D "$data/pg" -o "-p $PG_PORT -c listen_addresses=127.0.0.1" \
        -l "$data/pg.log" -w start </dev/null >/dev/null 2>&1
    # An "if", not "||": backgrounding a "||" list keeps this script's output open,
    # and the eval that reads it would wait for ever.
    if ! "$REDIS_DIR/redis-cli" -p $REDIS_PORT ping >/dev/null 2>&1; then
      "$REDIS_DIR/redis-server" --port $REDIS_PORT --bind 127.0.0.1 --save "" </dev/null >/dev/null 2>&1 &
    fi
    echo "export NEIRO_TEST_DATABASE_URL='postgres://postgres@127.0.0.1:$PG_PORT/postgres?sslmode=disable'"
    echo "export NEIRO_TEST_REDIS_URL='redis://127.0.0.1:$REDIS_PORT/0'"
    ;;
  stop)
    "$PG_BIN/pg_ctl" -D "$data/pg" -w stop >/dev/null || echo "Postgres was not running"
    "$REDIS_DIR/redis-cli" -p $REDIS_PORT shutdown nosave >/dev/null 2>&1 || true
    ;;
  *)
    echo "usage: testdb.sh start|stop" >&2
    exit 2
    ;;
esac
