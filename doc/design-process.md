# Design Process — GOOSE: In the Cluster

How we work out the game together. This document is the map; the design itself
lives in the documents below.

## Ground rules

- Everything we produce is clean, simple markdown. No code, no code examples.
- We describe **what the game is and why**. Architecture and stack choices
  are recorded as the owner directs them, at the decision level.
- Decisions are made in batches of questions, then reviewed, then locked.
- Anything undecided goes to the open-questions log, not into a design doc.

## The loop

1. **Batch** — a themed set of questions is asked (foundations first, then
   gameplay, then modes, then requirements, then architecture).
2. **Draft** — answers are written up into the matching design document.
3. **Review** — the draft is presented with a short summary of what was
   decided, what was assumed, and what is still open.
4. **Revise or lock** — feedback is folded in; the document status moves
   from `Draft` to `Agreed`. Locked documents only change through a new
   review round.

## Batch plan

| Batch | Theme | Feeds document | State |
|-------|-------|----------------|-------|
| 1 | Vision & foundations: audience, goals, scope, tone, the goose | vision | Done |
| 2 | Core gameplay: the loop, mechanics, cluster fidelity, win & loss | core-gameplay | Done |
| 3 | Solo & group play: modes, roles, cooperation vs. competition | modes | Done |
| 4 | Progression & content: difficulty, curriculum, scenario structure | progression-content | Done |
| 5 | Gameplay details: goose economy, saboteur endgame, roles, campaigns, replay | core-gameplay / modes / progression-content revisions | Done |
| 6 | Requirements consolidation: functional & non-functional needs | requirements | Done |
| Arch 1 | Architecture: stack, animation, OpenAPI layout, pkg/ surface, marketing, commercial edition, example companies | architecture | Done |

### Completion phase — working out everything else

| Round | Theme | Feeds document | State |
|-------|-------|----------------|-------|
| C1 | World & content foundations: example companies, goose personas, tone, player identity | content | In review |
| C2 | Modules & curriculum: first module, launch catalog, cold open, concept/badge map, capstone outline | content / curriculum / progression-content | In review |
| C3 | First module end-to-end: the Honkart night-outage mystery | content / curriculum / modules | In review |
| C4 | Roles, scoring & progression: per-role detail, scoring scales, leaderboards, career/unlocks | modes / progression-content | Done |
| S1 | Sessions & cluster lifecycle: session model, operator lifecycle, provisioning, BYO matrix, readiness | core-gameplay / architecture | Done |
| S2 | Identity, security & data: profiles, auth, RBAC, exposure, storage, privacy | requirements / architecture | Done |
| S3 | API & UX surfaces: OpenAPI areas, CLI/TUI, web screens, stage mode | architecture | Done |
| P1 | Product, release & community: free/commercial split, v1 cut, localization, contribution, playtesting, marketing | requirements / architecture | Done |
| C5 | Company content: casts, applications, problem catalogs for all three companies | content / companies / modules | Done |
| C6 | Remaining launch modules: cold open, Fleet Fever, The Audit end-to-end | modules | Done |
| C7 | Capstone: GaggleCorp 4-day saga detail | modules / curriculum | Done |
| UX1 | Deferred screens: goose-player and goose-stage design | architecture | Done |

**Revision round 1** applied owner feedback: unnumbered document names, the
system shape (goose CLI, goose-operator, local background process, embedded
static web apps), and optional usage metrics. The **final review** named the
three web apps, settled metrics behavior and goose defeat, adopted the co-op
gathering ruleset, fixed the six launch languages, and locked the game
design. **Architecture round 1** confirmed the stack, animation, API layout,
extension surface, marketing deliverables, commercial model, and example
companies. The **completion phase** (C1–C7 content, S1–S3 systems, P1
product, UX1 screens) worked out everything else, and the **final lock**
(#166) moved every document to Agreed. The design is complete; the parking
lot is empty.

## Document map

| File | Contents | Status |
|------|----------|--------|
| design-process.md | This process | Agreed |
| vision.md | Audience, learning goals, scope, tone, the goose | Agreed |
| core-gameplay.md | Core loop, system shape, mechanics, win/loss | Agreed |
| modes.md | Solo and group play, roles, dynamics | Agreed |
| progression-content.md | Progression, difficulty, content structure | Agreed |
| requirements.md | Consolidated core requirements | Agreed |
| architecture.md | Stack, API layout, pkg/ surface, marketing, commercial, examples | Agreed |
| content.md | World & content foundations: companies, geese, tone, identity | Agreed |
| curriculum.md | Concept/badge map, launch catalog, capstone outline | Agreed |
| modules.md | All five launch adventures end-to-end | Agreed |
| companies.md | Company casts, applications, problem catalogs | Agreed |
| open-questions.md | Parking lot for undecided items | Living — empty |

## Decision log

Every locked decision is recorded here with its batch number, so later
changes can be traced back to the round that made them.

| # | Batch | Decision | Date |
|---|-------|----------|------|
| 0 | — | Process established | 2026-12-18 |
| 1 | 1 | Anchor audience: mixed-level groups; per-player scaling is a first-class design problem | 2026-12-19 |
| 2 | 1 | Learning outcomes: explain concepts, operate a cluster, handle incidents; certification prep is not a v1 goal | 2026-12-19 |
| 3 | 1 | v1 scope: core Kubernetes plus DevSecOps/security, CI/CD & GitOps, observability, networking & traffic, containers & Linux basics | 2026-12-19 |
| 4 | 1 | Real cluster play: the cluster is the game board; the browser is presentation only; players operate with their own tools (kubectl, k9s, Lens, anything) | 2026-12-19 |
| 5 | 1 | Solo and group play are equal from day one; one core loop serves both | 2026-12-19 |
| 6 | 1 | The scenario is the unit of play: a D&D-style adventure module with a story, a length, and entry requirements | 2026-12-19 |
| 7 | 1 | All characters are geese; the goose is chaos agent, rival, guide/mascot, and playable saboteur; players take character roles with missions | 2026-12-19 |
| 8 | 2 | Cluster paths: bring your own cluster, or the game provisions a fresh disposable one (Hetzner as initial cloud provider) | 2026-12-19 |
| 9 | 2 | Stakes: anything goes, full reset — destruction is allowed and expected; every scenario starts clean | 2026-12-19 |
| 10 | 2 | Browser carries: story & briefings, objectives & progress, cluster vitals, hints & debrief, lobby & catalog, table talk | 2026-12-19 |
| 11 | 2 | Truth model: the cluster is fully monitored and tracked; player-provided information adds narrative context | 2026-12-19 |
| 12 | 2 | Story engine is a blend: scripted beats + clockwork chaos + reactive goose + reactions to player choices | 2026-12-19 |
| 13 | 2 | All four verbs are core: investigate & deduce, fix & restore, build & ship, harden & defend; modules mix them | 2026-12-19 |
| 14 | 2 | Failure is partial success: no hard fail; objectives scored; debrief shows what slipped | 2026-12-19 |
| 15 | 2 | All five competition frames supported: co-op vs the goose, hidden saboteur, parallel runs, race on shared cluster, scored mastery | 2026-12-19 |
| 16 | 3 | Roles change information, permissions, and abilities — mechanically meaningful, not just flavor | 2026-12-19 |
| 17 | 3 | Mixed-level scaling uses all four mechanisms: role-based difficulty, mentor mechanics, adaptive objectives, open contribution | 2026-12-19 |
| 18 | 3 | The chaos goose reaches four layers: workload mischief, infrastructure chaos, security breaches, misinformation | 2026-12-19 |
| 19 | 3 | Saboteur secrecy: public evidence + secret objectives — nothing masked; deduction interprets what everyone can see | 2026-12-19 |
| 20 | 3 | Solo play: modules auto-scale down — fewer parallel tasks, same story and verbs | 2026-12-19 |
| 21 | 3 | Shared-cluster races are full contact: interference is legal, but monitoring attributes who did what and scoring reflects it | 2026-12-19 |
| 22 | 3 | Scoring spans six dimensions: speed, correctness & quality, cost efficiency, style & creativity, learning milestones, teamwork | 2026-12-19 |
| 23 | 3 | Modules run automated by default (goose-master); an optional human host can take the wheel | 2026-12-19 |
| 24 | 4 | Flock size bands: solo (1), the flock (5–12), the gathering (12–30+) | 2026-12-19 |
| 25 | 4 | Catalog: anthology by default, with optional connected campaigns | 2026-12-19 |
| 26 | 4 | Player persistence: career & role unlocks, scores & leaderboards, mastery badges, unlockable modules; the cluster always resets | 2026-12-19 |
| 27 | 4 | Module declaration: player count range, assumed knowledge, recommended roles, time budget, cluster path, difficulty rating | 2026-12-19 |
| 28 | 4 | Length bands: short 15–30 min, medium 30–60, long 60–120, epic multi-session; capstone is a 4-day epic covering the full scope | 2026-12-19 |
| 29 | 4 | Difficulty knobs: concept tier, chaos intensity, time pressure, information scarcity, coordination complexity | 2026-12-19 |
| 30 | 4 | Curriculum: story-driven emergence — concepts appear where the narrative needs them; mastery badges record coverage | 2026-12-19 |
| 31 | 4 | Onboarding: cold-open incident — a small survivable crisis with hints on tap, no tutorial wall | 2026-12-19 |
| 32 | 4 | Community authoring: full modules, chaos incident packs, character roles, settings & skins, scoring variants | 2026-12-19 |
| 33 | 5 | Goose economy: chaos budget + escalation tiers + adaptive director; the goose can be defeated by counterplay | 2026-12-19 |
| 34 | 5 | Saboteur endgame is a per-module mix of accusation vote, objective race, and timed reveal + scoring | 2026-12-19 |
| 35 | 5 | Full-contact attribution: an investigable trail — actions can be unmasked through investigation during play | 2026-12-19 |
| 36 | 5 | Launch roster: on-call/SRE, developer, security, observability, network, release/CI, lead/manager, and intern geese | 2026-12-19 |
| 37 | 5 | Campaign continuity: story & characters, career & unlocks, narrative scars (restaged each module), scores & standings | 2026-12-19 |
| 38 | 5 | Gatherings (12–30+): many flocks on one cluster | 2026-12-19 |
| 39 | 5 | Unlock gates: mastery badges, score thresholds, campaign completion; introductory content always open | 2026-12-19 |
| 40 | 5 | Replayability: varied chaos, role rotation, saboteur rotation, difficulty modifiers, branching paths, score chasing | 2026-12-19 |
| 41 | 5 | Capstone epic: one continuous four-day saga with cliffhangers between sessions | 2026-12-19 |
| 42 | 6 | BYO safety: explicit stakes confirmation + isolated play area + dry-run preview | 2026-12-19 |
| 43 | 6 | The game requires a high-privilege service account on the play cluster to stage, monitor, and run modules | 2026-12-19 |
| 44 | 6 | Entry: the player installs and runs goose locally, joins or creates a game on a chosen cluster; goose checks player readiness locally | 2026-12-19 |
| 45 | 6 | Content distribution is repo-based: official modules in this repo; goose can point at other repos for more | 2026-12-19 |
| 46 | 6 | Fair play: monitoring is the scoring authority; replay audit trail; host adjudication | 2026-12-19 |
| 47 | 6 | Facilitation: spectator view, host controls, exportable debrief reports | 2026-12-19 |
| 48 | 6 | Accessibility: colorblind-safe vitals, screen-reader-friendly story layer, keyboard-only browser play, readable typography, low-bandwidth mode | 2026-12-19 |
| 49 | 6 | Language: English plus a few launch languages | 2026-12-19 |
| 50 | 6 | Learning evidence: badges from verified play, debrief comprehension checks, optional pre/post quizzes, retention & replay signals, instructor feedback | 2026-12-19 |
| 51 | 6 | License intent: free for personal and self-organized group learning (incl. in companies, no instructor); cheap license required for instructor-led and commercial use, to support development (superseded by #68, #73) | 2026-12-19 |
| 52 | Final review | License intent reading confirmed by owner; documents held in Draft pending owner feedback before lock (model later superseded by #68, #73) | 2026-12-19 |
| 53 | Revision 1 | Design documents renamed to unnumbered filenames; titles de-numbered | 2026-12-19 |
| 54 | Revision 1 | System shape: goose CLI per player (join/create sessions); creator picks the cluster; CLI deploys the goose-operator, which holds the game and serves the stage and doc web apps; joining starts a local background process and serves the player web app on localhost; readiness checked locally; all web apps static and embedded in their binaries | 2026-12-19 |
| 55 | Revision 1 | Optional usage metrics gathering and sending, configured at every goose-operator setup, with a pluggable destination, to improve the game | 2026-12-19 |
| 56 | Final review | Three web apps named: goose-stage (shared presentation, usually on a big TV), goose-doc (project and product documentation), goose-player (personal local view on localhost) | 2026-12-19 |
| 57 | Final review | Metrics: forced choice at every operator setup (no default); anonymous only; may include gameplay events, learning signals, setup & environment | 2026-12-19 |
| 58 | Final review | Defeating the goose mid-module is a story beat: the narrative shifts to its finale and aftermath | 2026-12-19 |
| 59 | Final review | Co-op gathering ruleset proposed (six rules in modes.md), pending owner confirmation | 2026-12-19 |
| 60 | Final review | All design documents locked as Agreed; only the proposed co-op ruleset and launch-language choice remain open | 2026-12-19 |
| 61 | Final review | Co-op gathering ruleset adopted as proposed (six rules in modes.md); design fully locked except launch-language choice | 2026-12-19 |
| 62 | Final review | Launch languages fixed: English, German, French, Spanish, Traditional Chinese, Simplified Chinese; parking lot empty | 2026-12-19 |
| 63 | Arch 1 | Web stack: Svelte + SvelteKit, TypeScript, daisyUI (on Tailwind CSS), Lucide icons; static builds embedded in their binaries | 2026-12-19 |
| 64 | Arch 1 | Go stack: the full Charm v2 ecosystem (Bubble Tea, Bubbles, Lip Gloss, Log — all v2 under charm.land) for terminal and logging; Cobra + Viper for CLI and configuration | 2026-12-19 |
| 65 | Arch 1 | The game's HTTP API is defined as an OpenAPI spec under api/; file layout investigated (recommendation: multi-file source + bundled artifact, pending confirmation) | 2026-12-19 |
| 66 | Arch 1 | pkg/ must define everything an outsider needs to expand goose — the complete public extension surface; internal/ stays private | 2026-12-19 |
| 67 | Arch 1 | Marketing core requirement: record both the terminal and the web apps in a real game and use the footage to show the tool's capabilities | 2026-12-19 |
| 68 | Arch 1 | Commercial model: the base game is always free; bcp-education provides a commercial edition with extra features and central management, holds the sole right to it, and sells licenses (supersedes #51–52) | 2026-12-19 |
| 69 | Arch 1 | The project ships example companies with example applications and realistic problems, for modules and marketing | 2026-12-19 |
| 70 | Arch 1 | Threlte confirmed for the low-poly 3D geese: glTF pipeline, animation clips with crossfades, instancing, static 2D fallback | 2026-12-19 |
| 71 | Arch 1 | OpenAPI 3.1 multi-file source + bundled single-file artifact via Redocly; live events as SSE endpoints with shared schemas (confirms #65) | 2026-12-19 |
| 72 | Arch 1 | Plain Cobra + Viper for the CLI; Fang considered and declined | 2026-12-19 |
| 73 | Arch 1 | License clarified: the free game is unrestricted, including instructor-led education; only the commercial edition is paid (fully supersedes #51–52) | 2026-12-19 |
| 74 | Arch 1 | pkg/ surface adopted: module, chaos, role, scoring, skin, content, metrics, events | 2026-12-19 |
| 75 | Arch 1 | Three starter example companies across different domains at launch | 2026-12-19 |
| 76 | Arch 1 | Recording deliverables: full gameplay reel, per-feature clips, README GIFs; every feature, topic, and specific in goose-doc can carry an image or GIF | 2026-12-19 |
| 77 | Arch 1 | content/ confirmed as the home for modules, chaos packs, roles, and example companies | 2026-12-19 |
| 78 | C1 | Three starter companies: e-commerce/retail, IoT/manufacturing, healthcare; standalone; full cast | 2026-12-19 |
| 79 | C1 | Company fiction depth: full cast — named goose characters, org chart, internal politics | 2026-12-19 |
| 80 | C1 | Example apps are fully working services that generate realistic, functioning data on a schedule | 2026-12-19 |
| 81 | C1 | The guide goose and the chaos goose are two distinct characters | 2026-12-19 |
| 82 | C1 | Adaptive narrator: the guide/narrator grows more chaotic and evil as session difficulty/chaos rises | 2026-12-19 |
| 83 | C1 | The chaos goose is a mischievous trickster — beatable, a little lovable | 2026-12-19 |
| 84 | C1 | Player geese use role-based appearance (distinct low-poly look per role) | 2026-12-19 |
| 85 | C1 | World tone: dry office satire | 2026-12-19 |
| 86 | C2 | Names adopted: Honkart, Featherworks, St. Gander's Medical Center; Honkbert (guide), Honkifer (chaos) | 2026-12-19 |
| 87 | C2 | First module is the Honkart night-outage mystery | 2026-12-19 |
| 88 | C2 | Launch catalog: cold open + 3 modules (one per company) + capstone | 2026-12-19 |
| 89 | C2 | Cold-open onboarding incident: a crash-looping pod | 2026-12-19 |
| 90 | C2 | Concept/mastery-badge map is fine-grained (~50+ concepts) | 2026-12-19 |
| 91 | C2 | Capstone set at a new mega-company built for the saga | 2026-12-19 |
| 92 | C2 | Launch catalog length mix: balanced spread across short/medium/long | 2026-12-19 |
| 93 | C2 | Adaptive-narrator fairness boundary: cryptic and taunting, never false | 2026-12-19 |
| 94 | C3 | The Night Outage culprit: Honkifer's prank (co-op default) | 2026-12-19 |
| 95 | C3 | Outage mechanism: a rogue CronJob (teaches CronJobs/Jobs, logs/events, rollouts, limits) | 2026-12-19 |
| 96 | C3 | Story structure: three acts (alert/stabilize → investigate → confront/fix) | 2026-12-19 |
| 97 | C3 | Objectives: stabilize, identify culprit, fix root cause, prevent recurrence, present evidence | 2026-12-19 |
| 98 | C3 | Recommended roles: SRE, Observability, Developer, Lead, Intern, Security | 2026-12-19 |
| 99 | C3 | Endgame: accusation + fix (correct accusation + real fix = full win; else partial) | 2026-12-19 |
| 100 | C3 | Assumed knowledge: pods & deployments | 2026-12-19 |
| 101 | C3 | Narrative twist: sympathetic culprit — Honkifer misunderstood, not malicious | 2026-12-19 |
| 102 | C4 | Role permissions: predefined RBAC templates (Role/ClusterRole per role) staged by the game | 2026-12-19 |
| 103 | C4 | Role abilities: request reports, narrative favors, one-time interventions, tool shortcuts | 2026-12-19 |
| 104 | C4 | Asymmetric info channels: private briefings, role-only cluster clues, secret objectives, Honkbert whispers | 2026-12-19 |
| 105 | C4 | Scoring scale: 0–100 per dimension | 2026-12-19 |
| 106 | C4 | Leaderboards: local + session only in the free game; central/global via commercial edition | 2026-12-19 |
| 107 | C4 | Career progression: goose ranks (Intern → Chief Goose) | 2026-12-19 |
| 108 | C4 | Mentoring earns teamwork points, badge progress, career reputation; both mentor and learner benefit | 2026-12-19 |
| 109 | C4 | Unlock gating: gentle | 2026-12-19 |
| 110 | S1 | One session per cluster; the operator is the session | 2026-12-19 |
| 111 | S1 | Sessions persistent until the creator ends them | 2026-12-19 |
| 112 | S1 | Disconnect: seat/state/role held, auto-rejoin | 2026-12-19 |
| 113 | S1 | Creator ends → operator removed, provisioned cluster disposed | 2026-12-19 |
| 114 | S1 | Provisioning uses the player's own Hetzner token (player pays) | 2026-12-19 |
| 115 | S1 | Provisioned clusters: Ubuntu VMs + kubeadm, variable hardening per teaching goal | 2026-12-19 |
| 116 | S1 | BYO supports any conformant Kubernetes | 2026-12-19 |
| 117 | S1 | Readiness checks: reachable, credentials/permissions, tool present, version compatible | 2026-12-19 |
| 118 | S2 | Identity local-bound by default; optional operator OIDC provider for login, shared with example services | 2026-12-19 |
| 119 | S2 | Career/badges/scores held by the operator during a session, persisted to the local profile to survive teardown | 2026-12-19 |
| 120 | S2 | Join via session code/link | 2026-12-19 |
| 121 | S2 | goose-player on localhost; operator via port-forward/tunnel | 2026-12-19 |
| 122 | S2 | Game service account is cluster-admin; play area a behavior boundary | 2026-12-19 |
| 123 | S2 | Per-player identities carry their role's RBAC rights | 2026-12-19 |
| 124 | S2 | Secrets stored in the OS keychain | 2026-12-19 |
| 125 | S2 | Data retention minimal and user-deletable | 2026-12-19 |
| 126 | S3 | OpenAPI covers 8 areas: sessions, modules/content, story/events, objectives/scoring, players/roles, cluster/staging, metrics, auth/identity | 2026-12-19 |
| 127 | S3 | goose CLI command groups: session, doctor, content, config, operator, metrics | 2026-12-19 |
| 128 | S3 | goose CLI is commands-only (no full TUI); Charm v2 for styled output/logging/terminal rendering | 2026-12-19 |
| 129 | S3 | goose-doc organized by feature/topic (with media) | 2026-12-19 |
| 130 | S3 | goose-stage read-only; host controls in the goose CLI; player/stage screens deferred | 2026-12-19 |
| 131 | P1 | Commercial edition feature set out of scope here; defined separately by bcp-education | 2026-12-19 |
| 132 | P1 | v1 = everything designed; complete all design rounds before release | 2026-12-19 |
| 133 | P1 | Localization: community-translated via the repo | 2026-12-19 |
| 134 | P1 | Community content: automated validation + open library | 2026-12-19 |
| 135 | P1 | Quality: automated objective verification, playtests, community feedback, metrics-driven tuning | 2026-12-19 |
| 136 | P1 | Marketing presence: goose-doc doubles as the site | 2026-12-19 |
| 137 | P1 | Releases: milestone-based | 2026-12-19 |
| 138 | C5 | 3–4 applications per company | 2026-12-19 |
| 139 | C5 | Architecture style mixed per company | 2026-12-19 |
| 140 | C5 | Built-in scheduled data generators | 2026-12-19 |
| 141 | C5 | 8–12 problems per company catalog | 2026-12-19 |
| 142 | C5 | 3–5 key goose characters per company | 2026-12-19 |
| 143 | C5 | Ordered difficulty: Featherworks → Honkart → St. Gander's | 2026-12-19 |
| 144 | C5 | Domain leans: Featherworks=workloads/resources, Honkart=networking/delivery, St. Gander's=security | 2026-12-19 |
| 145 | C6 | Cold open setting: neutral onboarding space | 2026-12-19 |
| 146 | C6 | Cold open guidance: Honkbert walks the player through | 2026-12-19 |
| 147 | C6 | Fleet Fever incident: telemetry flood OOMKills the ingest | 2026-12-19 |
| 148 | C6 | Fleet Fever frame: co-op vs the goose | 2026-12-19 |
| 149 | C6 | The Audit incident: leaked secret + over-permissive RBAC | 2026-12-19 |
| 150 | C6 | The Audit frame: co-op vs the goose | 2026-12-19 |
| 151 | C6 | The Audit endgame: contain the breach + pass the audit | 2026-12-19 |
| 152 | C7 | Capstone name GaggleCorp adopted | 2026-12-19 |
| 153 | C7 | GaggleCorp is a conglomerate (divisions across industries) | 2026-12-19 |
| 154 | C7 | Capstone scale: flock (5–12) | 2026-12-19 |
| 155 | C7 | All competitive frames across the four days | 2026-12-19 |
| 156 | C7 | Day-4 grand incident: cascading multi-system outage | 2026-12-19 |
| 157 | C7 | Full-day immersive sessions | 2026-12-19 |
| 158 | C7 | Capstone difficulty: adaptive to the group | 2026-12-19 |
| 159 | UX1 | goose-player: guided progression showing the current point with contextual controls (not fixed screens) | 2026-12-19 |
| 160 | UX1 | goose-player layout: focused flow | 2026-12-19 |
| 161 | UX1 | goose-stage shows narrative, objectives, vitals, 3D flock, scores, chaos alerts | 2026-12-19 |
| 162 | UX1 | goose-stage style: cinematic narrative | 2026-12-19 |
| 163 | UX1 | 3D geese: stage flock + player avatar | 2026-12-19 |
| 164 | UX1 | Theme: light default + dark option | 2026-12-19 |
| 165 | UX1 | Rich animation with live updates | 2026-12-19 |
| 166 | Final lock | Full design locked as Agreed across all documents, including company/module/curriculum content; design complete | 2026-12-19 |
| 167 | Arch revision | Provisioning uses Pulumi directly in the goose CLI (Pulumi Go SDK / Automation API + Hetzner provider); no hand-rolled provisioning | 2026-12-19 |
| 168 | Arch revision | Guiding principle: always official SDKs and existing Go/Svelte/web libraries; no custom implementations without a specific reason | 2026-12-19 |
| 169 | Art revision | Art direction: geese are pure-flat 2D vector cutouts defined entirely in code (an SVG rig of parts, pivots, palettes and keyframe clips), rendered as nested SVG with CSS mood loops + GSAP transitions; Threlte/Three.js/glTF removed and the asset fields become code-defined appearance ids (supersedes #70; updates #84, #161, #163). Static fallback is the same rig with animation off | 2026-12-20 |
