# Vision & Foundations

Status: **Agreed** (Batch 1, final review)

## The game in one paragraph

GOOSE: In the Cluster is a story-driven adventure game played on a **real
Kubernetes cluster**. Players are geese — characters with jobs at fictional
companies — who take on mission modules alone or in a group. They investigate,
operate, and repair an actual cluster using whatever tools they prefer, while
a goose-driven story pushes back with outages, mischief, and mysteries. The
browser is the storybook and mission board; the cluster is the game board.

## Audience

The anchor audience is **mixed-level groups**: teams, classrooms, and
communities where skill levels vary widely. Designing for the mixed group
first means:

- Every player must have a meaningful way to contribute, regardless of level.
- Difficulty and responsibility scale per player, not just per scenario.
- A beginner and an expert at the same table should both be challenged and
  both be useful.

Solo players are served by the same design, not a separate one.

## Learning outcomes

After playing, a player should be able to:

1. **Explain core concepts** — pods, deployments, services, configuration:
   what they are, why they exist, how they relate.
2. **Operate a cluster** — diagnose and fix broken workloads, scale safely,
   roll out changes without breaking things.
3. **Handle incidents** — respond to outages, security events, and resource
   pressure calmly and correctly, under pressure.

Explicitly **not** a first-version goal: certification exam preparation.

## Topic scope (first version)

- Core Kubernetes concepts and operations
- DevSecOps & security (RBAC, secrets, policies, supply chain, hardening)
- CI/CD & GitOps (pipelines, delivery flows, declarative workflows)
- Observability (logs, metrics, traces, alerting)
- Networking & traffic (services, ingress, DNS, network policies, mesh basics)
- Containers & Linux basics (images, registries, processes, resources)

## Fidelity: the cluster is real

The biggest decision of Batch 1:

- **Real cluster play.** The game drives an actual Kubernetes cluster. Players
  act on real objects and see real consequences. There is no pretend cluster.
- **The browser is the presentation layer.** It carries the story, the
  mission, and the state of play — it is not where the operating happens.
- **Playing means operating the cluster, any way the player wants.** kubectl,
  k9s, Lens, scripts, dashboards — the game is tool-agnostic and meets players
  where their tools already are.

Design consequence: the game's challenge is to read reality (what is actually
happening in the cluster) and weave story around it, rather than to simulate
reality inside a UI.

## Mode parity

Solo and group play are **equal from day one**. One core loop serves both:
a scenario played alone and the same scenario played by a group are the same
adventure, scaled — not two different games.

## Scenarios as adventure modules

The unit of play is the **scenario**, modeled on a tabletop RPG adventure
module:

- Each module tells a specific story with a beginning, complications, and a
  resolution.
- Each module declares its **length** and its **entry requirements** — what a
  player or group must match to be able to play it (player count, assumed
  knowledge, and similar).
- Modules are prepared adventures; the cluster is the dungeon they run in.

## The goose & the world

**Everyone is a goose.** Players and all characters in the game's fiction are
geese. Players take on a variety of character roles and receive a mission in
each scenario.

"The goose" plays four roles at once:

1. **Chaos agent** — the source of outages, misconfigurations, and mischief
   that players must fix.
2. **Rival to beat** — the antagonist; winning means outsmarting the goose.
3. **Guide & mascot** — the friendly face that teaches, hints, and narrates.
4. **Playable saboteur** — in group play, a player can control the goose
   against the others.

Canonical example of a module: *the players work at a fictional company and
are tasked with finding the goose that is causing the outages at night.*

## Tone

Playful, narrative, a little mischievous — geese with jobs, companies with
problems, mysteries in the machine room. Underneath the feathers: serious,
transferable operational skill. The fiction makes failure fun and learning
sticky.

## Constraints this vision imposes

- Tool-agnostic: nothing in the design may require a specific client tool.
- Real consequences: safety, stakes, and recovery are first-class design
  problems, not afterthoughts.
- Mixed-level scaling is a core mechanic problem, not a difficulty setting.
- The story must react to what actually happens in the cluster.
