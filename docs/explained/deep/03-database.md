# 3 · The database, in depth

[Overview](../03-database.md) · Code: `backend/migrations/`, `backend/queries/`

## Reading a table definition
```sql
CREATE TABLE users (
    id    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL,
    role  text NOT NULL CHECK (role IN ('owner','member')),
    ...
);
CREATE UNIQUE INDEX users_email_key ON users (lower(email));
```
The index is on an **expression**, so `A@x.com` and `a@x.com` collide, and lookups must also say
`lower(email)` to use it.

**Why UUIDs.** An id can be made anywhere (even on a phone) without asking the database, and cannot
be guessed by counting. The cost: 16 bytes, and random values scatter inserts across the index.
Alternatives: serial integers (compact, leak how many users you have), UUIDv7 and ULID
(time-ordered, kinder to indexes).

## What happens inside an index
A **B-tree** is a shallow, sorted tree. A million rows need only about three or four page reads.
A composite index `(user_id, started_at DESC)` is sorted by user, then time, like a phone book by
surname then first name. It helps `WHERE user_id = ?` and `user_id = ? ORDER BY started_at`, but not
`WHERE started_at = ?` alone. This is the **leftmost prefix** rule.

`EXPLAIN ANALYZE` shows the plan. `Seq Scan` means reading everything, which is *correct* for tiny
tables. Judge with realistic amounts of data.

## Transactions and isolation
Postgres keeps several versions of a row (**MVCC**), so readers do not block writers. At the default
level, **Read Committed**, each statement sees what was committed when it began.

Two people accept one invite:
```
A: UPDATE invites SET used_at=now() WHERE ... used_at IS NULL   -> locks the row
B: the same statement                                           -> waits for A
A: COMMIT
B: re-checks the WHERE on the new version: used_at is set       -> 0 rows
```
Now the wrong way:
```
A: SELECT ... used_at IS NULL    -> open
B: SELECT ... used_at IS NULL    -> open
A: UPDATE, create account
B: UPDATE, create account        -> one invite, two accounts
```
This is **check-then-act**. Cures: one conditional statement (used here), `SELECT ... FOR UPDATE`,
a unique constraint, or `SERIALIZABLE` isolation with retries.

## The pool under load
10 connections, each query 5 ms: up to about 2,000 queries a second. Make one query hold a
connection for 3 minutes (a stream) and ten listeners use them all; request eleven waits although
the database is idle. More connections is not the cure: each is a Postgres process using memory.

Connecting is **lazy** here: `NewPool` succeeds with the database down, `/readyz` reports it, and it
recovers by itself.

## Migrations as history
```
00001 accounts  -> 00002 library -> 00003 play events
goose_db_version remembers which have run
```
On a live system, changing a schema safely is **expand and contract**: add the new column, write
both, copy old data, switch reads, and only then drop the old. Never rename in one step while the old
program is still running. Also beware: some changes lock a large table; `CREATE INDEX CONCURRENTLY`
avoids blocking writes.

## sqlc in practice
`queries/devices.sql`:
```sql
-- name: RevokeDeviceToken :execrows
UPDATE device_tokens SET revoked_at = now()
WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL;
```
Two lessons in three lines. `user_id = $2` makes revoking someone else's device impossible, at the
query itself. `:execrows` returns how many changed, so 0 becomes a 404.

`GetDeviceUser` joins to `users` and filters `disabled_at IS NULL`, so "is this token valid?" and
"is the person still allowed?" are one question that cannot be half-asked.

## In other systems
- **Instagram** builds ids that carry time and shard number, so ids sort by creation.
- **GitHub** and **Shopify** run very large relational databases and wrote tools (`gh-ost`, online
  schema change tools) because altering huge tables is hard.
- **Banks** use double-entry rows that are only added, never edited: history as the source of truth.
  `play_events` follows that idea, and counts are derived.
- **Amazon DynamoDB** and **Cassandra** design tables around queries and drop joins to spread across
  machines. Postgres keeps joins and asks you to scale up first.

## Try it
With the test database running, connect with `psql`, run the migrations, and try to insert two
users whose emails differ only in capitals. Then `EXPLAIN ANALYZE` a lookup by email.

## Questions, with answers
1. *Why `ON DELETE RESTRICT` on `tracks.added_by`?* Deleting a user must not silently delete or
   orphan music. Users are disabled instead.
2. *Why store times as `timestamptz`?* It is an exact instant. A time without zone is ambiguous.
