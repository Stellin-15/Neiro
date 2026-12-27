# 4 · Passwords and tokens, line by line

[Overview](../04-passwords-and-tokens.md) · Code: `backend/internal/auth/password.go`, `token.go`

## The constants and errors
```go
const ( MinPasswordLength = 12; MaxPasswordLength = 128 )
var ( ErrPasswordLength = errors.New(...); ErrBadHash = errors.New(...) )
```
Exported errors are part of the package's contract: a handler can turn `ErrPasswordLength` into a
400 and `ErrBadHash` into a logged 500.

## Parameters as a type
```go
type argonParams struct { memory uint32; time uint32; threads uint8 }
var currentParams = argonParams{memory: 19 * 1024, time: 2, threads: 1}
```
`memory` is in KiB, so `19 * 1024` is 19 MiB. Grouping them means they travel together: written
into the hash, read back, passed to argon2.

## HashPassword
```go
if err := ValidatePassword(password); err != nil { return "", err }
salt := make([]byte, saltLength)              // 16 zero bytes
if _, err := rand.Read(salt); err != nil {…}  // now random
key := deriveKey(password, salt, currentParams, keyLength)
return encodeHash(currentParams, salt, key), nil
```
Example output (made up):
```
$argon2id$v=19$m=19456,t=2,p=1$Qm9iU2FsdFNhbHQxMg$h3k0...43 characters
```
Base64 turns bytes into text: 16 bytes become 22 characters, 32 become 43.

## VerifyPassword
```go
params, salt, want, err := decodeHash(encoded)
got := deriveKey(password, salt, params, uint32(len(want)))
return subtle.ConstantTimeCompare(got, want) == 1, nil
```
It does not use `currentParams`. That one detail is what lets you raise the settings later.

## decodeHash: parsing something you do not trust
```
split on "$"             -> 6 parts, the first empty
algorithm is argon2id
version matches
read m, t, p; then re-print them and require an exact match
bounds: 1<=t<=10, 1<=p<=8, 8p<=m<=256 MiB
salt 8..64 bytes, key 16..64 bytes, strict base64
```
| Attack or accident | Without the check |
|---|---|
| `m=4000000000` | Tries to allocate about 4 TB |
| `t=0` | argon2 panics |
| empty key | Both sides empty: "match" for any password |
| `p=1junk` | Silently accepted |

The principle is **parse, don't just split**: turn outside data into a checked type at the edge,
and the rest of the code can trust it.

## Why constant time
`==` on secrets stops at the first differing byte. Over many tries, response time hints how many
leading bytes were right. It is hard to exploit over a network and free to prevent.

## Raising the cost later (not built)
```
after a successful login:
    if stored params are weaker than currentParams:
        save HashPassword(password)
```
Login is the only moment the server has the password, so upgrades happen gradually.

## A further layer (not built)
A **pepper** is a secret key, kept outside the database, mixed into every hash. A stolen database
alone is then useless. Cost: lose the key and every password is lost.

## Tokens
```go
raw := make([]byte, 32); rand.Read(raw)
token = base64.RawURLEncoding.EncodeToString(raw)   // 43 characters
return token, HashToken(token), nil
```
32 random bytes is 2^256 possibilities. At a trillion guesses a second you would not find one in
the life of the universe. `RawURL` avoids `+`, `/` and `=`, which need escaping in links.

## In other systems
| System | What it shows |
|---|---|
| **LinkedIn, 2012** | Unsalted SHA-1 hashes leaked and were cracked in bulk |
| **Adobe, 2013** | Passwords *encrypted* rather than hashed, with hints: patterns exposed many |
| **Dropbox** (described 2016) | Layered hashing with a secret key kept apart, a pepper in effect |
| **GitHub tokens** | Prefixes such as `ghp_` let scanners spot leaked tokens in code |
| **Django** | Stores `algorithm$iterations$salt$hash`, and upgrades on login |
| **Password managers** | The same slow-hash idea turns your master password into a key |

An idea worth borrowing later: prefix Neiro tokens (for example `neiro_`), so gitleaks can catch one.

## Try it
Change `time` to 6 and run the tests with `-v`; watch the timing. Then check that a hash made
before the change still verifies. Delete the empty-key check and see which test fails.

## Questions, with answers
1. *Is the salt secret?* No. It only has to be unique.
2. *Why is SHA-256 fine for tokens and wrong for passwords?* Tokens cannot be guessed; passwords can.
