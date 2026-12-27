# 1 · The big picture, in depth

[Overview](../01-big-picture.md)

## Following one request through every layer
You type a password and press Login. Here is everything that happens.

### 1. A name becomes an address (DNS)
The browser has `neiro-host.example.ts.net` and needs a number. Tailscale's **MagicDNS** answers
with a `100.x.y.z` address that only your tailnet can reach. On the public web the same step asks
a chain of servers: root, then `.net`, then the domain's own name server, with answers cached for
their **TTL**.

### 2. A private path (WireGuard)
Tailscale builds an encrypted **WireGuard** tunnel between the two devices. Both usually sit behind
home routers that refuse incoming connections, so they use **NAT traversal**: each learns how it
looks from outside, and both send packets at once so each router believes the other was invited.
If that fails, traffic goes through a relay (**DERP**), still encrypted, only slower.

### 3. A reliable stream (TCP)
TCP's three-step handshake (SYN, SYN-ACK, ACK) sets up an ordered, retransmitted stream.

### 4. Encryption and identity (TLS)
The server presents a certificate proving it owns the name; both agree keys. TLS gives secrecy,
integrity and identity. `tailscale serve` does this, using certificates from Let's Encrypt.
One consequence: public certificates are recorded in **certificate transparency logs**, so the
machine's name becomes publicly visible even though nobody can connect to it.

### 5. The request (HTTP)
```
POST /api/v1/auth/login HTTP/1.1
Host: neiro-host.example.ts.net
Content-Type: application/json
Origin: https://neiro-host.example.ts.net

{"email":"a@example.com","password":"..."}
```
A method, a path, headers and a body. The reply has a status, headers and a body.

### 6. Reverse proxy
Caddy receives it and decides: paths under `/api` go to the Go program, everything else is a file
of the web app. A **reverse proxy** stands in front of servers; a forward proxy stands in front of
clients.

### 7. The program, then the data
Go accepts the connection, starts a goroutine for it, runs middleware, then the handler, which
talks to Postgres and Redis over their own connections.

## Methods have promises
| Method | Meaning | Safe (changes nothing) | Idempotent (repeat = once) |
|---|---|---|---|
| GET | read | yes | yes |
| POST | create or act | no | no |
| PUT | set to this value | no | yes |
| PATCH | change part | no | not necessarily |
| DELETE | remove | no | yes |

Caches, proxies and retry logic rely on these. A `GET` that deletes something is a bug waiting for
a browser to prefetch it.

## Monolith, microservices and the middle
A call inside one program takes nanoseconds and cannot half-fail. A call between services takes
milliseconds and can time out, succeed without you hearing, or meet a different version. You buy
independent deployment and scaling with all of that.

The middle road is a **modular monolith**: one program, strict package boundaries. Neiro is one.
Splitting `download` into its own service later is easy if nothing reaches into its insides.

## In other systems
- **Stack Overflow** served a very large site for years from a monolith on a small number of
  servers. **Shopify** describes its core as a modular monolith.
- **Netflix** went to hundreds of services, driven by many teams needing to ship independently,
  and built a great deal of tooling to survive it.
- **Spotify** has the same split as Neiro at a vastly larger scale: services that answer questions,
  and a separate delivery path (CDNs) for the audio bytes.
- **Self-hosted relatives:** Navidrome (a music server in Go) and Jellyfin (media server) are worth
  reading after you finish. Compare how they scan a library with how Neiro accepts uploads.

## Try it
Open the browser's developer tools on any site, Network tab, and find the method, status, headers
and timing of one request. "Waiting" is the server thinking; "content download" is bandwidth.

## Questions, with answers
1. *Why can a friend not reach Neiro without Tailscale?* The name resolves to a private address and
   no router port is open.
2. *Why is a timeout harder than an error?* An error says it failed. A timeout says nothing: the
   work may have happened. That is why idempotency matters.
