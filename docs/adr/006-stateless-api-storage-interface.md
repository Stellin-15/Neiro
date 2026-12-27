# 006 · Stateless api and a storage interface

Status: accepted (2026-12-27)

## Context
The system should later scale to 25,000 simulated users.

## Options
Design for one machine only; keep state outside the process from the start.

## Decision
No local state in api; files behind a storage interface.

## Consequences
Small extra effort now; copies and object storage can be added later.
