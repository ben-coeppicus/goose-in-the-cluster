---
title: Play
summary: What a GOOSE session feels like, from the table to the debrief, and where to read more.
order: 0
---

GOOSE is a story you play on a **real Kubernetes cluster**. You are a goose with a job at a fictional company. Something is going wrong in the cluster, and a mischievous goose is making it worse. You and your flock investigate, fix, build and defend using the tools you already like: `kubectl`, k9s, Lens, scripts, anything. The browser tells the story and keeps score. The cluster is the game board.

It is a dry office satire with real skills underneath. The standups and Jira tickets are jokes. The crash loops are not.

## What a session looks like

:::steps
1. **The table.** Someone creates a session and picks a cluster. Everyone else joins with the goose CLI. You pick a module from the catalog, check its entry requirements and take your seats, or sit down solo.
2. **The brief.** The story, the company and the cast. Honkbert, the guide goose, sets the scene.
3. **The adventure.** You play on the real cluster. The story engine drives events, you act in your own tools, and the browser narrates and tracks progress.
4. **The reckoning.** The module resolves. Objectives are tallied, choices are weighed and the ending is told.
5. **The debrief.** An after-action review of what broke, what you fixed and what you learned.
6. **The reset.** The cluster is reset or disposed of. Pick another module, or replay this one.
:::

::media[A flock at the table: shared stage on the TV, personal views on laptops](id=play-session-table, alt="A group around a TV showing the shared stage view while players work in terminals")

:::note[Status]
The game engine behind all of this (story, chaos, scoring, roles, endings) is implemented. The browser views, goose-player and goose-stage, are still being built according to the project roadmap, so screenshots and recordings on these pages will arrive later.
:::

## Where the browser fits

The browser is the storybook and mission board. It carries six things: story and briefings, objectives and progress, read-only cluster vitals, hints and debrief, the lobby and catalog, and table talk. Operating happens in your own tools. The game never asks you to use a particular one.

Two views exist. **goose-player** is your personal view, served on your own machine. **goose-stage** is the shared presentation for everyone at the table, usually on a big TV.

## Read on

| Page | What it covers |
|------|----------------|
| [The core loop and the verbs](/play/core-loop) | What you actually do, moment to moment. |
| [Roles and the table](/play/roles-and-the-table) | Eight roles, mixed-level tables, mentoring, solo play. |
| [Modes and frames](/play/modes-and-frames) | Co-op, saboteur, races, parallel runs, mastery, and gatherings. |
| [Scoring and fair play](/play/scoring) | Six dimensions, and why the cluster is the judge. |
| [The goose and chaos](/play/the-goose) | The antagonist, its limits, and its honest guide. |
| [Debrief and endings](/play/debrief) | There is no hard fail. |
| [Curriculum and badges](/play/curriculum) | What you learn, and how it is recorded. |
| [Progression and campaigns](/play/progression) | What carries over between sessions. |

New here? Start with [Get started](/get-started), then come back.

:::tip
You never need to bring a production cluster. Sessions run on a disposable cluster that is expendable by design. See [Clusters](/run-extend/clusters) for the two ways to get one.
:::
