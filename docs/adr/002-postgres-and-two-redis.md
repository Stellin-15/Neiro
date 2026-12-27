# 002 · PostgreSQL plus two Redis instances

Status: accepted (2026-12-27)

## Context
We need durable data, a cache, sessions and a job queue.

## Options
One Redis for everything; two Redis; another queue system.

## Decision
PostgreSQL is the source of truth. redis-cache may evict; redis-durable may not.

## Consequences
A full cache can never drop a job or session. One more container to run.
