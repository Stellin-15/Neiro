# 4 · Passwords and tokens (built)

Code: `backend/internal/auth/password.go`, `token.go`; tests in `auth/tests/`.

## The problem
To check a password later you must store something. Assume one day someone steals the database.

| Stored | If stolen |
|---|---|
| The password | Everyone's password, often reused elsewhere |
| Encrypted password | Whoever gets the key reads them all |
| Fast hash (SHA-256) | Billions of guesses a second |
| **Slow, salted hash (argon2id)** | Each guess is expensive, one account at a time |

- A **hash** is one-way: you cannot get the input back. To check, hash again and compare.
- A **salt** is random data stored beside the hash. Two users with the same password get different
  hashes, and precomputed tables are useless.
- **Memory-hard:** argon2id needs 19 MiB per guess, which graphics cards cannot do cheaply in bulk.

Alternatives: **bcrypt** (old and solid, little memory cost, ignores input past 72 bytes),
**scrypt** (memory-hard, older), **PBKDF2** (where certification demands it).

## The stored string
```
$argon2id$v=19$m=19456,t=2,p=1$<salt>$<key>
 algorithm  version  memory, passes, threads
```
It carries its own settings, so you can raise them later and old passwords still verify.

## `ValidatePassword`
```
count characters (not bytes)
fewer than 12 or more than 128 -> ErrPasswordLength
```
Why no "must contain a symbol" rules: they produce `Password1!`. Length helps far more. Why a
maximum: unlimited input is free work for an attacker. Why characters: "é" is two bytes.

## `HashPassword`
```
validate (so no caller can store a weak password)
salt = 16 random bytes from crypto/rand
key  = argon2id(password, salt, settings)
return the formatted string
```
`crypto/rand` comes from the operating system and cannot be predicted. `math/rand` can: never use
it for secrets.

## `VerifyPassword`
```
decode the stored string; anything odd -> ErrBadHash
key = argon2id(typed password, same salt, same settings)
return whether the two keys match, compared in constant time
```
| Design point | Lesson |
|---|---|
| Wrong password returns `false, nil` | Expected outcomes are not errors; `ErrBadHash` means something is broken |
| Settings have limits | Data from your own database can be damaged; `t=0` would crash argon2 |
| Empty key refused | Comparing two empty values would "match" |
| `subtle.ConstantTimeCompare` | A normal comparison stops at the first difference, leaking timing |
| Exact spelling required | `Sscanf` ignores trailing text, so re-format and compare |
| Login does not validate length | Tightening rules later must not lock people out |

## Tokens
A token proves "I logged in earlier" (also used for invites and resets).
```
NewToken:  32 random bytes -> base64url text -> return (text, SHA-256 of text)
HashToken: SHA-256 of text
```
The client keeps the text; the server keeps only the hash, so a stolen database cannot be replayed.

**Why a fast, unsalted hash here:** a token is 256 random bits, so guessing is hopeless, and we
must find the row by hash on every request. A salt would make lookup impossible.

## Not handled here
A limit on simultaneous hashing (100 logins would need 1.9 GB): it belongs in login, chapter 5.

## Check yourself
1. Why can two people with the same password not be spotted in the database?
2. What would you change to make hashing twice as slow, and do old users still log in?

**Go deeper:** [passwords and tokens, in depth](deep/04-passwords-and-tokens.md)
