# GOOSE: In the Cluster — Roadmap

Everything still to be built to reach **v1 = the complete designed experience**
(FR-97). This file is the implementation backlog for coding agents: it is
organized into dependency-ordered **milestones**, each broken into small,
pick-up-able **tasks**. Work top-to-bottom for the fastest path to a playable
game; milestones marked *parallelizable* can run concurrently.

**How to use this file**
- Each task is a checkbox (`- [ ]`). Check it off when done and verified.
- Tasks are deliverables, not specifications. The *what* and *why* live in
  `doc/` (requirements, architecture, core-gameplay, modes, modules,
  curriculum, companies, content, progression-content). Read the relevant doc
  before implementing; requirement IDs (FR-…) are cited for traceability.
- Do not re-do what is already complete (see **Current state** below).
- Keep changes consistent with the existing structure, naming, and patterns.
- No commercial-edition features here (see **Out of scope**).

**Legend**
- `[ ]` task not started · `[x]` task done
- *depends on* — milestones that should land first
- *parallelizable* — can proceed independently of the strict order

---

## Current state (already built — do not redo)

- **Operator backend** — all 129 operator-side API endpoints with real logic;
  story/chaos/verifier/scoring engines; staging; runs lifecycle; gatherings;
  campaigns; learning; metrics; extensions; dashboards; SSE event bus; OIDC
  (config-gated); SQLite + sqlc + golang-migrate. The 16 `/local/*` endpoints
  are intentionally refused by the operator (they belong to the daemon).
- **Provisioning subsystem** — pluggable provider engine on the Pulumi
  Automation API (local file state backend), **Hetzner** provider (Ubuntu VMs +
  kubeadm + variable hardening), OS keychain, player-side local SQLite store,
  a minimal daemon serving `/local/state` + `/local/provision*`, and CLI
  `session create/destroy`, `config set-token`, `daemon`.
- **Launch content (YAML)** — 5 modules, 4 companies, 8 roles, ~56 badges,
  4 chaos packs, scoring variants, skins, 1 campaign.
- **Web foundations** — code-defined 2D goose rig (`motion-grafik`), shared
  `ui` (theme/locale), `auth`, and generated `api` TS client packages.
- **Platform & tooling** — OpenAPI 3.1 multi-file spec + Redocly bundle +
  Go/TS codegen, CI, Taskfile, GoReleaser config, embedded-web placeholder
  pipeline.

**Known gaps this roadmap closes:** the ~15 example-app container images the
modules reference do not exist; there is no operator image/deploy; the daemon
is minimal (no proxy/SSE/rejoin/profile); most CLI groups are missing; all
three web apps are scaffolds; there is no per-player cluster-credential
delivery; localization, accessibility, recordings, community library, and
real-cluster quality are not done.

---

## Out of scope

- **Commercial edition** (bcp-education): central management, global/central
  leaderboards, paid features. The free game keeps **local + per-session**
  leaderboards and personal bests only (FR-71). Do not build commercial hooks.
- Certification-exam prep (explicitly not a v1 goal).

---

## Milestone overview

| # | Milestone | Depends on | Parallelizable |
|---|-----------|-----------|----------------|
| M1 | Operator deploy & cluster access | — | with M2, M5 |
| M2 | Example applications & the living world | M1 | with M3, M4 |
| M3 | Full player-side daemon & identity | M1 | with M2, M4 |
| M4 | Complete the goose CLI | M1, M3 | with M2 |
| M5 | Provisioning expansion (Proxmox + depth) | — | with M1–M4 |
| M6 | goose-player (guided progression) | M2, M3, M4 | with M7, M8 |
| M7 | goose-stage (cinematic presentation) | M2, M3 | with M6, M8 |
| M8 | goose-doc (docs + marketing site) | M6, M7 (for media) | with M9–M12 |
| M9 | Engine & game-logic fidelity | M2 | with M6–M8 |
| M10 | Localization — all six languages | M6, M7, M8 | with M11 |
| M11 | Accessibility (NFR-1) | M6, M7, M8 | with M10 |
| M12 | Community content & extension ecosystem | M4, M8 | with M10, M11 |
| M13 | Quality, playtests & performance | M2, M6, M7, M9 | late |
| M14 | Marketing recordings & media | M6, M7, M13 | late |
| M15 | Release engineering & v1.0 | all | last |

---

## M1 — Operator deploy & cluster access

*Goal: a provisioned or brought cluster actually runs the game, and players can
reach it and act on it with their role.* Depends on: nothing. Parallelizable
with M2/M5.

### Operator image & deployment
- [x] Build a container image for the goose-operator (pure-Go, static, small).
- [x] Publish the operator image to the project registry (ghcr.io) with version tags.
- [x] Add operator image builds to the release pipeline.
- [x] Author the operator's Kubernetes deploy manifests (namespace, service
      account, cluster-admin binding, deployment, service, probes, resources).
- [x] Store/embed the deploy manifests so the CLI can apply them.
- [x] Implement `goose operator deploy` — apply manifests to the target cluster
      and wait for rollout.
- [x] Implement `goose operator inspect` — report deployed status, version, health.
- [x] Implement `goose operator undeploy` — remove the operator (BYO clusters keep running).
- [x] Establish the operator reachability path (port-forward / tunnel) and surface the operator URL (FR-86).
- [x] Wire `session create` to deploy the operator after provisioning (provision → deploy → join).
- [x] Support bring-your-own clusters as a first-class deploy target (FR-8/81).

### Bring-your-own safety (NFR-3, mandatory)
- [x] Explicit disposable-cluster confirmation before touching a brought cluster (FR-9).
- [x] Dry-run preview of what a module will touch before anything is connected (FR-11).
- [x] Confirm the isolated play area boundary and full-reset behavior on BYO (FR-10/13).

### Setup forced choices & settings
- [x] Enforce the metrics forced choice (yes/no, no default) at every operator setup (FR-52).
- [x] Let the owner configure the pluggable metrics destination at setup.
- [x] Capture session settings at create (name, language, rules mode, allow spectators).
- [x] Surface the join code and host key securely at session bootstrap.

### Per-player cluster access (FR-22/67/88)
- [x] Deliver per-player, role-scoped cluster credentials so each player acts with their role's RBAC (mechanism open: short-lived certs/kubeconfig or OIDC-backed identity).
- [x] Stage the predefined per-role RBAC templates (Role/ClusterRole) the game enforces (FR-67).
- [x] Ensure the cluster itself enforces role permissions (not the UI) (FR-22).
- [x] Tie credential delivery into join and the daemon.

### Readiness & compatibility (FR-6/82)
- [x] Implement `goose doctor` readiness checks: cluster reachable, credentials & permissions work, a tool present, version compatible.
- [x] Serve readiness via `/local/readiness` (get + re-run).
- [x] Add CLI↔operator version compatibility checking.
- [x] Block play until required readiness checks pass.

---

## M2 — Example applications & the living world

*Goal: the cluster runs real, believable workloads that generate real signals,
so monitoring, problems, and fixes are genuine (FR-58/103/104).* Depends on: M1.
Parallelizable with M3/M4.

> The modules already reference these images; none exist yet. Build them as real
> Go services, publish images to ghcr.io, and make them deployable into the play
> area. Each company's architecture style is mixed per the design.

### Featherworks (IoT / manufacturing — workloads & resources)
- [x] fleet-registry — device registry & management API (modular monolith core).
- [x] telemetry-ingest — worker ingesting device telemetry.
- [x] ota-updater — Job/CronJob rolling out firmware updates.
- [x] factory-dashboard — manufacturing floor frontend.
- [x] Scheduled telemetry/device data generator.

### Honkart (e-commerce / retail — networking & delivery)
- [x] storefront — frontend service.
- [x] cart — cart service.
- [x] checkout — checkout service (the one that keeps dying).
- [x] payments — payments service.
- [x] search — supporting search service.
- [x] Flash-sale traffic generator.
- [x] nightly-tidy / nightly-reconcile — the legitimate nightly CronJob used by The Night Outage (and its tampered/rogue form).

### St. Gander's Medical Center (healthcare — security / DevSecOps)
- [x] records-service — patient records.
- [x] scheduling — appointments.
- [x] privacy-audit — audit & compliance.
- [x] patient-portal — frontend.
- [x] billing — supporting service.
- [x] Scheduled records/appointments/audit data generator.

### Cold open & capstone
- [x] hello-goose — the crash-looping onboarding app for First Day on the Job.
- [x] GaggleCorp division apps: retail-core, logistics-api, media-stream, finance-ledger, log-shipper.
- [x] Generators for the GaggleCorp divisions.

### Shared application infrastructure
- [x] Scheduled data generators produce realistic traffic/records/telemetry/events on a schedule (FR-58).
- [x] Containerize every app; publish versioned images to ghcr.io.
- [x] Add app image builds to CI/release.
- [x] Make every app deployable via the game's staging into the play area.
- [x] Wire each company's problem catalog (8–12 incidents) to the chaos packs so the goose draws real incidents (FR-104).
- [ ] Ensure casts, org charts, and internal politics in content are reflected by the apps/modules. *(Started: the GaggleCorp apps carry an `owner` label naming their division lead from the company cast; the other companies and in-voice logs are still open.)*
- [x] Verify monitoring reads real signals from these apps (objectives verify against them).

---

## M3 — Full player-side daemon & identity

*Goal: joining starts a background process that keeps the player live, serves
goose-player, and owns local-bound identity/progression (FR-5/83/84/86).*
Depends on: M1. Parallelizable with M2/M4.

### Proxy & live connection
- [x] Reverse-proxy every operator API path 1:1 to the operator (one client for goose-player).
- [x] Inject the player's bearer token (from the keychain) into proxied requests.
- [x] Subscribe to the operator SSE stream and keep the player live; support Last-Event-ID resume.
- [x] Track and expose connection state (connected / reconnecting / offline) via `/local/state`.
- [x] Handle operator reachability via port-forward/tunnel lifecycle.

### Join, seats & rejoin (FR-77/85)
- [x] `goose session join` via session code/link.
- [x] Store session tokens in the OS keychain (FR-89).
- [x] Hold a disconnected player's seat/state/role; seamless auto-rejoin.
- [x] List known sessions via `/local/sessions` for rejoin.
- [x] Host transfer flow.
- [x] Join-code rotation flow.
- [x] Session end → operator cleanup → dispose provisioned cluster (FR-78).

### Local-bound profile & progression (FR-83/84/90)
- [x] Serve `/local/profile` get/update/delete/export.
- [x] Merge session progression (career/badges/personal bests) fetched from the operator into the local profile so it survives teardown.
- [x] Persist campaign continuity imports and run snapshots locally.
- [x] Full local data export (keychain tokens excluded) and user-deletable data (FR-90).
- [x] Keep the local profile durable across sessions in the local store.

### Remaining /local surface
- [x] `/local/operator` status / deploy / undeploy (delegates to M1 deploy logic).
- [x] `/local/content/validate` for local content authoring.
- [x] `/local/readiness` (with M1 doctor).
- [x] Serve the goose-player static site on localhost. *(Serving is implemented — the daemon's router serves the embedded player FS at `/`; until `task embed` bundles the built web app it serves a placeholder page.)*
- [x] Daemon lifecycle: start on join, stop on end; graceful shutdown.

### Optional OIDC identity (FR-83)
- [x] Client-side OIDC login flow (web + CLI) when the operator is OIDC-configured.
- [x] Map OIDC identity to the local profile / per-player cluster identity.

---

## M4 — Complete the goose CLI

*Goal: the commands-only CLI (FR-92/93) covers all six groups, and host controls
live here (FR-95).* Depends on: M1, M3. Parallelizable with M2.

### Command groups
- [x] `session` — create (done), join, end, list, status.
- [x] `doctor` — readiness & troubleshooting (with M1).
- [x] `content` — point at repos, list modules, validate, manage sources.
- [x] `config` — path/list/get/set (done), set-token (done); polish.
- [x] `operator` — deploy / inspect / undeploy (with M1).
- [x] `metrics` — opt-in consent & status.

### Host controls in the CLI (FR-95)
- [x] Form and manage flocks (seats, roles); create/manage gatherings (many flocks).
- [x] Start / pause / resume / advance a run.
- [x] Tune chaos (tier, budget, director mode).
- [x] Assist a struggling flock.
- [x] Reset a run / the cluster.
- [x] Fire manual incidents and inject story beats.
- [x] Save a cliffhanger (capstone).
- [x] Mute a player; delete a table-talk message.
- [x] Adjudicate scores / adjust results.
- [x] Reveal the saboteur.
- [x] Transfer host; rotate join code; end session.

### Presentation & UX
- [x] Styled terminal output via the Charm v2 ecosystem (Lip Gloss), commands-only (no full TUI).
- [x] Render briefings/debriefs/docs in the terminal (Glamour).
- [x] Clear, actionable error messages and confirmation prompts for destructive actions.
- [x] Consistent flags/config precedence (flags > env > file > defaults).

---

## M5 — Provisioning expansion (Proxmox + depth)

*Goal: more ways to get a disposable cluster, and deeper hardening.* Depends on:
nothing (Hetzner engine exists). Parallelizable with M1–M4.

### Proxmox provider
- [ ] Add a Proxmox VE provider to the pluggable provisioning engine (second provider after Hetzner).
- [ ] Provision Ubuntu VMs on Proxmox and bootstrap with kubeadm (same shape as Hetzner).
- [ ] Support preview / provision / job-progress / destroy for Proxmox.
- [ ] Read Proxmox credentials from the OS keychain.
- [ ] Write the kubeconfig locally; dispose cleanly on destroy.
- [ ] Keep the provider abstraction clean so further providers slot in.

### Hardening & provider depth
- [ ] Deepen variable hardening per module (relaxed/standard/hardened) across providers (FR-80).
- [ ] Harden kubeadm clusters appropriately at higher levels (audit, pod security, restrictive access).
- [ ] Provide region/size catalogs and indicative cost estimates per provider.
- [x] Validate provider tokens and give clear setup guidance.
- [ ] Exercise real provisioning end-to-end per provider (opt-in, funded).

---

## M6 — goose-player (guided progression)

*Goal: the player's personal localhost view — a focused, guided flow showing the
current point with contextual controls (FR-108), not fixed screens.* Depends on:
M2, M3, M4. Parallelizable with M7/M8.

### Shell & foundation
- [ ] App shell, routing, and the focused "current point" progression model.
- [ ] Theme (light default, dark option) and locale switching.
- [ ] Accessibility foundation (with M11) and low-bandwidth mode.
- [ ] Integrate the shared api/auth/ui packages and the daemon proxy.
- [ ] Live updates via SSE; reconnect/resume handling.

### Lobby & catalog
- [ ] Scenario library / catalog with entry requirements, length bands, difficulty, frames.
- [ ] Catalog filters (company, length, frame) and unlock-gate visibility.
- [ ] Joining and flock (group) formation; solo entry.
- [ ] Role selection and role-swap requests.
- [ ] Gathering entry (many flocks) where applicable.

### Story & briefings
- [ ] Mission briefings (company, characters, narrative) with the guide goose.
- [ ] Private/role-specific briefings and asymmetric information (FR-69).
- [ ] Current story beat / narration display (Honkbert), adaptive voice.
- [ ] Narrative beats, reveals, and cliffhangers.

### Objectives & progress
- [ ] Live mission tracker: done / next / what winning looks like.
- [ ] Secret objectives (visible only to their owner) and progress claiming.
- [ ] Personal/adaptive objectives for mixed-level tables (FR-24).
- [ ] Verification feedback driven by real cluster state.

### Player actions
- [ ] Declarations / findings / accusations (steer the story, never score alone).
- [ ] Hints (levels, usage) from the guide goose.
- [ ] Accusation votes and tally (hidden-saboteur endgame).
- [ ] Table talk (channels, role-only messages), mute/deleted handling.
- [ ] Abilities (request reports, narrative favors, one-time interventions, tool shortcuts).
- [ ] Mentorship (form, handoff, end) and mentoring rewards.
- [ ] Pre/post quizzes and debrief comprehension checks.
- [ ] Instructor feedback (where applicable).

### Vitals, career & debrief
- [ ] Read-only cluster vitals for players without their own dashboards.
- [ ] Career & rank progression, badges (~56 concept map), personal bests.
- [ ] Local/per-session leaderboards and standings.
- [ ] Debrief (after-action review, lessons, scores) per player and per flock; export both (FR-50).
- [ ] Replay / audit trail viewing and unmasking (race frames).
- [ ] Run comparison (parallel runs).
- [ ] Campaign continuity (scars, standings) and capstone snapshot/resume UX.

### Avatar & settings
- [ ] Role-based goose avatar using the 2D rig (with static fallback).
- [ ] Settings: language, theme, accessibility options.
- [ ] Data export / delete (FR-90).
- [ ] Spectator / instructor read-only view (FR-48).

---

## M7 — goose-stage (cinematic presentation)

*Goal: the shared, read-only, story-forward presentation for the big TV
(FR-109); host controls stay in the CLI.* Depends on: M2, M3. Parallelizable
with M6/M8.

- [ ] Cinematic narrative / story presentation (beats, narrator, mood).
- [ ] Objectives & progress overview for the table.
- [ ] Cluster vitals (colorblind-safe) read-only.
- [ ] The live 2D flock (rig) — many geese, performant (30+).
- [ ] Scores & leaderboard display.
- [ ] Chaos alerts / incident surfacing.
- [ ] Gathering view: many flocks, home territories, honks / mutual aid.
- [ ] Rich animation (GSAP) and mood transitions; theme light/dark.
- [ ] Low-bandwidth / compact mode for large displays.
- [ ] Read-only enforcement; live SSE updates with resume.
- [ ] Serve from the operator (embedded static build).

---

## M8 — goose-doc (docs + marketing site)

*Goal: documentation and showcase in one app, organized by feature/topic, each
page able to carry images/GIFs (FR-94/101/57).* Depends on: M6/M7 for media.
Parallelizable with M9–M12.

- [ ] Site shell and navigation organized by feature/topic.
- [ ] Getting started / installation / first game.
- [ ] Core gameplay, the core loop, and the verbs.
- [ ] Roles, modes/frames, scoring, and the goose.
- [ ] Curriculum & badge map; the launch catalog; companies & world.
- [ ] Sessions, clusters, provisioning, and readiness.
- [ ] Metrics (optional, anonymous) and data posture.
- [ ] Authoring guide: modules, chaos packs, roles, skins, scoring variants.
- [ ] Extension guide for the public `pkg/` surface.
- [ ] Media library: every feature/topic page can carry an image or GIF (fed by M14).
- [ ] Marketing/showcase pages; embed README GIFs.
- [ ] Localize docs (with M10).
- [ ] Serve from the operator (embedded static build).

---

## M9 — Engine & game-logic fidelity

*Goal: audit the implemented engines against the design and complete any
simplifications so behavior matches the agreed design.* Depends on: M2.
Parallelizable with M6–M8.

> For each item: compare current behavior to the cited design, then complete it.

- [x] Adaptive narrator: voice & hint directness scale with difficulty/chaos; cryptic/taunting at peak but **never false** (FR-59/65).
- [x] Misinformation layer depth: false clues, misleading logs, red herrings, goose propaganda (FR-19).
- [x] Goose defeat by counterplay → narrative shifts to finale & aftermath (FR-21).
- [x] Chaos economy fidelity: budget, escalation tiers, adaptive director reads performance (FR-20).
- [x] Co-op gathering ruleset: shared-fate objectives, the honk, mutual-aid scoring, accident-vs-grief adjudication (modes.md).
- [x] Full-contact races: interference scoring + investigable trail unmasking (FR-28).
- [x] Hidden-saboteur endgame mix: accusation vote, objective race, timed reveal + scoring (FR-27).
- [x] The Audit: audit result computed from the cluster's security posture.
- [x] Capstone: 4-day mechanics, cliffhangers, snapshot/resume, narrative scars restaged, adaptive difficulty, all frames across days (FR-107).
- [x] Solo auto-scaling depth: fewer parallel tasks, same story/verbs/ending quality (FR-25).
- [x] Adaptive personal objectives for mixed-level tables (FR-24).
- [x] Role abilities: interventions & tool shortcuts have real effects (FR-68).
- [x] Asymmetric information channels: private briefings, role-only cluster clues, secret objectives, narrator whispers (FR-69).
- [x] Scoring signal fidelity across all six dimensions (speed/correctness/cost/style/learning/teamwork), 0–100, module-weighted (FR-30/70).
- [x] Learning evidence completeness: verified-play badges, comprehension checks, quizzes, retention/replay signals, instructor feedback (FR-51).
- [x] Replayability levers: varied chaos, role rotation, saboteur rotation, difficulty modifiers, branching paths, score chasing (FR-44).
- [x] Monitoring is the scoring authority; declarations alone never earn points (FR-31).
- [x] Every run leaves a reconstructable replay audit trail (FR-32).
- [x] No hard fail: scored objectives, endings reflect what happened, debrief shows what slipped (FR-34).

---

## M10 — Localization (all six languages)

*Goal: ship English, German, French, Spanish, Traditional Chinese, Simplified
Chinese (FR-98/NFR-2).* Depends on: M6/M7/M8. Parallelizable with M11.

- [ ] Author all UI strings for goose-player in the six languages.
- [ ] Author all UI strings for goose-stage in the six languages.
- [ ] Author all goose-doc pages in the six languages.
- [ ] Localize CLI user-facing strings.
- [ ] Localize narrative content (briefings, hints, debriefs, company fiction) via Accept-Language.
- [ ] Complete the Paraglide pipeline and locale switching across apps.
- [ ] Verify Accept-Language negotiation end-to-end (API → web).
- [ ] Set up the community translation workflow/docs so translations stay maintainable.
- [ ] Language selection persisted in the local profile.

---

## M11 — Accessibility (NFR-1)

*Goal: the game is playable and readable by everyone.* Depends on: M6/M7/M8.
Parallelizable with M10.

- [ ] Colorblind-safe cluster vitals.
- [ ] Screen-reader-friendly story layer.
- [ ] Keyboard-only browser play.
- [ ] Readable typography with dyslexia-friendly options.
- [ ] Low-bandwidth mode (compact views, sparse fields, SSE topic filtering).
- [ ] Static goose fallback preserves accessibility (rig animation off).
- [ ] Accessibility audit across all three apps; fix gaps.
- [ ] Respect reduced-motion preferences for rich animation.

---

## M12 — Community content & extension ecosystem

*Goal: people can expand goose, and community content is validated and published
to an open library (FR-45/46/99).* Depends on: M4, M8. Parallelizable with
M10/M11.

- [ ] Content-source UX: point goose at other repos, sync, list (CLI + web).
- [ ] Automated validation pipeline for community content (modules, chaos packs, roles, skins, scoring variants).
- [ ] Publish validated community content to an open library.
- [ ] Authoring templates for each content type.
- [ ] Authoring documentation (with M8).
- [ ] Stabilize and document the public `pkg/` extension surface (semver, backward compatibility).
- [ ] Ensure official content stays in-repo and community repos load cleanly.
- [ ] Content validation surfaced in the CLI (`goose content validate`) and `/local/content/validate`.

---

## M13 — Quality, playtests & performance

*Goal: prove the game works end-to-end and is fun/balanced at every table size.*
Depends on: M2, M6, M7, M9. Runs late.

### Automated testing
- [ ] Local kind/k3d cluster e2e in CI: provision → deploy → join → play → verify → debrief → dispose (no cloud cost).
- [ ] Opt-in real-Hetzner e2e (funded token) exercising real provisioning.
- [ ] Opt-in real-Proxmox e2e where infrastructure is available.
- [ ] Expand operator engine/integration tests to cover the fidelity work (M9).
- [ ] Web unit/component tests for all three apps.
- [ ] CLI e2e beyond the current smoke tests.
- [ ] Keep codegen drift checks (API + DB) green in CI.

### Playtests & balance
- [ ] Structured playtest: solo (auto-scaled) for each launch module.
- [ ] Structured playtest: flock (5–12) co-op for each module.
- [ ] Structured playtest: hidden-saboteur and race frames.
- [ ] Structured playtest: gathering (12–30+, many flocks) co-op ruleset.
- [ ] Playtest the 4-day capstone arc (cliffhangers, snapshot/resume).
- [ ] Tune chaos budget / escalation / adaptive director from playtest + metrics.
- [ ] Verify gentle unlock gating and mixed-level contribution.

### Performance & scale
- [ ] Gathering-scale performance: many flocks on one cluster, 12–30+ players.
- [ ] 2D flock rendering performance (30+ geese) on stage.
- [ ] SSE/event throughput and low-bandwidth behavior under load.
- [ ] Metrics-driven tuning loop (anonymous usage → balance improvements).

---

## M14 — Marketing recordings & media

*Goal: record real gameplay (terminal + web) and use it to show the tool
(FR-55/57) — a core requirement.* Depends on: M6, M7, M13. Runs late.

- [ ] VHS tape-driven terminal captures of real CLI gameplay (reproducible).
- [ ] Browser session recording (e.g., Playwright video) of goose-stage and goose-player in real play.
- [ ] A full gameplay reel — terminal + web together, end to end.
- [ ] Per-feature clips: chaos, deduction, scoring, the 2D geese, the CLI.
- [ ] README GIFs (animated captures) and a banner/logo.
- [ ] Recordings built against the example companies (real apps, real problems).
- [ ] Documentation media library in goose-doc fed by the recordings.
- [ ] Replace README placeholder assets with real media.

---

## M15 — Release engineering & v1.0

*Goal: milestone-based releases culminating in the complete designed v1
(FR-102/97).* Depends on: all. Last.

- [ ] Define milestone tags (playable v0.x → complete v1.0) and tag releases.
- [ ] Publish operator + example-app images to ghcr.io on release.
- [ ] Ensure `task embed` runs before release builds (GoReleaser before-hook, CI).
- [ ] Cross-platform builds/archives via GoReleaser; verify install paths.
- [ ] Installation & upgrade documentation; version compatibility matrix.
- [ ] Complete CI: API lint/bundle/codegen drift, Go lint/test/build/e2e, web install/check/lint/test/build.
- [ ] Refresh stale docs (development.md reflects implemented features; open-questions refinements resolved).
- [ ] Complete the README (real media, accurate quickstart, license clarity).
- [ ] v1 launch checklist: every design round complete, all launch content playable, all six languages, accessibility pass, recordings published.
- [ ] Confirm the free game is unrestricted (personal, groups, companies, education, instructor-led).

---

## Cross-cutting reminders (apply to every milestone)

- **Official SDKs & existing libraries first** — do not hand-roll what a library provides (architecture guiding principle).
- **The cluster is the source of truth** — monitoring verifies; declarations steer the story but never score alone.
- **The browser is presentation only** — operating happens in the player's own tools; the game is tool-agnostic.
- **No hard fail** — every run ends in a debrief with lessons.
- **Secrets in the OS keychain; minimal, user-deletable data; anonymous metrics only.**
- **Keep `pkg/` a stable public contract; `internal/` private.**
- **Match existing structure, naming, and patterns; keep build/test/lint/codegen green.**