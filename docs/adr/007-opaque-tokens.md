# 007 · Opaque tokens, not JWT

Status: accepted (2026-12-27)

## Context
Sessions and phones must be revocable at once.

## Options
Signed JWTs; random tokens looked up on the server.

## Decision
Random tokens, stored hashed; cookies on web, bearer on phone.

## Consequences
Revocation is immediate at the cost of a lookup per request.
