# 11 · The web app, in depth

[Overview](../11-web-app.md) · TypeScript below is a sketch.

## The React idea
`screen = f(state)`. You do not edit the page; you change state and describe what the page should
be. React compares the new description with the old and changes only what differs. **Keys** on list
items tell it which row is which; without them a reorder confuses it.

## Hooks you will meet
| Hook | Use |
|---|---|
| `useState` | a value that redraws the screen when changed |
| `useEffect` | connect to something outside React, and clean it up |
| `useRef` | keep something (the audio element) without redrawing |
| context | share the player with any component |

A frequent mistake: using `useEffect` to copy one state into another. Compute it while rendering.

## Server state with TanStack Query
```ts
const tracks = useInfiniteQuery({
  queryKey: ["tracks", sort],
  queryFn: ({ pageParam, signal }) => api.listTracks(sort, pageParam, signal),
  initialPageParam: null as string | null,
  getNextPageParam: (page) => page.next_cursor ?? undefined,
});
```
The **key** is the cache key. Change `sort` and it is a different entry. `signal` cancels a request
nobody is waiting for. Data is shown from cache at once, then refreshed
(**stale-while-revalidate**).

## Optimistic like, with rollback
```
onMutate:  cancel refetches; remember old value; write new value into cache
onError:   put the old value back; tell the user
onSettled: refetch to agree with the server
```

## One API client
```ts
async function call<T>(method, path, body?): Promise<T> {
  // credentials: "same-origin"; JSON headers; X-CSRF-Token unless GET
  // 401 -> clear cache, go to login
  // not ok -> throw ApiError(code, message, requestId)
}
```

## Performance that matters here
- **Virtual lists:** render the 30 visible rows of 10,000.
- **Code splitting:** load admin screens only for the owner.
- Fingerprinted file names (`app.4f9c.js`) can be cached for ever; `index.html` must not be.

## In other systems
- **Gmail, Slack, Figma** are single-page apps; a news site prefers **server rendering** for first
  paint and search engines.
- **Spotify's web player** keeps the bar playing while pages change, the same layout as yours.
- **X and Instagram likes** update before the server answers: optimistic UI.
- **HTTP `stale-while-revalidate`** is the header form of what TanStack Query does.
- **GraphQL** (GitHub offers it) lets clients choose fields; REST with OpenAPI is simpler for one
  client team.

## Try it
In developer tools set the network to "Slow 3G" and use the app. Every missing loading state shows.

## Questions, with answers
1. *Why must a route guard not be your only protection?* Anyone can edit the script; the server
   decides.
2. *Why is `localStorage` acceptable for the unsent play queue but not the session token?* A leaked
   play list harms little; a token is your account.
