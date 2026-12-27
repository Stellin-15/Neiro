# 3 · The database (stage 1 built)

Code: `backend/migrations/`, `backend/queries/`, `internal/platform/{postgres,db,dbtest}`.
Columns are listed in [database.md](../database.md).

## Relational modelling
One table per kind of thing; a **foreign key** points from one row to another.
- One to many: a user adds many tracks (`tracks.added_by`).
- Many to many: a track has many artists and an artist many tracks, so there is a middle table,
  `track_artists`.

**Normalisation** means storing each fact once. Rename an artist in one row and every track shows
it. Alternative: copy the name onto each track (denormalise), faster to read and easy to get wrong.
Do it only after measuring.

## Let the database refuse bad data
`UNIQUE`, `CHECK`, `NOT NULL` and foreign keys. Code can have bugs; two requests can race; the
constraint still holds. Example: "one account per email" is a unique index on `lower(email)`.
Checking "does it exist?" first and then inserting is a **race condition**: two requests can both
see "no".

**What happens on delete** is a decision per foreign key: `CASCADE` (a track's likes go with it),
`RESTRICT` (cannot delete a user who added tracks, so users are disabled), `SET NULL` (album
removed, tracks stay).

## Migrations
Numbered SQL files with an `Up` and a `Down`. The database records which have run, so `api migrate`
applies only new ones. Never edit a migration that has shipped; add another.
Alternative: change tables by hand, and soon no two machines match.

## Queries: sqlc
You write SQL; `sqlc` reads it and the schema and generates typed Go functions.
```
-- name: UseInvite :one            =>   func (q *Queries) UseInvite(ctx, hash) (Invite, error)
UPDATE invites SET used_at = now() ...
```
| Option | Trade-off |
|---|---|
| sqlc (chosen) | Real SQL, checked before running; dynamic filters are awkward |
| ORM (GORM, Ent) | Less typing; hides which queries run, and can cause surprises |
| Hand-written `pgx` | Full control; you map every column yourself and typos appear at run time |

Parameters (`$1`) are sent separately from the SQL text, which prevents **SQL injection**.

## One statement instead of check-then-act
```
UPDATE invites SET used_at = now()
WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
RETURNING *
```
The database locks the row, so of two simultaneous attempts exactly one gets a row back.

## Transactions
A group of statements that all happen or none do (**ACID**). Saving a track writes artists, album,
track and links; a failure halfway must leave nothing behind.

## Connection pool
Opening a connection is slow and each costs the server memory, so keep a few open and lend them.
`api` uses 10. If all are busy, requests wait. Therefore **never hold a connection while doing
something slow** such as sending a file. PgBouncer is the next step when many copies of `api` exist.

## Indexes
Without one, finding rows means reading the whole table. An index is a sorted structure that jumps
there. It speeds reads, and costs space and slower writes. Add them for queries you really have,
and check with `EXPLAIN ANALYZE`, which shows what Postgres actually did.

## Testing against a real database
`dbtest` creates a fresh database per test and drops it after. A fake would not enforce your
constraints, which are exactly what you want to test.

## Check yourself
1. Why is `play_events.id` made by the client? (See chapter 10.)
2. What breaks if `UseInvite` were a `SELECT` followed by an `UPDATE`?

**Go deeper:** [database, in depth](deep/03-database.md)
