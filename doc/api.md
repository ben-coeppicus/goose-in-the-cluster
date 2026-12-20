# API

Status: **v0.2.0** — the full designed surface: all eight resource areas
(FR-53/91) plus flocks & gatherings, campaigns, learning mechanics,
dashboards, extension catalogs, and the local provisioning/deploy surface.
Generated clients for Go and TypeScript.

The game's HTTP API is an OpenAPI 3.1 specification under `api/`, consumed
by the web apps, the CLI/background process, the operator, and extension
authors.

## Layout

```
api/
  openapi.yaml               root: info, servers, security, tags, path & component map
  paths/<area>.yaml          per-area path items: auth, session, runs, content,
                             story, objectives, players, cluster, metrics, local,
                             flocks, campaigns, learning, dashboards, extensions, meta
  components/schemas/*.yaml  shared schemas per area; events.yaml holds the SSE
                             envelope + discriminated payload union; metrics.yaml
                             holds the typed anonymous point catalog
  components/parameters/     shared query/path/header parameters
  components/responses/      shared error responses (incl. 429, 304)
  redocly.yaml               lint rules
  oapi-codegen.public.yaml   Go types + client → pkg/api/goose.gen.go
  oapi-codegen.server.yaml   chi server interface → internal/feature/api/server.gen.go
  dist/openapi.yaml          bundled single-file artifact (generated, gitignored)
```

## Conventions

- **Prefix:** `/api/v1`. The operator serves it via port-forward/tunnel
  (FR-86); the local background process proxies it 1:1 and adds `/local`.
- **Auth:** bearer tokens with four principals — `player`, `host`, `view`
  (read-only stage/spectator), `instructor` (read-only + feedback, FR-51).
  Join codes exchange at `POST /auth/join`, host keys at `POST /auth/host`,
  view/instructor tokens issue at `POST /auth/tokens`, rotation at
  `POST /auth/refresh`. Host-only operations carry `x-principal: host`.
  Optional OIDC is a second security scheme (FR-83).
- **IDs:** ULIDs for runtime entities; stable slugs for content.
- **Lists:** cursor pagination — `cursor` + `limit` in, `nextCursor` out.
- **Errors:** uniform `{code, message, details?}` on every non-2xx.
- **Mutations:** `Idempotency-Key` header (24h dedup) on mutating POSTs.
  Any operation may return `429` with standard `RateLimit-*` headers.
- **Caching:** ETag / If-None-Match on hot reads (vitals, dashboards).
- **Low-bandwidth (NFR-1):** `?view=compact`, `?fields=` sparse projection,
  SSE `?topics=` filtering.
- **Localization:** narrative via `Accept-Language` (six launch languages,
  English fallback — NFR-2); UI chrome is localized client-side.

## Resource map

- **Session** — singleton `/session` (the operator *is* the session,
  FR-75): settings, rules mode (coop/race), host transfer, join-code
  rotation, end/dispose.
- **Flocks & gatherings** — `/flocks` (seats, home territories), one run
  per flock concurrently, the honk (`/flocks/{id}/honks`, `/honks/{id}/answer`),
  attribution trail + unmasking (`/runs/{id}/trail`), interference flags
  and host penalties (modes.md gathering rules).
- **Runs** — host-started playthroughs with replay modifiers, chaos packs,
  scoring variants, skins; pause/resume/advance/chaos-tune/assist/reset;
  manual incident & beat injection (host plays the goose, FR-47);
  cliffhangers; snapshot/resume for multi-day epics; debrief (JSON+MD,
  flock/player) and replay trail.
- **Campaigns** — catalog + session state: chapters, narrative scars
  (restaged via staging `scarIds`), standings, plot threads, cliffhangers;
  state export/import through local profiles; parallel-run comparison.
  The capstone is **one mega-run with day phases** (FR-107).
- **Content** — repo sources (host-managed), module catalog with unlock
  gates and declared replay modifiers, companies, roles, badges;
  chaos packs, scoring variants, skins (FR-45); validation endpoints
  (FR-99).
- **Story & events** — single SSE `/events` stream (30 typed event types,
  Last-Event-ID resume, principal-filtered visibility), declarations,
  hints (free, usage recorded), table talk with host mute/delete,
  saboteur vote/reveal.
- **Objectives & scoring** — live tracker with scope (flock/session
  shared-fate) and personal assignees, six-dimension scoreboards,
  leaderboards, host adjudication.
- **Players & roles** — flock roster with held seats, private progression,
  role auto-assign + swap requests, ability activation (4 kinds, typed
  results — FR-68), mentorships with handoffs (FR-73), quizzes (pre/post/
  debrief — FR-51), instructor feedback, saboteur progress claims +
  sabotage report (FR-27), data export & deletion (FR-90).
- **Cluster & staging** — vitals + history time-series, inventory,
  readiness, dry-run preview → confirm-token apply (with scar restaging),
  full reset.
- **Dashboards** — `/stage/dashboard` (one aggregate for the TV),
  `/host/dashboard` (host overview), chaos alert feed, 2D goose avatar
  states (`avatar.state` events drive the SVG rig).
- **Metrics** — forced binary consent (FR-52), typed anonymous catalog:
  27 points (16 gameplay, 7 learning, 4 setup), `/metrics/catalog`
  transparency, runtime-pluggable destination, rotating sessionRef,
  idempotent batches, reference ingest endpoint.
- **Local** (background process only) — connection state, readiness/doctor,
  local profile (+ campaign states & run snapshots), Pulumi provisioning
  jobs (preview/provision/destroy — FR-112, token from keychain), operator
  deploy/inspect/undeploy (FR-3/9), local content validation, exports.
- **Meta** — `/version` (compatibility), `/readyz`, `/healthz`.

## Live events (SSE)

One stream per session: `GET /events` (`text/event-stream`). Each message's
`data:` is a JSON `Event` envelope; the SSE `id:` equals `Event.id` (ULID),
so `Last-Event-ID` reconnect resumes from the buffer. `?topics=` filters by
event type or prefix. Payloads are a discriminated union on `type`
(`story.beat`, `chaos.incident`, `objective.verified`, `score.update`,
`cluster.vitals`, `table.message`, `avatar.state`, `honk.called`,
`trail.unmasked`, `campaign.chapter`, … — see `events.yaml`).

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
const { data: stage } = await api.client.GET('/stage/dashboard');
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
