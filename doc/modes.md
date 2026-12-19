# Modes, Roles & the Goose

Status: **Agreed** (Batches 3 & 5, final review; co-op gathering ruleset
adopted)

## Character roles

Every player is a goose with a job. Roles are **mechanically meaningful**,
not just flavor. A role changes three things:

1. **Information** — different roles receive different clues, briefings, and
   secrets. Asymmetric information reaches the player through four channels:
   private briefings in goose-player, role-only clues in the cluster, secret
   objectives in the browser, and role-specific whispers from Honkbert.
2. **Permissions** — a role maps to real cluster access via **predefined
   RBAC templates** (a Role/ClusterRole per role) that the game stages. The
   security goose can touch RBAC; the developer goose cannot. The cluster
   itself enforces the role.
3. **Abilities** — distinct in-game actions beyond cluster access, of four
   kinds: **request reports** (special read-only forensics), **narrative
   favors** (interview an NPC, pull a record), **one-time interventions**
   (freeze chaos briefly, force a reveal), and **tool shortcuts** (guided
   helpers for common tasks).

Roles are also the primary lever for scaling a mixed-level table.

### The launch roster

| Role | Seat at the table |
|------|-------------------|
| On-call / SRE goose | The incident responder: keeps the lights on, reads the vitals, leads the fix. |
| Developer goose | The builder: deployments, configs, shipping what the mission needs. |
| Security goose | The guardian: RBAC, secrets, policies, catching breaches. |
| Observability goose | The detective: logs, metrics, traces, finding the signal in the noise. |
| Network goose | The plumber: services, ingress, DNS, traffic flow. |
| Release / CI goose | The quartermaster: pipelines, releases, GitOps flows. |
| Lead / manager goose | The coordinator: objectives, delegation, keeping the flock aligned. |
| Intern goose | The newcomer: simpler tasks, mentor mechanics attached, a safe seat for beginners. |

## The mixed-level table

Four mechanisms, all in play together:

1. **Role-based difficulty** — beginner-friendly roles carry simpler tasks;
   expert roles carry deeper ones. Same mission, different weight.
2. **Mentor mechanics** — explaining, demonstrating, or handing off tasks
   earns rewards for both mentor and learner.
3. **Adaptive objectives** — each player gets personal objectives matched to
   their level, alongside the shared mission.
4. **Open contribution** — one shared goal; everyone contributes however
   they can. The fiction carries the difference, not a gate.

## Solo parity: the auto-scaled module

A group module played solo **scales down automatically**: fewer parallel
tasks, the same story, the same verbs, the same quality of ending. One goose
holds the whole mission. There is no separate solo game and no authored solo
variant — the module adapts.

## The chaos goose

The goose's mischief reaches **four layers**:

1. **Workload mischief** — crashed pods, bad configs, broken deployments,
   failing rollouts.
2. **Infrastructure chaos** — node pressure, resource exhaustion, DNS
   trouble, network chaos.
3. **Security breaches** — leaked secrets, over-permissive roles, suspicious
   images; incidents to catch and contain.
4. **Misinformation** — false clues, misleading logs, red herrings, goose
   propaganda. The information itself can lie; reading critically is a
   skill the game teaches.

### The goose's economy

The goose is powerful but governed:

- **Chaos budget** — mischief costs points from a budget that regenerates or
  grows over the module. The goose cannot do everything at once.
- **Escalation tiers** — chaos intensifies in stages as the module
  progresses: a calm start, a stormy finale.
- **Adaptive director** — the goose reads player performance: striking where
  they are weak, easing when they are drowning.
- **The goose can be defeated** — player counterplay can suppress, corner, or
  beat the goose for good within a module. Defeat is a **story beat**: the
  narrative shifts to its finale and aftermath — the victory has
  consequences, and the story goes on.

The four verbs (investigate, fix, build, harden) are the counterplay.

## The saboteur goose: hidden in plain sight

Secrecy model: **public evidence + secret objectives**.

- Nothing is masked. Every action is visible in the monitoring, as it is for
  every other player.
- The saboteur hides in plain sight, behind plausible chaos — their moves
  look like the goose's ordinary mischief.
- The saboteur pursues **secret objectives** that give their sabotage
  direction and a win condition.
- Deduction is interpretation: reading the public evidence, spotting the
  pattern behind the noise, and arguing it out in table talk.

The game never lies about what happened; the players must work out who made
it happen.

### The endgame

Hidden-saboteur modules resolve through a **mix of three mechanisms**,
combined per module:

1. **Accusation vote** — the flock accuses a goose. Right: the flock wins.
   Wrong: the saboteur wins.
2. **Objective race** — the saboteur tries to complete secret objectives
   before being identified.
3. **Timed reveal + scoring** — the saboteur is revealed at the end; scoring
   weighs damage caused against evidence gathered and suspicion raised.

## Full-contact races

Teams racing on one cluster play **full contact**:

- Interference with rival teams is legal — sabotage is a strategy.
- The monitoring attributes **who did what**, and scoring reflects it.
- **The trail is investigable**: actions are not labeled live, but players
  can dig through the evidence during play and unmask what happened.
  Sabotage is a scored, observable move with a paper trail — not anonymous
  griefing.

## Co-op gathering rules

For co-op gatherings — many flocks, one cluster, 12–30+ players — the
following ruleset keeps the co-op spirit while making one shared cluster
interesting.

1. **The goose is the only enemy.** Deliberate interference with another
   flock's work is forbidden. All chaos comes from the goose.
2. **Home territory, open borders.** Each flock owns a home territory.
   Other flocks may enter to help; every action is attributed and visible.
   Helping is welcome, meddling is flagged.
3. **Shared-fate objectives.** Some objectives require the whole cluster to
   be healthy, so flocks must lift each other — not just tend their own
   corner.
4. **The honk.** Any flock can call for aid. Answering a honk is a scored
   teamwork objective; a flock that never answers loses teamwork points at
   the debrief.
5. **Mutual aid is scored.** Cross-flock fixes, shared findings, and
   mentoring earn teamwork points. Cross-flock mentoring counts double.
6. **Accidents are not crimes.** Cascading side effects of honest fixes are
   not penalized. The audit trail and host adjudication separate accident
   from grief; repeated deliberate interference draws host penalties or
   shifts the session toward race rules.

## Running a module: auto + optional host

- **By default, an automated goose-master runs everything**: beats, chaos,
  reactions, verification, scoring. No human needed.
- **A human host can take the wheel**: override beats, play the goose,
  improvise, and adjudicate. The game becomes the host's toolkit.

## Scoring: six dimensions

Points are earned across six dimensions, each scored **0–100**:

1. **Speed** — objectives met, incidents contained, quickly.
2. **Correctness & quality** — clean fixes, no hacky bandaids that break later.
3. **Cost efficiency** — resources used well, waste avoided.
4. **Style & creativity** — elegant, inventive solutions; guide-goose approval.
5. **Learning milestones** — concepts demonstrated, lessons completed.
6. **Teamwork** — mentoring, coordination, lifting the whole flock.

Each module weights the dimensions to suit its story and competitive frame.

## The five frames, with mechanics

| Frame | How it plays |
|-------|--------------|
| Co-op vs the goose | The flock shares objectives and score against the chaos engine; gatherings follow the co-op ruleset. |
| Hidden saboteur | Public evidence, secret objectives; endgame mixes vote, race, and reveal. |
| Parallel runs | Same module, separate clusters or sessions; scores compared. |
| Race on shared cluster | Full contact, investigable trails, scoring reflects interference. |
| Scored mastery | The six dimensions, weighted per module; leaderboards. |
