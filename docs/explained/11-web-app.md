# 11 · The web app (planned)

## Stack and why
| Part | Why | Alternative |
|---|---|---|
| React | Screens as components that redraw when data changes; shares ideas with React Native | Svelte, Vue: lighter; less shared with the phone |
| Vite | Fast build and dev server | Next.js: server rendering and SEO, useless behind a login |
| TypeScript | Catches wrong shapes before running | JavaScript |
| TanStack Query | Handles server data | Redux plus your own fetching |
| Tailwind | Style next to markup, consistent spacing | Plain CSS modules |

## Single-page app
Caddy serves one HTML page and scripts; the script changes screens and calls `/api`. Same origin,
so cookies work and no CORS setup is needed.

## Two kinds of state
- **Server state** (tracks, playlists): a copy that can go stale. TanStack Query caches it by key,
  refetches, and drops it when you change something (**invalidation**).
- **Client state** (volume, open panel): yours alone.

Copying server data into your own state is a common source of bugs.

## Types from the contract
`api/openapi.yaml` generates TypeScript types. If the server changes and the client is not updated,
the build fails. Alternative: hand-written types that drift.

## The API client
```
send cookie; add X-CSRF-Token on changes
on 401: clear cached data, show login, remember where you were
on error: read {code, message, request_id}
```

## Every screen has four states
Loading, empty, error, and content. Design all four: most "broken" screens are an unhandled one.

## Optimistic updates
Show the like immediately, send the request, undo with a message if it fails. Use it where failure
is rare and undo is easy; not for deleting a track.

## The player
Lives above the pages so navigating does not stop music.

## Accessibility
Real buttons and labels, keyboard access, visible focus, enough contrast. Cheap when done from the
start.

## Check yourself
1. Which of your data would be wrong if another device changed it?
2. Why must track titles never be inserted as HTML?

**Go deeper:** [web app, in depth](deep/11-web-app.md)
