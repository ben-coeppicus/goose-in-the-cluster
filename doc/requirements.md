# Core Requirements

Status: **Agreed** (Batch 6, revision round 1, final review, architecture
round 1)

The consolidated requirements of GOOSE: In the Cluster, distilled from
decision log #1–168. These state **what the game must do and be**.
Architecture and stack choices are recorded as the owner directs them.

## Functional requirements

### Entry & setup

- **FR-1** Every player installs the goose CLI locally; it is the entry
  point to the game.
- **FR-2** From the CLI, a player joins an existing session or creates a new
  one.
- **FR-3** Creating a session requires picking a cluster; the goose CLI
  deploys the goose-operator into that cluster.
- **FR-4** The goose-operator holds the actual game and serves two web apps:
  goose-stage (the shared presentation everyone can see, usually on a big
  TV) and goose-doc (the documentation of the project and product).
- **FR-5** Once the operator is set up and installed, players join the
  session with goose. Joining starts a background process on the player's
  machine that keeps them interactively live with the game and serves
  goose-player, their personal web view, locally on localhost.
- **FR-6** Before play begins, goose checks locally that the player is ready
  (connection, tools, access).
- **FR-7** All web apps are static builds, embedded into the binaries that
  serve them.
- **FR-8** Two cluster paths are supported: bring your own, or a fresh
  disposable cluster provisioned by the game (Hetzner as initial provider).
- **FR-9** Bring-your-own requires an explicit confirmation that the cluster
  is disposable and may be destroyed.
- **FR-10** On a brought cluster, the game stages an isolated play area and
  stays inside it.
- **FR-11** A dry-run preview shows what a module will touch before anything
  is connected.
- **FR-12** The game requires a high-privilege service account on the play
  cluster so it can stage, monitor, and run modules without restriction.
  The isolated play area is a boundary of behavior, not of permission.
- **FR-13** Every scenario starts from a clean slate; anything goes, full
  reset. The cluster is expendable.

### Presentation layer

- **FR-14** The browser is the presentation layer only. It carries: story &
  briefings, objectives & progress, cluster vitals, hints & debrief, lobby &
  catalog, and table talk. goose-player runs locally on localhost; the
  operator serves goose-stage and goose-doc from the cluster.
- **FR-15** Operating happens in the players' own tools. The game is
  tool-agnostic: kubectl, k9s, Lens, scripts, anything.

### Story & truth

- **FR-16** The cluster is fully monitored and tracked; real cluster state
  is the source of truth for operational objectives.
- **FR-17** Players can provide information (findings, deductions,
  accusations, choices) that adds narrative context and steers the story.
- **FR-18** The story engine blends scripted beats, clockwork chaos, a
  reactive goose, and reactions to player choices.
- **FR-19** The chaos goose reaches four layers: workload mischief,
  infrastructure chaos, security breaches, and misinformation.
- **FR-20** The goose is governed by a chaos budget, escalation tiers, and
  an adaptive director that reads player performance.
- **FR-21** The goose can be defeated by counterplay within a module. Defeat
  is a story beat: the narrative shifts to its finale and aftermath.

### Roles & the table

- **FR-22** Roles change information, permissions, and abilities.
  Permissions are enforced by the cluster itself.
- **FR-23** The launch roster: on-call/SRE, developer, security,
  observability, network, release/CI, lead/manager, and intern geese.
- **FR-24** Mixed-level tables are supported by role-based difficulty,
  mentor mechanics, adaptive objectives, and open contribution.
- **FR-25** Group modules auto-scale for solo play: fewer parallel tasks,
  same story, same verbs.

### Modes & competition

- **FR-26** Five competitive frames are supported: co-op vs the goose,
  hidden saboteur, parallel runs, race on shared cluster, scored mastery.
  Modules declare their frame(s).
- **FR-27** Hidden-saboteur play uses public evidence plus secret objectives;
  nothing is masked. Endgames mix accusation vote, objective race, and timed
  reveal with scoring, per module.
- **FR-28** Full-contact races allow interference; actions leave an
  investigable trail that players can unmask during play, and scoring
  reflects interference.
- **FR-29** Gatherings (12–30+ players) run as many flocks on one cluster.
  Co-op gatherings follow the ruleset in modes.md.

### Scoring & fair play

- **FR-30** Scoring spans six dimensions: speed, correctness & quality, cost
  efficiency, style & creativity, learning milestones, teamwork. Modules
  weight them.
- **FR-31** Monitoring is the scoring authority; declarations alone never
  earn points.
- **FR-32** Every run leaves a replay audit trail reconstructable at debrief.
- **FR-33** Hosts can adjudicate disputes and adjust results.

### Failure & endings

- **FR-34** There is no hard fail. Objectives are scored; endings reflect
  what happened; the debrief shows what slipped and why.

### Progression

- **FR-35** Between sessions, players keep: career & role unlocks, scores &
  leaderboards, mastery badges, and unlockable modules. The cluster never
  persists.
- **FR-36** Unlock gates: mastery badges, score thresholds, campaign
  completion. Introductory content is always open.
- **FR-37** The catalog is an anthology by default, with optional connected
  campaigns.
- **FR-38** Campaigns carry story & characters, career & unlocks, narrative
  scars (restaged each module), and scores & standings — never live cluster
  state.
- **FR-39** Length bands: short (15–30 min), medium (30–60), long (60–120),
  epic (multi-session), and the capstone: one continuous four-day saga
  covering the full scope, with cliffhangers between sessions.

### Content

- **FR-40** Every module declares: player count range, assumed knowledge,
  recommended roles, time budget, cluster path, difficulty rating.
- **FR-41** Difficulty is tuned along five knobs: concept tier, chaos
  intensity, time pressure, information scarcity, coordination complexity.
- **FR-42** Curriculum is story-driven emergence; mastery badges record
  which concepts were demonstrated; the capstone guarantees full coverage.
- **FR-43** First-time players enter through a cold-open incident: small,
  survivable, hints on tap, no tutorial wall.
- **FR-44** Replay supports varied chaos, role rotation, saboteur rotation,
  difficulty modifiers, branching paths, and score chasing.
- **FR-45** Community authors can create full modules, chaos incident packs,
  character roles, settings & skins, and scoring variants.
- **FR-46** Content distribution is repo-based: official modules live in
  this repository; goose can be pointed at other repositories for more.

### Facilitation & running

- **FR-47** Modules run automated by default (the goose-master); a human
  host can take the wheel at any time.
- **FR-48** A read-only spectator view serves instructors and observers.
- **FR-49** Host controls include pausing, skipping beats, tuning chaos, and
  helping struggling flocks.
- **FR-50** Debrief reports are exportable per player and per flock.

### Proving learning

- **FR-51** Learning evidence combines: badges from verified play, debrief
  comprehension checks, optional pre/post quizzes, retention & replay
  signals, and instructor feedback.

### Usage metrics

- **FR-52** The game supports optional usage metrics gathering and sending,
  used to improve the game. Metrics are never required to play. The choice
  is a forced choice at every setup of the goose-operator — no default;
  setup must answer yes or no before continuing. The destination is
  pluggable by the owner. Metrics are anonymous only (no personal
  identifiers) and may cover gameplay events, learning signals, and setup &
  environment.

### Architecture & extension (architecture round)

- **FR-53** The game's HTTP API is defined as an OpenAPI 3.1 specification
  under api/, consumed by the web apps, the CLI/background process, the
  operator, and extension authors. Multi-file source (root + per-area paths
  + shared schemas) with a bundled single-file artifact via Redocly; live
  events are server-sent event endpoints with shared event schemas.
- **FR-54** pkg/ defines the complete public extension surface — everything
  an outsider needs to expand goose: modules, chaos packs, roles, scoring
  variants, skins, content sources, metrics collectors, and event types
  (pkg/module, pkg/chaos, pkg/role, pkg/scoring, pkg/skin, pkg/content,
  pkg/metrics, pkg/events). pkg/ is a stable, versioned public API;
  internal/ stays private.
- **FR-55** Marketing recording is a core requirement: both the terminal
  and the web apps are recorded in a real game, and the footage is used to
  show the tool's capabilities. Terminal captures are reproducible (VHS);
  web sessions are recorded during real play. Required deliverables: a full
  gameplay reel, per-feature clips, and README GIFs.
- **FR-56** The project ships example companies with example applications
  and realistic problems, used by modules and marketing to show off "real"
  applications. Launch set: three starter companies across different
  domains, living in content/.
- **FR-57** Documentation media: in goose-doc, every feature, topic, and
  specific can carry an image or GIF for showcasing. The gameplay
  recordings feed this media library.

### World & content (C1)

- **FR-58** Example applications are fully working, deployable services that
  generate realistic, functioning data (traffic, records, telemetry, events)
  on a schedule, so the cluster feels alive and monitoring reads real
  signals.
- **FR-59** Adaptive narrator: the guide goose's voice and hint directness
  scale with session difficulty and chaos — warm and clear when calm,
  increasingly cryptic, taunting, and chaotic as pressure rises.
- **FR-60** Player geese use role-based appearance: each role has a distinct
  flat-vector look, rendered as code-defined SVG with the static fallback.
- **FR-61** The launch world is three standalone companies (e-commerce /
  retail, IoT / manufacturing, healthcare), each with a full cast of named
  goose characters, an org chart, and internal politics.
- **FR-62** The guide goose and the chaos goose are two distinct characters;
  the chaos goose is a mischievous trickster. The world's tone is dry office
  satire.

### Curriculum & launch catalog (C2)

- **FR-63** Launch content is the cold open (a crash-looping pod, always
  open) + three modules (one per company, balanced across short/medium/long)
  + the 4-day capstone. The first module is the Honkart night-outage mystery.
- **FR-64** The concept/mastery-badge map is fine-grained (~56 concepts across
  seven domains plus cross-cutting skills); the capstone guarantees full
  coverage.
- **FR-65** Adaptive-narrator fairness boundary: even at peak chaos the guide
  is cryptic and taunting but never states anything false.
- **FR-66** The capstone is set at a new mega-company built for the saga, not
  one of the three standalone companies.

### Roles, scoring & progression detail (C4)

- **FR-67** Role permissions map to real cluster access via predefined RBAC
  templates (a Role/ClusterRole per role) staged by the game; the cluster
  enforces them.
- **FR-68** Roles grant four ability kinds beyond cluster access: request
  reports, narrative favors, one-time interventions, and tool shortcuts.
- **FR-69** Asymmetric role information reaches players via private
  briefings, role-only cluster clues, secret objectives, and role-specific
  narrator whispers.
- **FR-70** Each of the six scoring dimensions is scored 0–100; modules weight
  them.
- **FR-71** The free game keeps local and per-session leaderboards and
  personal bests; central/global leaderboards are a commercial-edition
  feature.
- **FR-72** Player careers progress through goose ranks (Intern up to Chief
  Goose).
- **FR-73** Mentoring earns teamwork points, badge progress, and career
  reputation; both mentor and learner benefit.
- **FR-74** Unlock gating is gentle — easy to progress, gates rarely block;
  introductory content is always open.

### Sessions & cluster lifecycle (S1)

- **FR-75** One session per cluster; the goose-operator is the session.
- **FR-76** Sessions are persistent until the creator ends them; players come
  and go.
- **FR-77** A disconnected player's seat, state, and role are held; they
  auto-rejoin seamlessly.
- **FR-78** Ending a session removes the operator and disposes a provisioned
  cluster.
- **FR-79** Provisioning uses the player's own Hetzner token; the player pays
  for their cluster.
- **FR-80** Provisioned clusters are Ubuntu VMs built with kubeadm, with a
  variable hardening level chosen per module to match what it teaches.
- **FR-81** Bring-your-own supports any conformant Kubernetes.
- **FR-82** Readiness checks before play: cluster reachable, credentials &
  permissions work, a tool present, version compatible.

### Identity, security & data (S2)

- **FR-83** Player identity is local-bound by default; the operator can
  optionally be configured with an OIDC provider for login, giving a
  production feel and a shared identity usable by the example services.
- **FR-84** Career, badges, and scores are held by the operator during a
  session and persisted back to the local-bound profile so they survive
  session teardown.
- **FR-85** Players join a session via a session code/link.
- **FR-86** goose-player runs on localhost; the operator is reached via
  port-forward/tunnel.
- **FR-87** The game's service account is cluster-admin; the isolated play
  area is a boundary of behavior, not permission.
- **FR-88** Per-player identities carry their role's RBAC rights (local or
  OIDC-backed).
- **FR-89** Secrets (Hetzner token, session tokens) are stored in the OS
  keychain.
- **FR-90** Data retention is minimal and user-deletable.

### API & UX surfaces (S3)

- **FR-91** The OpenAPI spec covers eight resource areas: sessions, modules &
  content, story & events, objectives & scoring, players & roles, cluster &
  staging, metrics, and auth & identity.
- **FR-92** The goose CLI command groups are: session, doctor, content,
  config, operator, metrics.
- **FR-93** The goose CLI commands stay scriptable; a bare `goose` on a terminal
  opens an interactive guided launcher (Charm v2: Bubble Tea, huh, Lip Gloss).
  Charm v2 is also used for styled output, logging, and terminal rendering.
- **FR-94** goose-doc is organized by feature/topic, each page able to carry
  images and GIFs.
- **FR-95** goose-stage is read-only; host controls live in the goose CLI.
  (goose-player and goose-stage design is specified in FR-108–111.)

### Product, release & community (P1)

- **FR-96** The commercial edition's specific feature set is defined
  separately by bcp-education and is out of scope for this design; the base
  game remains free.
- **FR-97** v1 ships the complete designed experience; all design rounds are
  completed before release.
- **FR-98** Localization is community-translated via the repo across the six
  launch languages.
- **FR-99** Community content is automatically validated and published to an
  open library.
- **FR-100** Module quality is ensured by automated objective verification,
  playtest sessions, community feedback, and metrics-driven tuning.
- **FR-101** goose-doc doubles as the marketing presence/site.
- **FR-102** Releases are milestone-based (tagged versions at milestones).

### Company content (C5)

- **FR-103** Each company ships 3–4 fully working applications with built-in
  scheduled data generators; architecture style is mixed per company.
- **FR-104** Each company has a problem catalog of 8–12 incidents and a full
  cast of 3–5 key goose characters.
- **FR-105** Difficulty is an ordered progression (Featherworks → Honkart →
  St. Gander's); each company leans to a teaching domain (workloads/resources,
  networking/delivery, security respectively).

### Remaining launch modules (C6)

- **FR-106** The cold open is a guided crash-looping-pod tutorial in a neutral
  onboarding space (Honkbert walks the player through). Fleet Fever is a
  co-op telemetry-flood/OOM incident at Featherworks. The Audit is a co-op
  leaked-secret + over-permissive-RBAC containment at St. Gander's that ends
  by passing the privacy audit.

### Capstone (C7)

- **FR-107** The capstone is the GaggleCorp Incident: a conglomerate,
  flock-scale (5–12), full-day immersive sessions, adaptive difficulty, all
  five frames across four days, climaxing in a cascading multi-system outage;
  one continuous saga with cliffhangers, exercising all ~56 concepts.

### UX surfaces (UX1)

- **FR-108** goose-player is a guided progression (focused flow), not fixed
  screens: it always shows the current point with contextual controls and
  features, and the player's role-based goose avatar.
- **FR-109** goose-stage is a cinematic, story-forward, read-only presentation
  showing narrative, objectives/progress, cluster vitals, the live 2D flock,
  scores/leaderboard, and chaos alerts.
- **FR-110** The 2D geese appear as the flock on stage and as the player's
  avatar in goose-player.
- **FR-111** Theme is light default with a dark option (daisyUI); rich
  animation with live updates.
- **FR-112** Provisioning uses Pulumi directly in the goose CLI (Pulumi Go
  SDK / Automation API + Hetzner provider); no hand-rolled provisioning.

## Non-functional requirements

- **NFR-1 Accessibility:** colorblind-safe vitals; screen-reader-friendly
  story layer; keyboard-only browser play; readable typography with
  dyslexia-friendly options; a low-bandwidth mode.
- **NFR-2 Language:** six launch languages — English, German, French,
  Spanish, Traditional Chinese, Simplified Chinese.
- **NFR-3 Safety:** the BYO safeguards (FR-9–11) are mandatory, not optional;
  full reset guarantees no session leaves lasting damage.
- **NFR-4 Openness:** the game is free and open source; community content
  remains open and shareable.
- **NFR-5 Web stack:** Svelte + SvelteKit, TypeScript, daisyUI (on Tailwind
  CSS), Lucide icons; static builds embedded into their binaries.
- **NFR-6 Go stack:** the full Charm v2 ecosystem (Bubble Tea, Bubbles,
  Lip Gloss, Log — all v2) for the terminal and logging; Cobra + Viper for
  the CLI and configuration.
- **NFR-7 2D geese:** the flat-vector goose rig is rendered live in the web
  apps as code-defined SVG (CSS mood loops + GSAP), with a graceful static
  fallback preserving the low-bandwidth and accessibility requirements.
- **NFR-8 Official SDKs & existing libraries:** always use official SDKs and
  established Go libraries, and existing Svelte/web libraries. No custom
  implementations without a specific reason.

## License & commercial edition

Supersedes the earlier license model (decisions #51–52), clarified in
architecture round 1 (#73).

- **The base game is always free** and open source — unrestricted for
  personal use, groups, companies, and education, **including
  instructor-led use**.
- **bcp-education provides a commercial edition** with extra features and
  central management.
- bcp-education holds the **sole right** to the commercial edition;
  licenses are bought from bcp-education. The only paid product is the
  commercial edition.
