# 12 · Phone and offline, in depth

[Overview](../12-phone-and-offline.md) · Code below is a sketch.

## Offline changes the design
Online, the server is asked everything. Offline first, the **local database** is what screens read,
and a sync process makes it agree with the server. The screen never waits for the network.

## Download state machine
```
wanted -> downloading -> verifying -> ready
              |  ^            |
              v  | resume     v
           paused         failed (delete .part, retry)
```
Store the state in SQLite, so a killed app knows where it was.

## The outbox, as code
```ts
for (const item of await outbox.oldestFirst()) {
  try { await send(item); await outbox.remove(item.id); }
  catch (e) {
    if (isNetwork(e) || e.status >= 500 || e.status === 429) break;   // later
    if (e.status === 401) { await signOut(); break; }
    await outbox.remove(item.id); log(e);                             // hopeless
  }
}
```
`break`, not `continue`: order matters. Like then unlike must not arrive reversed.

One job must not run twice at once, or items are sent twice. Guard it with a single running flag.
The server's idempotency covers what slips through.

## A conflict, worked
```
10:00  phone (offline): like        (changed_at 10:00)
10:05  web:             unlike      (changed_at 10:05) -> stored
10:30  phone reconnects, sends like with 10:00 -> older -> ignored
```
Weakness: it trusts device clocks. A phone set an hour ahead would win unfairly, so the server
caps times at its own "now". Stronger tools are **version numbers** or **logical clocks**.

## Deletions
The phone cannot infer "deleted" from silence, so it asks about the ids it holds. At larger scale,
send "changes since cursor X", including tombstones (**delta sync**).

## Android's rules
- **Doze** and battery savers suspend background work.
- A **foreground service** with a notification keeps audio alive.
- **Audio focus:** pause for calls, lower for navigation prompts.
- Unplugging headphones should pause.

## In other systems
| System | Related idea |
|---|---|
| **Git** | Fully offline; sync is explicit and conflicts are shown to you |
| **WhatsApp** | The clock icon on a message is an outbox |
| **Google Docs offline** | Edits queue locally and merge |
| **Amazon's Dynamo** | Chose to merge shopping carts, so a deleted item could reappear |
| **CouchDB / PouchDB** | Replication and conflicts built into the database |
| **Spotify** | Downloads that require checking in periodically, which Neiro does not enforce |

## Try it
Before building, write on paper: offline, you delete a download while it is playing. What should
happen? Deciding edge cases early is the design work.

## Questions, with answers
1. *Why keep the token in SecureStore?* It uses the phone's protected key storage.
2. *Why verify a checksum after download?* A cut or resumed transfer can be silently wrong.
