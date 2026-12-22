---
title: "Extending goose: the pkg/ surface"
summary: What each public pkg/ package is for, the stability promise, content sources, metrics collectors, event types and the OpenAPI spec.
order: 10
---

Everything an outsider might need to expand goose lives in `pkg/`. Everything else is under `internal/` and is private: no promises, no imports from outside.

## The stability promise

`pkg/` is a **public, versioned API**. The design commits to semantic versioning and backward compatibility there. `internal/` can change whenever the maintainers like.

:::note[Status]
The promise is the design; the roadmap still lists "stabilize and document the public `pkg/` surface" as open work. Until a first tagged release, pin a commit if you build on it and expect some movement.
:::

Where the OpenAPI schemas and `pkg/` types overlap, they are kept in sync.

## The packages

| Package | What you get |
| --- | --- |
| `pkg/module` | Module types: declaration, beats, objectives, scoring weights, staging, chaos, briefings and quizzes. See [Authoring modules](/run-extend/authoring). |
| `pkg/chaos` | Chaos pack and incident types across the four mischief layers. |
| `pkg/role` | Role declarations: RBAC template, information and abilities, plus the launch role ids. |
| `pkg/scoring` | Scoring variants, the six dimension names, and helpers to sum and normalize weights. |
| `pkg/skin` | Settings and narrative skins for existing modules. |
| `pkg/content` | Content sources: the `Bundle` that aggregates a source, loading from a file system, and validation. Also company, badge and campaign types. |
| `pkg/metrics` | The pluggable collector interface for anonymous usage metrics. |
| `pkg/events` | Constants for the game and story event types. |
| `pkg/api` | The generated Go types and client for the operator API. |

The content types are covered in [Authoring modules](/run-extend/authoring) and [Chaos packs, roles, skins and scoring variants](/run-extend/authoring-packs).

## Content sources

Official content ships in the repository's `content/official`. goose can be pointed at other repositories for more:

```shellsession
$ goose content sources add https://example.com/goose-content.git --ref v1.0.0
$ goose content sources list
$ goose content sources sync SOURCE_ID
```

In Go, `pkg/content` offers `LoadFS(fsys, root)` to read every YAML document under a root into a `Bundle`, and `Validate` to produce a report with errors and warnings. It is the same code the CLI and the operator use.

:::tip
Pin a source to a tag or commit with `--ref` so a table does not change under you between sessions.
:::

## Metrics collectors

A collector receives batches of anonymous points. Implement two methods:

```go
type Collector interface {
    Name() string
    Send(ctx context.Context, points []Point) error
}
```

`pkg/metrics` ships `Noop`, which discards points and is the default, and `HTTP`, which posts a JSON batch to an endpoint, with an optional collector key header. The operator picks the collector from `metrics.collector` (`noop` or `http`) and the destination from `metrics.endpoint`. A point carries a name, a timestamp, an anonymous session reference and fields of slugs, enums, durations and counts. See [Metrics and your data](/run-extend/metrics).

## Event types

`pkg/events` lists the event types the operator publishes: 30 typed events such as `story.beat`, `chaos.incident`, `objective.verified`, `score.update`, `cluster.vitals`, `table.message`, `avatar.state`, `honk.called` and `trail.unmasked`. Each event also has a visibility of `public`, `role` or `player`, so a stream only shows a client what it may see.

## The API

The operator API is an OpenAPI 3.1 specification under `api/`, intended for the web apps, the CLI, the operator and extension authors alike.

- **Base path** `/api/v1`, served by the operator through a tunnel or port-forward. The background process proxies it one to one and adds the `/local` endpoints.
- **Auth** with bearer tokens for four principals: `player`, `host`, `view` (read-only, for stage and spectators) and `instructor` (read-only plus feedback). Optional OIDC is a second scheme.
- **Conventions**: ULIDs for runtime ids, slugs for content, cursor pagination, a uniform error shape, `Idempotency-Key` on mutating POSTs, ETags on hot reads, and low-bandwidth options.
- **Live events** arrive on one server-sent-events stream, `GET /events`, with `Last-Event-ID` resume and `?topics=` filtering.
- **Localization**: narrative follows `Accept-Language`.

Generate the bundled spec and clients yourself:

```bash
task api:lint       # Redocly lint
task generate       # bundle, then generate Go and TypeScript clients
```

For Go, import the generated client from `pkg/api`. For TypeScript, the workspace package `@goose/api` wraps the generated types with a typed client and an event subscription.

:::warning
Never edit generated files (`*.gen.go`, `src/gen/`) by hand. Change the spec and regenerate.
:::

## Contributing an extension

Small fixes can go straight to a pull request; anything larger should start as an issue so the approach is agreed first. CONTRIBUTING.md in the repository has the conventions.
