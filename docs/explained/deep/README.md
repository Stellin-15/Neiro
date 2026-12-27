# Deep dives

Each follows the logic step by step, walks through failures, compares other systems, and ends with
something to try. Read the [overview](../README.md) chapter first.

Code marked as a sketch shows the idea; the real code may differ when built.

1. [The big picture](01-big-picture.md): DNS, WireGuard, TCP, TLS, HTTP
2. [Go and the request path](02-go-and-the-request-path.md): errors, interfaces, context, goroutines
3. [Database](03-database.md): indexes, isolation, races, pools
4. [Passwords and tokens](04-passwords-and-tokens.md): line by line
5. [Login and sessions](05-login-and-sessions.md): cookies, CSRF, XSS, permission models
6. [Invites and accounts](06-invites-and-accounts.md): state machines, rate limits
7. [Uploads and storage](07-uploads-and-storage.md): streams, atomic steps, lost updates
8. [Downloads and queues](08-downloads-and-queues.md): delivery guarantees, backoff, outbox
9. [Library, search, playlists](09-library-search-playlists.md): pagination, search, ordering
10. [Streaming and playback](10-streaming-and-playback.md): ranges, state machines, idempotency
11. [Web app](11-web-app.md): React and server state
12. [Phone and offline](12-phone-and-offline.md): sync and conflicts
13. [Recommendations](13-recommendations.md): a worked score
14. [Caching](14-caching.md): maths, races, headers
15. [Security](15-security.md): threat modelling and real incidents
16. [Testing and CI](16-testing-and-ci.md)
17. [Operations](17-operations.md): containers, observability, recovery, Kubernetes
18. [Scaling](18-scaling.md): estimates, queues, cascading failure
