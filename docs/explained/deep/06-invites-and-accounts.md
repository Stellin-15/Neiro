# 6 · Invites and accounts, in depth

[Overview](../06-invites-and-accounts.md) · Go below is a sketch.

## Every account flow is a state machine
```
invite:  open -> used
              -> revoked
              -> expired   (not stored: it is just time passing)
user:    active <-> disabled
reset:   open -> used | expired
```
Draw this first. Each arrow is one guarded statement, and every missing arrow is a rule.

## Accept, with a transaction
```go
tx, err := pool.Begin(ctx)
defer tx.Rollback(ctx)                    // does nothing after a commit
q := queries.WithTx(tx)

invite, err := q.UseInvite(ctx, HashToken(token))
if errors.Is(err, pgx.ErrNoRows) { return ErrLinkInvalid }
user, err := q.CreateUser(ctx, invite.Email, name, hash, "member")
if isUniqueViolation(err) { return ErrAlreadyRegistered }
return tx.Commit(ctx)
```
Hash the password **before** `Begin`: argon2 is slow, and a transaction should not stay open while
you compute.

After commit, creating the session may fail. That is acceptable: the account exists, and they log
in. Ask of every multi-step flow: "if it stops here, what is left?"

## Walking the failures
| What happens | Result |
|---|---|
| Link opened twice at once | One commits; the other gets 0 rows |
| Email already has an account | Unique index refuses; the invite stays unused |
| Server dies before commit | Nothing happened |
| Reply lost after commit | "Link already used"; they can log in |

## Why the link carries the token after `#`
`https://host/invite#abc` requests only `/invite`. The fragment never reaches server logs, proxies
or a `Referer` header. The page reads it with `location.hash` and sends it in a POST body.

## Rate limiting in detail
```go
n, _ := rdb.Incr(ctx, key).Result()
if n == 1 { rdb.Expire(ctx, key, time.Minute) }
if n > 5 { return false }
```
There is a gap: if the program dies between `INCR` and `EXPIRE`, the key never expires and that
person is locked out. Fix with one transaction or a small **Lua script**, which Redis runs
atomically. This is check-then-act again.

The fixed window edge: 5 requests at 0:59 and 5 at 1:01 gives 10 in two seconds. A **token bucket**
holds up to N tokens, refills at a steady rate, and each request takes one.

A limit keyed only on email lets anyone lock a friend out by failing on purpose. Combine email and
address, and prefer slowing down over hard locking.

## In other systems
- **Slack** and **Discord** invite links are often multi-use with a count and expiry. Neiro's are
  single use and tied to one email, which is stricter.
- **"If an account exists, we sent a link"** on reset pages avoids revealing who is registered.
- **GitHub** asks for your password again before dangerous actions (**sudo mode**). Worth copying
  for disabling a user.
- **API gateways** (Kong, Cloudflare, AWS API Gateway) offer token bucket limits at the edge, before
  requests reach your code.
- **Soft delete** is everywhere (bin folders, account deactivation). Privacy law may require real
  deletion on request, which soft delete alone does not satisfy.

## Try it
Write the accept flow without a transaction, then make `CreateUser` fail, and see the burnt invite.

## Questions, with answers
1. *Why is expiry not a stored state?* It would need a job to flip it; comparing with `now()` is
   always right.
2. *Why end sessions on password reset?* The reset may be because someone else is signed in.
