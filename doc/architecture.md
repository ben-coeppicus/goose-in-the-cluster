# Architecture

Status: **Agreed** (architecture round 1)

Technical decisions for GOOSE: In the Cluster, as directed by the owner.
Recorded at the decision level — what we use and why, not how it is built.

## Guiding principle: official SDKs & existing libraries

**Always use official SDKs and existing libraries.** For Go, use official
SDKs and established Go libraries; for the web, use existing Svelte/JS
libraries. **We do not build our own implementations unless there is a
specific reason.** This applies to everything — provisioning, Kubernetes
access, identity, the operator, and the web apps.

Standard official choices this implies:

- **Provisioning:** Pulumi, directly in the goose CLI.
- **Kubernetes access:** the official Go SDK (client-go).
- **The operator:** the official Kubernetes operator framework
  (controller-runtime / kubebuilder).
- **Identity/OIDC, metrics, OpenAPI tooling:** established existing libraries.
- **Web:** Svelte/SvelteKit, daisyUI, GSAP, Lucide — existing libraries.

## Stack decisions

### Web — goose-stage, goose-doc, goose-player

- **Svelte + SvelteKit** with **TypeScript** for all three web apps.
- **daisyUI** (on Tailwind CSS) for the component and theme layer.
- **Lucide icons** for iconography.
- All three apps are static builds (SvelteKit's static adapter), embedded
  into the binaries that serve them — per the system shape in
  core-gameplay.md.

### The 2D geese — code-defined SVG

The geese are **pure-flat 2D vector cutouts**, defined entirely in code and
rendered as nested SVG. There are no binary art assets: shapes, colors, and
animation live in TypeScript (`web/package/motion-grafik/src/lib/rig/`).

Why code-defined SVG:

- Built for Svelte — the rig is data (parts, pivots, palettes, clips) and the
  renderer is a Svelte component, fitting the SvelteKit stack naturally.
- One source of truth: a part is an SVG path with a pivot; a character is a
  palette plus swappable accessory parts (paper-doll). Adding a role or skin is
  a code change, not an asset pipeline.
- Animation states (idle, waddle, honk, flap, panic) are keyframe clips that
  compile to CSS `@keyframes` — idle loops cost zero JS per frame, so a whole
  gathering of 30+ geese is cheap. **GSAP** drives mood transitions and
  scripted story moments.
- No WebGL: the geese render everywhere, and the static fallback is the same
  rig with animation off — real goose art, not a placeholder.
- The rig is renderer-agnostic data; a canvas renderer can consume it later if
  a benchmark ever demands it.

Alternatives considered and declined: Threlte/Three.js 3D (the prior direction,
decision #70 — heavier, needs a glTF asset pipeline and WebGL, superseded by
#169), Rive/DragonBones/Spine (editor-first authoring, not code-first),
Lottie (baked JSON, fiddly to author in code), PixiJS (rasterizes vectors,
overkill for pure flat).

### Go — CLI, background process, operator

- **The full Charm v2 ecosystem** for the terminal and logging:
  - Bubble Tea v2 — the TUI framework.
  - Bubbles v2 — terminal components.
  - Lip Gloss v2 — terminal styling.
  - Log v2 — structured logging.
  - All v2 modules live under charm.land and are designed to work together.
- Companion Charm libraries where they fit: Glamour (markdown rendering in
  the terminal — briefings and docs), Harmonica (spring animations).
- **Plain Cobra + Viper** for the CLI and configuration. Fang (Charm's
  experimental starter kit) was considered and declined.
- **VHS** (Charm's terminal recorder) for reproducible terminal captures —
  see marketing below.
- **Official Kubernetes SDKs:** cluster access uses client-go; the operator
  uses the official operator framework (controller-runtime / kubebuilder).
  Provisioning uses Pulumi (see below).

### API — OpenAPI under api/

The game's HTTP API is defined as an **OpenAPI 3.1 specification under
api/**, consumed by the web apps, the CLI/background process, the operator,
and extension authors.

**Decision: multi-file source + bundled artifact.**

Investigation summary:

- A single file is simple for tools, but as the surface grows (sessions,
  modules, story events, objectives, scoring, metrics, content sources) it
  becomes hard to review, hard to reuse schemas, and hard to author in
  parallel.
- Multi-file with references is the standard practice for growing APIs:
  reusable schemas defined once, reviewable diffs per area, parallel
  authoring. The caveat: some tools only read a single file.
- The caveat is solved by bundling: the Redocly CLI bundles multi-file
  sources into one artifact and lints them in the same step.

Layout: a root document plus per-area path files and shared
component/schema files; a bundled single-file artifact is generated for
tools and code generation. Live game events are described as server-sent
event endpoints with their event payloads defined as shared schemas,
keeping one spec format.

The spec covers eight resource areas: **sessions, modules & content, story &
events, objectives & scoring, players & roles, cluster & staging, metrics,
and auth & identity**.

## CLI & web surfaces

- **The goose CLI is commands-only** — no full TUI dashboard. The Charm v2
  ecosystem powers styled output, logging, and terminal rendering, not a
  persistent interactive dashboard. Command groups: **session** (create /
  join / end), **doctor** (readiness & troubleshooting), **content** (point
  at repos, list modules), **config** (local settings), **operator** (deploy /
  inspect), **metrics** (opt-in & status).
- **goose-doc** is organized **by feature / topic**, each page able to carry
  images and GIFs (FR-57).
- **goose-player is a guided progression, not fixed screens.** It always
  shows the **current point** — the active story beat / objective moment —
  with the relevant controls and features surfaced contextually (declare /
  accuse, hints, vitals, table talk, career & badges). Focused flow: one thing
  at a time, guided by Honkbert. The player's role-based goose avatar appears.
- **goose-stage is a cinematic, story-forward presentation** showing the
  narrative, objectives/progress, cluster vitals, the live 2D flock,
  scores/leaderboard, and chaos alerts. It is read-only; host controls live in
  the goose CLI.
- **The 2D geese** appear as the flock on stage and as the player's avatar in
  goose-player.
- **Theme:** light default with a dark option (daisyUI). **Rich animation**
  throughout, with live updates.

## Cluster provisioning & lifecycle

- **Provisioning uses Pulumi directly in the goose CLI** (Pulumi's Go SDK /
  Automation API with the Hetzner provider) — no hand-rolled provisioning.
  Pulumi provisions the Ubuntu VMs; kubeadm bootstraps the cluster.
- **Provisioned clusters** are **Ubuntu VMs built with kubeadm**, created on
  the player's **own Hetzner token** (the player pays). The **hardening level
  is variable** — chosen per module to match what it teaches: a security
  module can run on a hardened cluster, a basics module on a relaxed one.
- **Bring-your-own** supports **any conformant Kubernetes**.
- One session per cluster; persistent until the creator ends it; seats held
  for auto-rejoin; ending cleans up the operator and disposes a provisioned
  cluster. (See core-gameplay.md.)

## Repository layout

| Directory | Responsibility |
|-----------|----------------|
| api/ | OpenAPI source files and the bundled artifact. |
| cmd/ | Entry points: the goose CLI and the goose-operator. |
| internal/ | Private game logic: story engine, monitoring, scoring, staging. Never imported from outside. |
| pkg/ | The public extension surface — everything an outsider needs to expand goose. Stable, versioned. |
| web/ | The three SvelteKit apps: goose-stage, goose-doc, goose-player. |
| content/ | Modules, chaos packs, roles, and the example companies with their applications. |

## pkg/: the public extension surface

Everything someone outside this project might want to use to expand goose
lives in pkg/, as a stable public API (semantic versioning, backward
compatibility). The adopted surface:

| Package | What extenders get |
|---------|--------------------|
| pkg/module | Module types: declaration, beats, objectives, scoring weights; loading and validation. |
| pkg/chaos | Incident pack types and registration across the four mischief layers. |
| pkg/role | Role definitions: information, permissions, abilities. |
| pkg/scoring | Scoring variants: dimension weights and scoring hooks. |
| pkg/skin | Settings and narrative skins for existing modules. |
| pkg/content | Content sources: pointing goose at other repositories, discovery, loading. |
| pkg/metrics | The pluggable collector interface for anonymous usage metrics. |
| pkg/events | Game and story event types that extensions can react to. |

Rules: pkg/ is the contract with the outside world; internal/ stays private;
where OpenAPI schemas and pkg types overlap, they stay in sync.

## Identity, security & data

- **Identity is local-bound by default.** A player's goose profile lives on
  their machine. Optionally, the operator can be configured with an **OIDC
  provider** so users log in via it — a more production-like feel, and the
  same identity can be used by the example services and apps.
- **Progression lives in the operator during a session** (career, badges,
  scores) and is persisted back to the local-bound profile so it survives
  session teardown.
- **Joining** uses a session code/link.
- **Exposure:** goose-player on localhost; the operator reached via
  port-forward/tunnel.
- **The game's service account is cluster-admin**; the isolated play area is a
  boundary of behavior, not permission.
- **Per-player identities** carry their role's RBAC rights (local or
  OIDC-backed).
- **Secrets** (Hetzner token, session tokens) are kept in the **OS keychain**.
- **Data posture:** minimal retention; players can delete their data. Metrics
  are anonymous only (FR-52).

## Product, release & community

- **v1 = everything designed.** The complete designed experience ships as
  v1; all design rounds (including the deferred UX and remaining content)
  are completed before release.
- **Localization** is **community-translated via the repo**, across the six
  launch languages.
- **Community content** is **automatically validated** and published to an
  **open library**.
- **Quality** is ensured by automated objective verification, playtest
  sessions, community feedback, and metrics-driven tuning.
- **Marketing presence:** goose-doc doubles as the site — documentation and
  showcase in one app.
- **Releases are milestone-based** (tagged versions at milestones).

## Marketing recording — a core requirement

The project must **record both the terminal and the web apps in a real
game** and use the footage to show the tool's capabilities.

- **Terminal:** VHS tape-driven captures — reproducible recordings of real
  gameplay in the goose CLI.
- **Web:** browser session recording (e.g., Playwright video) of goose-stage
  and goose-player during real play.
- Recordings are built against the example companies, so the footage shows
  real applications with real problems.

Required deliverables:

1. **A full gameplay reel** — terminal + web apps together, end to end.
2. **Per-feature clips** — chaos, deduction, scoring, the 2D geese, the TUI.
3. **README GIFs** — animated captures for the README and site.
4. **Documentation media** — in goose-doc, every feature, topic, and
   specific can carry an image or GIF for showcasing. The recordings feed
   this media library; documentation is never text-only where a visual
   would show the thing better.

## Commercial edition

- **The base game is always free** and open source — unrestricted for
  personal use, groups, companies, and education, **including
  instructor-led use**.
- **bcp-education provides a commercial edition** with extra features and
  central management.
- bcp-education holds the **sole right** to the commercial edition;
  licenses are bought from bcp-education.
- This supersedes the earlier cheap-teacher-license model (decisions
  #51–52): the only paid product is the commercial edition.
- The commercial edition's **specific feature set is defined separately by
  bcp-education** and is out of scope for this design.

## Example companies & applications

The project ships **example companies with example applications**, so
modules and marketing can show off "real" applications and real problems.

Each example company provides:

1. **A profile** — industry, fiction, and its cast of geese.
2. **Applications** — realistic workloads that actually run in the cluster.
3. **A problem catalog** — realistic incidents and weaknesses the goose can
   exploit, which modules draw from.
4. **Modules** — adventures set in the company.

Purposes: modules play against believable systems; marketing demos show
genuine problems and fixes; community authors get working templates.

**Launch set: three starter companies across different domains.** Names,
industries, and applications are chosen in the content round.
