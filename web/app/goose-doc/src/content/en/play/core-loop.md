---
title: The core loop and the verbs
summary: Read reality, diagnose, act, verify. How a moment of play works and what you can do in it.
order: 1
---

Every module, from a single crash-looping pod to a four-day saga, runs on the same loop. Once you know it, you know the game.

## The loop

:::steps
1. **Something happens.** A scripted story beat lands, a chaos incident fires, the goose reacts to you, or a player action changes the world.
2. **You read reality.** Open your own tools first. The browser's cluster vitals are a read-only backup for players who have no dashboard open.
3. **You decide and act.** Operate on the cluster, or declare a finding or choice in the browser.
4. **The game verifies.** The cluster is fully monitored. The game sees the fix, the rollout or the lockdown actually happen.
5. **The story reacts.** A new beat, a goose counter-move, objective progress, a score. Then the loop turns again.
:::

The principle behind it: **reality verifies the work, declarations steer the story.** Fixing things on the cluster is what counts. What you say in the browser adds narrative context and can branch the story, but a declaration alone never earns points. See [Scoring and fair play](/play/scoring).

## Four drivers behind the story

The narrative is a blend of four things working together:

| Driver | What it does |
|--------|--------------|
| Scripted beats | Authored events and reveals that give the module its spine. |
| Clockwork chaos | Incidents that fire on a schedule whether or not you are ready. The world does not wait. |
| The reactive goose | The antagonist responds to what you do: escalating, misdirecting, striking where you are weak. |
| Player choice | Your decisions and declarations branch the story. |

## The four verbs

Each module mixes these in its own recipe. All four are real counterplay against the goose.

- **Investigate and deduce.** Read clues, trace causes, find the culprit.
- **Fix and restore.** Repair broken workloads, bring services back, stabilize.
- **Build and ship.** Create and deploy what the mission needs.
- **Harden and defend.** Lock things down and survive the goose's next move.

::media[Reading a failing pod in the terminal while the story beat appears in the browser](id=play-loop-read-act, alt="A terminal showing kubectl output next to the player view with the current story beat")

## Declaring and accusing

The browser lets you provide information the cluster cannot express on its own: findings, deductions, choices and, in some modules, accusations. These steer the story. In hidden-saboteur modules an accusation is how the endgame works (see [Modes and frames](/play/modes-and-frames)). Table talk, the in-game chat, is where the flock argues it out.

:::warning[Declarations are not points]
You cannot talk your way to a score. If you declare the cause is fixed and the cluster says otherwise, the cluster wins.
:::

## Hints

Honkbert gives hints on tap, and you can always ask. How direct he is depends on the session: warm and clear when things are calm, riddles and nudges as chaos rises. Read more on [The goose and chaos](/play/the-goose). The first-time experience is deliberately gentle: a small, survivable incident with hints available and no tutorial wall.

## Operating in your own tools

The game is tool-agnostic. `kubectl`, k9s, Lens, a script you wrote at midnight: all fine, because the game watches the cluster rather than your keystrokes. Your role decides what the cluster will let you do, since permissions are enforced by Kubernetes itself. See [Roles and the table](/play/roles-and-the-table).

:::tip
Ordinary Kubernetes skill transfers directly. Nothing in the game is a puzzle UI that you must learn before touching the cluster.
:::

## Honest consequences

The cluster is a sandbox and it is expendable. Breaking it is part of how the game teaches, and every scenario starts from a clean slate. Before a session begins, `goose doctor` checks that the cluster is reachable, your credentials work and a tool is present. See [Readiness](/get-started/readiness).

:::note[Status]
Verification against the real cluster, the story engine and the adaptive narrator are implemented. The browser screens for declarations, hints, accusation votes and table talk are still in progress per the roadmap.
:::
