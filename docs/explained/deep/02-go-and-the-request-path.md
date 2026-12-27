# 2 · Go, startup and the request path, in depth

[Overview](../02-go-and-the-request-path.md) · Code: `backend/cmd/api/`, `backend/internal/platform/`

## Errors, properly
```go
if _, err := rand.Read(salt); err != nil {
    return "", fmt.Errorf("make salt: %w", err)
}
```
Read a wrapped error from the outside in: `log in: save session: dial tcp: connection refused`.
Three tools:
- `%w` keeps the original inside the new one.
- `errors.Is(err, ErrBadHash)` asks "is this, anywhere inside, that value?" (a **sentinel** error).
- `errors.As(err, &pgErr)` asks "is there an error of this type inside, and give it to me".

The rule that keeps logs readable: **handle or return, not both**. If every level logs and returns,
one failure appears five times.

## Interfaces are satisfied silently
A type implements an interface by having its methods; it never says so. So the *caller* can define
the small interface it needs, after the fact. `http.Handler` is one method:
```go
type Handler interface { ServeHTTP(http.ResponseWriter, *http.Request) }
```
Every router, middleware and handler in Go fits through that one hole, which is why `chi` composes
with the standard library.

## Middleware, taken apart
```go
func recoverPanic(logger) func(http.Handler) http.Handler {   // configure
    return func(next http.Handler) http.Handler {             // wrap
        return http.HandlerFunc(func(w, r) {                  // handle one request
            defer func() { if v := recover(); v != nil { ... 500 ... } }()
            next.ServeHTTP(w, r)
        })
    }
}
```
`r.Use(A, B)` builds `A(B(handler))`: A runs first on the way in and last on the way out, like
layers of an onion. A panic in the handler unwinds to B's `defer`; B writes 500; A still logs it
with status 500. Swap them and the panic would skip A's logging line.

One subtlety in the code: `http.ErrAbortHandler` is re-panicked, because `net/http` uses it on
purpose to abort a response.

A limit to know: if a handler already sent headers and part of a body, then panics, the status
cannot be changed. The client sees a cut-off response.

## Context
A `context.Context` travels down the call chain:
```
server creates it for the request
  -> handler passes it to the query
       -> if the client disconnects, the context is cancelled
            -> the query is abandoned
```
Rules: pass it as the first argument, do not store it in a struct, always `defer cancel()` when you
make one with a timeout. Values in it are for request-scoped facts (ids, the user), not for passing
ordinary parameters. The private type `contextKey struct{}` stops another package colliding with or
reading your key.

## Why `Info` is a pointer
Context values flow **down** only. The logger wraps login, so it cannot see a value login adds
later. Instead the logger puts a pointer in the context; login writes through it; the logger reads
the same memory afterwards.

## Concurrency
`net/http` runs each request on its own goroutine. A goroutine starts with a few kilobytes of stack,
so tens of thousands are normal. Anything shared between them needs care: the pool and Redis client
are built to be shared; a plain `map` is not. `go test -race` finds mistakes.

In `main`:
```go
failed := make(chan error, 1)
go func() { failed <- server.ListenAndServe() }()
select {
case err := <-failed:   // could not serve (port taken)
case <-ctx.Done():      // asked to stop
}
```
`select` waits for whichever happens first. The channel holds 1, so the goroutine never blocks for
ever if nobody is listening.

## Shutdown in detail
`Shutdown` closes the listener, lets active requests finish, and gives up after 30 seconds. Docker
sends `SIGTERM`, waits (10 seconds by default), then `SIGKILL`. So to really get 30 seconds, Compose
needs `stop_grace_period`. That is a real gap to fix when streaming arrives.

## Health checks in other words
- Liveness: "restart me if this fails."
- Readiness: "do not send me traffic if this fails."

Mixing them causes a classic outage: the database slows, every copy fails liveness, the orchestrator
restarts them all, and the restarts hammer the database harder.

## In other systems
| Idea | Elsewhere |
|---|---|
| Middleware | Express (`app.use`), Django middleware, ASP.NET pipeline, Envoy filters |
| Context cancellation | gRPC deadlines pass the remaining time to the next service; JavaScript's `AbortController` |
| Request id | `X-Request-Id` headers; grown up, it is distributed tracing (W3C `traceparent`) |
| Error codes beside messages | Stripe's API returns a stable `code` so clients never parse prose |
| Errors as values | Rust's `Result` forces handling; Java and Python use exceptions |

## Try it
Add `panic("boom")` to the health handler, run, call it, and find the log line. Then swap the two
middlewares and compare. Put it back.

## Questions, with answers
1. *Why does `run` return an error instead of calling `os.Exit`?* `os.Exit` skips deferred cleanup.
2. *Why is there no `WriteTimeout`?* It bounds the whole response, so a long song would be cut.
