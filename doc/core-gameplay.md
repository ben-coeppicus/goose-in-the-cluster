# Core Gameplay

Status: **Agreed** (Batch 2, revision round 1, final review)

## The shape of the game

How the game exists and runs:

- **The goose CLI** — every player installs it locally. It is the entry
  point: from it, a player joins an existing session or creates a new one.
- **Creating a session** — the creator picks the cluster. The goose CLI
  then deploys the **goose-operator** into that cluster.
- **The goose-operator** — lives in the cluster and holds the actual game.
  It serves two web apps: **goose-stage**, the shared presentation everyone
  can see (usually on a big TV), and **goose-doc**, the documentation of the
  project and product.
- **Joining a session** — once the operator is set up and installed, players
  join that session with goose. Joining starts a **background process** on
  the player's machine that keeps them interactively live with the game and
  serves **goose-player**, their personal web view, locally on localhost.
- **Readiness** — goose checks locally that the player is ready before play
  begins.
- **All web apps are static builds, embedded into the binaries** that serve
  them.

## The game board: a real, disposable cluster

Two ways to get a cluster, chosen when a session is created:

- **Bring your own.** Players connect a cluster they already run. The module
  adapts to what is there.
- **Game-provisioned.** The game creates a fresh cluster for the session on
  cloud infrastructure (Hetzner as the initial provider). When the session
  ends, it is gone.

The stakes model is **anything goes, full reset**:

- Total destruction is allowed and expected — breaking things is how the
  game teaches.
- Every scenario starts from a clean slate; nothing carries over unless a
  module explicitly says so.
- The cluster is a sandbox, and the sandbox is expendable.

## The presentation layer: what the browser carries

The browser is the storybook, mission board, and table — never the place
where operating happens. Each player's personal view (**goose-player**) runs
locally on localhost; the operator serves **goose-stage** (the shared
presentation, usually on a big TV) and **goose-doc** (project and product
documentation) from the cluster. The browser experience carries six things:

1. **Story & briefings** — mission text, characters, narrative beats, the
   guide goose talking.
2. **Objectives & progress** — the live mission tracker: what is done, what
   is next, what winning looks like.
3. **Cluster vitals** — a read-only health and events view for players who
   don't have their own dashboards open.
4. **Hints & debrief** — guide-goose hints during play; the after-action
   review and lessons at the end.
5. **Lobby & catalog** — the scenario library, entry requirements, joining,
   and group formation.
6. **Table talk** — in-game chat for the group's coordination (and, in some
   modules, their accusations).

Operating itself stays in the players' own tools: kubectl, k9s, Lens,
scripts, anything. The game is tool-agnostic.

## Truth: the cluster is watched

The cluster is **fully monitored and tracked**. What actually happens in the
cluster is the game's source of truth:

- Operational objectives are verified against real cluster state — the game
  sees the fix, the deployment, the lockdown happen.
- Players can also **provide information** in the browser: findings,
  deductions, accusations, choices. This adds narrative context the cluster
  alone cannot express.

Reality verifies the work; declarations steer the story.

## The story engine: four drivers, one adventure

The narrative is a blend of four interlocking drivers:

1. **Scripted beats** — authored events and reveals that give the module its
   spine and its story.
2. **Clockwork chaos** — incidents that fire on a schedule regardless of what
   players do; the world does not wait for them.
3. **The reactive goose** — the antagonist responds to what players actually
   do, escalating, misdirecting, or striking where they are weak.
4. **Player choice** — decisions and declarations branch the story; the
   module reacts to what the players choose, not just what they fix.

## The verbs: what players do

All four verbs are core; each module mixes them in its own recipe:

- **Investigate & deduce** — read clues, trace causes, find the culprit goose.
- **Fix & restore** — repair broken workloads, bring services back, stabilize.
- **Build & ship** — create and deploy what the mission needs.
- **Harden & defend** — lock things down and survive the goose's next move.

## The core loop

### The session arc

1. **The table** — create or join a session, pick a module from the catalog,
   match its entry requirements, form the flock (or sit down solo).
2. **The brief** — story, company, characters, mission. The guide goose sets
   the scene.
3. **The adventure** — play on the real cluster. The engine drives events;
   players act with their own tools; the browser narrates and tracks.
4. **The reckoning** — the module resolves: objectives tallied, choices
   weighed, the ending told.
5. **The debrief** — after-action review: what broke, what was fixed, what
   was learned. Scores, lessons, and the guide goose's closing words.
6. **The reset** — the cluster is reset or disposed. Next module, or replay.

### Moment to moment

1. **Something happens** — a scripted beat, a chaos tick, a goose reaction,
   or a player action changes the world.
2. **Players read reality** — their own tools first, cluster vitals as backup.
3. **They decide and act** — operate on the cluster, or declare a finding or
   choice in the browser.
4. **The game verifies** — monitored cluster state confirms what was really
   done.
5. **The story reacts** — a new beat, a goose counter-move, objective
   progress, score. Then the loop turns again.

## Failure & endings: partial success

There is **no hard fail**. When players struggle or the goose wins beats:

- Objectives are scored, not passed/failed.
- The story reaches an ending that reflects what actually happened —
  triumphs, partial saves, and honorable disasters alike.
- The debrief shows what slipped and why, turning every loss into lessons.

The goose can win the night; the players always leave with something.

## Competition: five frames

The game supports five competitive frames. A module declares which frame(s)
it runs under:

1. **Co-op vs the goose** — the flock wins together against the chaos.
2. **Hidden saboteur** — one player is secretly the goose; the rest must find
   them before everything breaks.
3. **Parallel runs** — solo players or teams run the same module separately;
   results and scores are compared.
4. **Race on shared cluster** — teams compete on the same cluster at the same
   time.
5. **Scored mastery** — speed, correctness, cost, and style earn points;
   leaderboards and bragging rights.

## Usage metrics (optional)

- The game can gather and send **usage metrics**, used to improve the game.
- Metrics are **optional** — never required to play.
- The choice is a **forced choice at every setup of the goose-operator**:
  no default; setup must answer yes or no before continuing.
- The destination is **pluggable**: the owner plugs in their own collector.
- Metrics are **anonymous only** — no personal identifiers. They may cover
  gameplay events, learning signals, and setup & environment.

## Session lifecycle

- **One session per cluster.** The goose-operator *is* the session; a cluster
  hosts one game at a time.
- **Persistent until ended.** The session lives until the creator ends it;
  players come and go.
- **Seats are held.** A disconnected player's state and role are kept; they
  auto-rejoin seamlessly.
- **Creator ends → cleanup.** Ending the session removes the operator; a
  provisioned cluster is disposed.
- **Readiness before play.** Goose checks locally that the cluster is
  reachable, credentials/permissions work, a tool is present, and the version
  is compatible.

## Tensions resolved in Batch 3

- **Secrecy vs. surveillance** — resolved: public evidence + secret
  objectives; nothing is masked (see modes.md).
- **Race vs. anything-goes** — resolved: full contact with monitoring,
  attribution, and scoring (see modes.md).
- **Solo adaptation** — resolved: modules auto-scale down (see modes.md).
- **Bring-your-own safety** — resolved: explicit stakes confirmation, an
  isolated play area, and a dry-run preview (see requirements.md).
