# 005 · asynq for jobs

Status: accepted (2026-12-27)

## Context
Downloads are slow and fail often.

## Options
asynq; a Postgres queue; Temporal.

## Decision
asynq, with database rows as the record and a reconcile job.

## Consequences
Simple to run. Lost jobs are re-added. Temporal may be tried later.
