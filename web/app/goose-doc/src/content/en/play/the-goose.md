---
title: The goose and chaos
summary: How the chaos goose causes trouble in four layers, what limits it, how the story adapts to you, and why its guide, Honkbert, never lies.
order: 5
---

"The goose" is really two characters, and telling them apart is half the fun.

- **Honkifer** is the chaos goose. A mischievous trickster whose mischief is escalating but never malicious. Beatable, and a little lovable. The rival you outsmart.
- **Honkbert** is the guide goose. The friendly face that teaches, hints and narrates. Not a fixed, soothing presence: he curdles as the night goes wrong.

In group play a player can also take the goose's side, as the hidden saboteur. See [Modes and frames](/play/modes-and-frames).

## Four layers of chaos

Honkifer's mischief reaches the cluster at four layers. Official chaos packs ship one per layer, and community authors can add more.

| Layer | What it looks like |
|-------|--------------------|
| **Workload mischief** | Crashed pods, bad configs, broken deployments, failing rollouts. |
| **Infrastructure chaos** | Node pressure, resource exhaustion, DNS trouble, network chaos. |
| **Security breaches** | Leaked secrets, over-permissive roles, suspicious images. Incidents to catch and contain. |
| **Misinformation** | False clues, misleading logs, red herrings, goose propaganda. |

The fourth layer teaches its own skill: **the information itself can lie**. A log line can be fabricated. A resource spike can be a decoy. Reading critically is part of the job, just as it is in a real incident.

::media[A chaos alert appearing on the stage as the goose strikes](id=play-goose-chaos-alert, alt="The shared stage showing a chaos alert banner with the goose")

## The goose is governed

The goose is powerful but not unlimited. Three systems keep it fair:

- **Chaos budget.** Every piece of mischief costs points from a budget that regenerates or grows over the module. The goose cannot do everything at once.
- **Escalation tiers.** Chaos intensifies in stages: a calm start, a stormy finale.
- **Adaptive director.** The goose reads how you are performing. It strikes where you are weak and eases off when you are drowning.

Hosts can tune these during a run, including the tier, the budget and the director mode. See [Host controls](/run-extend/host-controls).

## Beating the goose

The goose can be defeated. Counterplay within a module can suppress it, corner it or beat it for good, and the four verbs (investigate, fix, build, harden) are that counterplay. **Defeat is a story beat, not a game over**: the narrative shifts to its finale and aftermath. The victory has consequences, and the story goes on.

## Honkbert and the adaptive narrator

Honkbert's voice and the directness of his hints scale with the session's difficulty and chaos:

| Mood | Voice | Hints |
|------|-------|-------|
| **Calm, low chaos** | Warm, patient, clear. | Direct and helpful. |
| **Rising chaos** | Terse, cryptic and wry. | Riddles and nudges. |
| **Peak chaos** | Chaotic and evil, taunting, leaning into the mayhem. | Cryptic and mocking. |

Difficulty is felt in the voice. At the top end he is part of the storm.

:::note[Honkbert never lies]
Even at peak chaos, Honkbert is cryptic and taunting but **never states anything false**. He may riddle, omit and mock. He will not lie to you. That keeps even the hardest difficulty fair: if the guide says something, you can trust it, which makes it all the more useful to work out which logs you cannot.
:::

## Difficulty is a dial

Chaos intensity is one of five difficulty knobs every module tunes: concept tier, chaos intensity, time pressure, information scarcity and coordination complexity. Information scarcity is the one that makes Honkbert's directness matter.

:::tip
Struggling? Slow down and read the evidence. The goose is rarely cleverer than the logs, unless the logs are the goose's.
:::

:::note[Status]
The chaos layers, budget, tiers, adaptive director, goose defeat and the adaptive narrator (including the never-false rule) are implemented in the engine. How they appear on goose-stage and in the player view is still being built per the roadmap.
:::
