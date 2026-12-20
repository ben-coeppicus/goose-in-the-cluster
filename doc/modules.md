# Modules — Launch Adventures

Status: **Agreed** (C3, C6, C7; locked in final review). All five launch
adventures — The Night Outage, First Day on the Job, Fleet Fever, The Audit,
and the GaggleCorp capstone — are designed end-to-end below.

---

## The Night Outage — Honkart (flagship first module)

### Declaration

| Field | Value |
|-------|-------|
| Company | Honkart (e-commerce / retail) |
| Band | Medium (30–60 min) |
| Player count | Solo (auto-scaled) to a flock (5–12) |
| Assumed knowledge | Comfortable with pods & deployments; new to debugging |
| Recommended roles | On-call/SRE, Observability, Developer, Lead/manager, Intern, Security |
| Cluster path | Bring-your-own or provisioned |
| Difficulty | Gentle-to-moderate; the mystery carries the challenge |
| Verbs | Investigate & deduce, fix & restore |
| Frame | Co-op vs the goose (hidden-saboteur variant available) |

### Premise

Every night around 2am, Honkart's checkout goes down. Merchandising blames
platform; platform blames the night shift. The players are the flock tasked
to **find the goose causing the outages at night** — and make it stop. Dry
office satire throughout: a war-room channel, a passive-aggressive status
page, and a postmortem template nobody wants to fill in.

### The culprit & the twist

The culprit is **Honkifer**, the mischievous trickster — but the reveal is
**sympathetic**. Honkifer wasn't trying to hurt anyone: a prank (or a
misguided attempt to "help" automate a tedious nightly task) spiraled beyond
what he understood. The mystery resolves with a fix *and* a little empathy —
the flock stops the outage and learns why it happened, not just who.

### The mechanism — a rogue CronJob

A legitimate nightly **CronJob** at Honkart has been tampered with. Instead
of its intended tidy-up, it now does something harmful to checkout on its
2am schedule. The module teaches **CronJobs and Jobs**, reading **events and
logs**, **rollouts/rollbacks**, and **resource limits** — the real trail a
nightly-job incident leaves. (Design-level: the job's schedule, command, and
a recent change are the evidence; no manifests are prescribed here.)

### The three acts

**Act 1 — The Alert (stabilize).**
Checkout is down when the session opens. The flock triages: read the vitals,
get checkout healthy again (scale, rollback, or restart). They soon learn it
recurs nightly. *Objective: stabilize the outage.* The game verifies checkout
health from real cluster state.

**Act 2 — The Investigation (identify & evidence).**
The flock traces the 2am pattern through events, logs, and job history, and
finds the CronJob. Honkifer has left **red herrings** (misinformation layer):
a misleading error pointing at the storefront image, a decoy resource spike.
The flock sifts signal from noise and builds the evidence trail.
*Objectives: identify the culprit, present the evidence.* Findings and the
accusation are declarations; the clue trail is real cluster data.

**Act 3 — The Confrontation (fix & prevent).**
The flock accuses Honkifer, fixes the root cause (repair or suspend the rogue
job), and puts a guard in place so it cannot recur. The sympathetic reveal
lands. *Objectives: fix the root cause, prevent recurrence.* The game
verifies the fix and the guard from cluster state; the accusation is a
declaration weighed against the evidence.

### Objectives & verification

| Objective | How it is satisfied |
|-----------|---------------------|
| Stabilize the outage | Monitoring sees checkout healthy |
| Identify the culprit | Declaration (accusation) weighed against evidence |
| Fix the root cause | Monitoring sees the rogue job repaired/suspended |
| Prevent recurrence | Monitoring sees a guard in place |
| Present the evidence | Declaration: the flock's evidence trail |

### Roles & asymmetric information

- **On-call/SRE** — leads triage and the fix; sees the vitals first.
- **Observability** — receives the deepest clue trail (logs, events, job
  history); the detective.
- **Developer** — knows the nightly job's intended behavior; can spot the
  tampering.
- **Lead/manager** — coordinates, delegates, and owns the accusation.
- **Intern** — a safe beginner seat with mentor mechanics; simpler tasks.
- **Security** — checks whether the outage is a security incident in disguise
  (it isn't — but ruling it out is part of the trail).

Each role gets a private briefing in goose-player; some clues are role-only.

Role-only cluster clues (FR-69) are declared in a module's `staging.roleClues`
(`id`, `role`, `namespace`, `data`). Each is staged as a Secret in a play-area
namespace plus a per-role `Role`/`RoleBinding` granting `get` on that one
Secret (`resourceNames`) to the role's group; the generic role templates are
unchanged. A Secret is used because every role can already read ConfigMaps.
A chaos `falseLog` incident with a `role` param plants the same kind of clue.

A staged manifest may carry an optional `forObjectives: [objective ids]`. In a
solo run (FR-25) some objectives are folded away and born verified; a manifest
whose listed objectives are *all* folded is not staged, so a lone goose is not
handed broken state nobody needs to fix. Omit the field for shared resources
(always staged); list every objective that needs the resource.

### Chaos & the adaptive narrator

Honkifer works on a **chaos budget** with **escalation tiers**: the longer
the outage runs, the more mischief and red herrings appear. The **adaptive
narrator** (Honkbert) starts warm and clear, turns cryptic and taunting as
chaos rises — but **never lies**. The adaptive director eases off if the flock
is drowning.

### Endgame & scoring

**Accusation + fix:** a correct accusation plus a real fix is the full win; a
wrong accusation or a symptom-only fix is partial success. The debrief walks
the trail, names the concepts demonstrated, and awards badges.

Scoring weights for this module: **correctness & quality** and **learning
milestones** high; **teamwork** high (co-op); **speed** moderate; **style &
creativity** for an elegant fix; **cost efficiency** minor.

### Concepts & badges exercised

CronJobs, Jobs, Deployments & rollouts, Rollbacks, Logs, Events, Probes,
Resource requests & limits, ConfigMaps, Namespaces & isolation, Labels &
annotations. (See curriculum.md for the badge map.)

### Variants

- **Solo** — auto-scaled: fewer parallel tasks, one goose holds the whole
  investigation; Honkbert leans in as companion.
- **Hidden saboteur** — a player secretly plays Honkifer's hand, pursuing
  secret objectives; the endgame mixes accusation, objective race, and timed
  reveal. Public evidence, nothing masked.

---

## First Day on the Job — cold open (guided)

### Declaration

| Field | Value |
|-------|-------|
| Setting | A neutral onboarding space (not a company) |
| Band | Short |
| Player count | Solo first; auto-scales to a flock |
| Assumed knowledge | None — this is the first touch |
| Recommended roles | Any; the Intern seat is the natural default |
| Cluster path | Bring-your-own or provisioned |
| Difficulty | Gentle; Honkbert stays warm (low chaos) |
| Verbs | Fix & restore |
| Frame | Co-op / solo |
| Gating | Always open — never gated |

### Premise & guidance

Your first day. One pod is crash-looping, and **Honkbert walks you through**
it — heavily guided, step by step, no tutorial wall but a friendly wing on
your shoulder. The goal is to feel the core loop: read reality, diagnose,
act, verify.

### The incident & objectives

A single pod crash-loops. Players read its **logs and events**, find the
cause, fix it, and watch it go healthy. Objectives: diagnose the crash loop,
apply a fix, confirm the pod is running. All verified from real cluster
state; Honkbert narrates each step.

### Concepts & badges

Pods, Logs, Events, and the basic diagnose-fix loop (plus first kubectl
comfort). The gentlest on-ramp to the badge map.

### Variants

Solo is the default; a flock can share the first day. No saboteur, no hard
fail — success is guaranteed for anyone who follows along.

---

## Fleet Fever — Featherworks (short, 15–30)

### Declaration

| Field | Value |
|-------|-------|
| Company | Featherworks (IoT / manufacturing) |
| Band | Short (15–30 min) |
| Player count | Solo (auto-scaled) to a flock |
| Assumed knowledge | Pods & deployments; resource basics helpful |
| Recommended roles | On-call/SRE, Developer, Observability, Intern |
| Cluster path | Bring-your-own or provisioned |
| Difficulty | Easy-to-moderate |
| Verbs | Fix & restore, build & ship |
| Frame | Co-op vs the goose |

### Premise & mechanism

A scheduled telemetry surge floods **telemetry-ingest**, whose memory limits
are too low — it is **OOMKilled** repeatedly and the factory dashboard goes
dark. The flock must right-size resources and absorb the flood.

### Objectives & verification

Restore the ingest, right-size its requests/limits, and keep it healthy
through the flood (scale and/or throttle the generator). Monitoring verifies
ingest health and resource fit.

### Acts

Alert (ingest down) → diagnose the OOM → fix limits/scale → stabilize through
the surge.

### Concepts & badges

Resource requests & limits, OOM behavior, Autoscaling (HPA), Probes, Metrics,
Deployments & rollouts.

### Endgame & scoring

Ingest healthy through the flood is the win; limping along is partial.
Scoring favors **correctness & quality** and **cost efficiency** (right-sizing,
not over-provisioning), with **speed** secondary.

### Variants

Solo auto-scales to one goose managing the flood; co-op splits triage and
right-sizing. No saboteur.

---

## The Audit — St. Gander's (long, 60–120)

### Declaration

| Field | Value |
|-------|-------|
| Company | St. Gander's Medical Center (healthcare) |
| Band | Long (60–120 min) |
| Player count | A flock (5–12); solo auto-scaled |
| Assumed knowledge | Comfortable operating a cluster; services & logs |
| Recommended roles | Security, On-call/SRE, Observability, Developer, Lead, Intern |
| Cluster path | Bring-your-own or provisioned (hardened) |
| Difficulty | Hard — the security flagship |
| Verbs | Harden & defend, investigate & deduce |
| Frame | Co-op vs the goose |

### Premise & mechanism

A **database-credential secret has leaked**, and an **over-permissive RBAC
role** made it possible — patient records are exposed. A privacy audit is
imminent. The flock must investigate the blast radius, contain the breach,
and harden the cluster enough to **pass the audit**.

### Objectives & verification

Contain the breach, rotate the leaked secret, fix the over-permissive RBAC,
segment access to records, and pass the audit. Monitoring verifies the
secret rotation, RBAC tightening, and segmentation; the audit result is
computed from the cluster's security posture.

### Acts (multi-phase)

Discover the leak → investigate the blast radius → contain & harden (rotate,
revoke, segment) → face the audit.

### Concepts & badges

Secrets, Secret management & rotation, RBAC, ServiceAccounts, Network
segmentation / policies, Audit logging, Pod security standards.

### Endgame & scoring

**Contain + pass the audit** is the full win; an audit that finds gaps is
partial success. Scoring favors **correctness & quality**, **learning
milestones**, and **teamwork** — thoroughness over speed.

### Variants

Solo auto-scales to a lone security goose; co-op divides investigation,
containment, and hardening. A hidden-saboteur variant is possible later but
the launch frame is co-op.

---

## The GaggleCorp Incident — capstone (4-day epic)

### Declaration

| Field | Value |
|-------|-------|
| Company | GaggleCorp — a conglomerate with divisions across industries |
| Band | 4-day epic; **full-day** immersive sessions |
| Player count | A flock (5–12) |
| Assumed knowledge | The full launch curriculum; veteran-friendly but adaptive |
| Difficulty | **Adaptive** — scales to the group's level |
| Verbs | All four |
| Frame | **All frames across the days** |
| Cluster path | Provisioned or bring-your-own |

### Premise

GaggleCorp is a sprawling conglomerate — retail, logistics, media, and
finance divisions under one honking roof. It is not one of the three
standalone companies; it is the event that brings the whole curriculum
together. One continuous saga across four days, each ending on a
cliffhanger, with narrative scars restaged each day (the cluster resets; the
story remembers).

### The four days

| Day | Theme | Focus | Frame |
|-----|-------|-------|-------|
| 1 | Welcome to GaggleCorp | Foundations, workloads, the lay of the land | Co-op |
| 2 | Ship It | Delivery, networking, configuration | Race / scored |
| 3 | Lock It Down | Security, observability, hardening | Hidden saboteur |
| 4 | The Grand Incident | A cascading multi-system outage; the finale and aftermath | Co-op + scored finale |

- **Day 1** onboards the flock into the conglomerate and stabilizes the
  baseline across divisions.
- **Day 2** is a delivery push — ship changes across divisions under
  pressure, racing and scored.
- **Day 3** turns inward: someone is leaking from inside; the flock hunts the
  saboteur while hardening.
- **Day 4** is the **grand incident** — everything fails at once, cascading
  across divisions. The flock uses everything it has learned; the finale and
  aftermath close the saga.

### Coverage & scoring

The capstone is the **coverage guarantee**: it exercises all ~56 concepts and
all five frames. Scoring spans the six dimensions, weighted per day; the
finale tallies the saga. Adaptive difficulty keeps it challenging but fair for
the group.

### Variants

Flock-scale is the design target; the adaptive director and auto-scaling keep
it playable for a smaller or less experienced group.
