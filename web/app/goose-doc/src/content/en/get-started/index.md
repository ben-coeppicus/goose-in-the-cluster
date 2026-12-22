---
title: Get started
summary: What GOOSE is, how a session runs, and the shortest path from nothing to your first incident.
order: 0
---

GOOSE: In the Cluster is a story-driven game that teaches Kubernetes and DevSecOps on a **real
cluster**. A chaos goose breaks things; you and your flock find out why and fix it, using the tools
you would use at work. The comedy is dry office satire (pager duty at 3am, postmortems that blame a
waterfowl). The skills underneath are real.

:::note[Status]
GOOSE is in early development. The design is complete and the CLI, operator and content are built, but
the first playable release (with the install script and prebuilt binaries) is still on the way. These
pages describe how the game works and how to build and try it from source today.
:::

## How a session works

:::steps
1. **Install the goose CLI** on your machine. It is your entry point to everything.
2. **Create or join a session.** Creating one means picking a cluster; goose then deploys the
   goose-operator into it. The operator holds the actual game.
3. **Play.** Your personal view (goose-player) runs on `localhost`. A shared view (goose-stage) narrates for the room.
   You do the real operating in your own tools.
:::

::media[A session from the terminal and the browser, side by side](id=get-started-overview, alt="The goose CLI next to goose-player and goose-stage")

## The three web apps

| App | Where it runs | What it is |
| --- | --- | --- |
| **goose-player** | `localhost`, started when you join | Your personal view: story, objectives, hints, your role. |
| **goose-stage** | Served by the operator | The shared, read-only presentation, usually on a big TV. |
| **goose-doc** | Served by the operator | These docs. |

Operating itself never happens in the browser. Use `kubectl`, k9s, Lens, scripts, whatever you like.

## Where to next

- [Install goose](/get-started/install): requirements and getting the CLI.
- [Your first game](/get-started/first-game): from `goose` to a fixed pod.
- [Readiness checks](/get-started/readiness): what `goose doctor` verifies.
- [Solo or with a flock](/get-started/solo-and-flock): how many people you need.
- Curious about the game itself? Start with [Play](/play).
