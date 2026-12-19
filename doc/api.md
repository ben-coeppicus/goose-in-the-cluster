# API

Status: **v0.1.0** — all eight resource areas at core depth (FR-53/91),
generated clients for Go and TypeScript.

The game's HTTP API is an OpenAPI 3.1 specification under `api/`, consumed
by the web apps, the CLI/background process, the operator, and extension
authors.

## Layout

```
api/
  openapi.yaml               root: info, servers, security, tags, path & component map
  paths/<area>.yaml          per-area path items (auth, session, runs, content,
                             story, objectives, players, cluster, metrics, local)
  components/schemas/*.yaml  shared schemas, grouped per area; events.yaml holds
                             the SSE envelope + discriminated payload union
  components/parameters/     shared query/path/header parameters
  components/responses/      shared error responses
  redocly.yaml               lint rules
  oapi-codegen.public.yaml   Go types + client → pkg/api/goose.gen.go
  oapi-codegen.server.yaml   chi server interface → internal/feature/api/server.gen.go
  dist/openapi.yaml          bundled single-file artifact (generated, gitignored)
```

## Conventions

- **Prefix:** `/api/v1`. The operator serves it via port-forward/tunnel
  (FR-86); the local background process proxies it 1:1 and adds `/local`.
- **Auth:** bearer tokens with three principals — `player`, `host`, `view`
  (read-only stage/spectator). Join codes are exchanged at `POST /auth/join`,
  host keys at `POST /auth/host`, view tokens issued at `POST /auth/tokens`.
  Host-only operations carry `x-principal: host`. Optional OIDC is a second
  security scheme (FR-83).
- **IDs:** ULIDs for runtime entities (session, run, player, event, job);
  stable slugs for content (modules, companies, roles, badges).
- **Lists:** cursor pagination — `cursor` + `limit` in, `nextCursor` out
  (absent on the last page).
- **Errors:** uniform `{code, message, details?}` on every non-2xx.
- **Localization:** narrative content via `Accept-Language` (six launch
  languages, English fallback — NFR-2). UI chrome is localized client-side.
- **Resources:** singleton `/session` (the operator *is* the session,
  FR-75); host-started `/runs`; roles auto-assigned with swap requests;
  staging is preview → apply with a confirmation token (FR-11); metrics
  consent is a forced yes/no before play (FR-52).

## Live events (SSE)

One stream per session: `GET /events` (`text/event-stream`). Each message's
`data:` is a JSON `Event` envelope; the SSE `id:` equals `Event.id` (ULID),
so `Last-Event-ID` reconnect resumes from the buffer. `?topics=` filters by
event type or prefix. Payloads are a discriminated union on `type`
(`story.beat`, `chaos.incident`, `objective.verified`, `score.update`,
`cluster.vitals`, `table.message`, … — see `events.yaml`).

The stream filters by principal: view tokens get public events only; role
and player events reach only their audience (FR-69). Browser `EventSource`
cannot send Authorization headers — `@goose/api` uses the fetch-based
`eventsource` package instead; a `?token=` query alternative exists for
plain EventSource clients on localhost/tunnel.

## Generation

```sh
task generate      # bundle (Redocly) → oapi-codegen (Go) + openapi-typescript (TS)
task api:lint      # Redocly lint only
task api:check     # fail if committed generated code drifted
```

- **Go:** [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen) v2
  (a `go tool` dependency). Types + client are public in `pkg/api`
  (extension authors import them — FR-54); the chi `ServerInterface` is
  generated into `internal/feature/api` (the api feature, package
  `apiserver`) and dot-imports the same types, so the module has exactly one
  set of schema types. The operator implements `apiserver.ServerInterface`;
  `apiserver.HandlerFromMux` wires a chi router.
- **TypeScript:** [openapi-typescript](https://openapi-ts.dev) generates
  `web/package/api/src/gen/schema.ts`; `@goose/api` wraps it with
  [openapi-fetch](https://openapi-ts.dev/openapi-fetch/) (`createGooseApi()`
  → typed `client`) and an SSE subscription (`subscribeEvents`).
- Generated code is **committed**; CI regenerates and fails on drift
  (`api` job in `.github/workflows/ci.yml`). Never edit `*.gen.go` or
  `src/gen/` by hand — change the spec and regenerate.

## Using the clients

Go (CLI, background process, extensions):

```go
import gooseapi "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"

client, _ := gooseapi.NewClientWithResponses("http://localhost:8080/api/v1",
    gooseapi.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
        req.Header.Set("Authorization", "Bearer "+token)
        return nil
    }))
resp, _ := client.GetSessionWithResponse(ctx)
```

TypeScript (all three web apps):

```ts
import { createGooseApi } from '@goose/api';

const api = createGooseApi({ baseUrl: 'http://localhost:8080/api/v1', token });
const { data: session } = await api.client.GET('/session');
const unsubscribe = api.subscribeEvents((event) => {
  if (event.payload.type === 'chaos.incident') { /* honk */ }
});
```

## Growing the spec

1. Edit the per-area files under `api/paths/` and `api/components/schemas/`;
   register new paths/schemas in `api/openapi.yaml`.
2. `task api:lint` — keep it warning-free.
3. `task generate`, then commit the spec **and** the regenerated code
   together.
4. Where OpenAPI schemas and `pkg/` extension types overlap, keep them in
   sync (architecture.md).
