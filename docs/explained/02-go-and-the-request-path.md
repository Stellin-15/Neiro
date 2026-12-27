# 2 · Go, startup and the request path (built)

Code: `backend/cmd/api/`, `backend/internal/platform/`.

## Go in one page
| Idea | Meaning |
|---|---|
| package | A folder of files that share names |
| `Name` and `name` | A capital letter means other packages can use it |
| `internal/` | Go forbids code outside this module from importing it |
| `value, err := f()` | Errors are ordinary return values; check each one |
| `fmt.Errorf("x: %w", err)` | Adds context and keeps the original, so `errors.Is` still works |
| `struct` | A record with named fields; methods can be attached |
| pointer `*T` | A reference; used to share and change one value |
| `defer f()` | Run `f` when the function returns, however it returns |
| `context.Context` | Carries cancellation, deadlines and request values |
| goroutine `go f()` | Runs `f` at the same time; very cheap |
| channel | A pipe for goroutines to send values and wait |

**Why errors as values, not exceptions:** every failure is visible where it can happen. The cost
is more lines.

## Starting up (`main.go`)
```
main:  run(); if it returns an error, log it and exit 1
run:
  read settings; stop now if one is missing or wrong
  create the JSON logger
  make a context that is cancelled on Ctrl+C or "docker stop"
  create the Postgres pool (does not connect yet)
  if the argument is "migrate": update the database and exit
  create the two Redis clients
  start the HTTP server in a goroutine
  wait for: the server failing, or the stop signal
  on stop: refuse new requests, give running ones 30 seconds, then close pools
```
- `main` only calls `run` because `os.Exit` skips `defer`, which would leave connections unclosed.
- **Dependency injection:** `run` creates things and passes them down. Nothing reaches for a global,
  so a test can pass in a fake or a test server. Alternative: global variables, which are shorter
  and make tests interfere with each other.
- **Graceful shutdown:** a deploy should not cut a user off mid-request.
- **Fail fast:** a bad setting stops startup, not the first user who needs it.

## Settings (`config`)
`Load` takes a function like `os.Getenv`, so tests pass a map. Settings come from **environment
variables** (the "12-factor" habit): the same program runs anywhere, and secrets stay out of git.
Alternative: a config file, which is better for large nested settings.

## The path of a request
```
request
 -> logging.Requests     give it an id, start a timer
   -> recoverPanic       catch crashes
     -> chi router       which handler matches method and path?
       -> handler        do the work, write a response
 <- logging.Requests     write one log line: route, status, time, user
```
**Middleware** is a function that wraps a handler: it takes the next step and returns a new one that
does something before and after. Order matters. Logging is outermost so it also records crashes.

| Detail | Why |
|---|---|
| The server makes the request id | A client-chosen id could forge or confuse logs |
| The route pattern is logged, not the path | Paths and queries can contain tokens |
| `Info` is stored as a pointer | Login runs inside the logger and fills in `user_id` for it |
| `ReadHeaderTimeout` set | Stops clients that send a request painfully slowly to hold connections |
| No `WriteTimeout` | It would cut off long songs |

## One error shape (`httpx`)
`{"error": {"code", "message", "request_id"}}`. Clients branch on `code` (stable), show `message`,
and you find the log line by `request_id`. Internal errors are logged, never sent.

`DecodeJSON` refuses bodies over 1 MiB, unknown fields and a wrong content type. Requiring JSON
also blocks a plain HTML form on another site.

## Health
- `/healthz`: is the process alive? If not, restart it.
- `/readyz`: can it do its job? Checks Postgres and the durable Redis. The cache is **optional**.

They differ because restarting a healthy program will not fix a broken database.

## Check yourself
1. Why does `recoverPanic` sit inside the logger?
2. What would go wrong if `/healthz` checked the database?

**Go deeper:** [go and the request path, in depth](deep/02-go-and-the-request-path.md)
