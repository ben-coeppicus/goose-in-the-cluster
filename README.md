<div align="center">

# 🪿 GOOSE — In the Cluster

**A production cluster is on fire. The goose did it. Probably.**

[![Release](https://img.shields.io/github/v/release/ben-coeppicus/goose-in-the-cluster?include_prereleases&sort=semver&label=release)](https://github.com/ben-coeppicus/goose-in-the-cluster/releases)
[![Build / CI](https://github.com/ben-coeppicus/goose-in-the-cluster/actions/workflows/ci.yml/badge.svg)](https://github.com/ben-coeppicus/goose-in-the-cluster/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/ben-coeppicus/goose-in-the-cluster)](https://github.com/ben-coeppicus/goose-in-the-cluster/blob/main/go.mod)
[![License: PolyForm Noncommercial](https://img.shields.io/badge/license-PolyForm%20Noncommercial%201.0.0-blue)](LICENSE)

<!-- TODO: add banner/logo at assets/banner.png -->
![GOOSE — In the Cluster banner](assets/banner.png)
*TODO: banner / logo goes here.*

</div>

---

## What is this?

**GOOSE: In the Cluster** is a story-driven adventure game that teaches you
Kubernetes, DevSecOps, and the dark art of keeping a cluster alive — by
making you actually do it.

You and your flock are geese with jobs at fictional companies. You take on
D&D-style mission modules, alone or in a group of up to 30+, on a **real
Kubernetes cluster**. You operate it with your own tools — kubectl, k9s,
Lens, whatever you love — while a local web app tells the story, tracks the
objectives, and hosts the table talk.

Meanwhile **Honkifer**, a mischievous chaos goose, breaks things, lies, and
escalates. Your job: investigate, fix, build, and harden your way to victory
before the night gets worse. There are no hard fails — every run ends in a
debrief, some badges, and lessons you'll actually remember.

It's free, it's open source, and it's deeply unserious about geese and very
serious about teaching you real operations.

## 🎬 See it in action

<!-- TODO: record real gameplay — VHS for the terminal, web capture for the apps -->
![Terminal gameplay](assets/demo-terminal.gif)
![Web app gameplay](assets/demo-web.gif)

*TODO: real gameplay recordings — the terminal and the web apps, in an actual
game. Coming with the first playable build.*

## How it works

1. **Install the goose CLI** and run it locally.
2. **Create or join a session.** Creating one picks a cluster; goose deploys
   the **goose-operator** into it. The operator holds the actual game.
3. **Play.** Your personal web app (**goose-player**) runs on localhost; a
   shared big-screen view (**goose-stage**) narrates for the room; the docs
   live in **goose-doc**. You do the real operating in your own tools.

Bring your own cluster, or let goose provision a fresh, disposable one for
you. Break everything. Reset. Learn. Repeat.

## The world

Three standalone companies, each with a full cast of goose characters, real
working applications, and a catalog of very real problems:

- **Honkart** — an online megastore where flash sales melt the checkout.
- **Featherworks** — an IoT maker whose telemetry floods and OTA updates go
  sideways.
- **St. Gander's Medical Center** — a hospital network balancing care,
  privacy, and an audit trail that never sleeps.

Two geese run the show: **Honkbert**, your guide — whose voice curdles from
warm and helpful to chaotic and taunting as the night falls apart — and
**Honkifer**, the trickster you're trying to outsmart.

From a guided first-day crash-loop to a four-day **GaggleCorp** saga, the
adventures cover the whole curriculum: workloads, networking, security,
observability, delivery, and the containers-and-Linux basics underneath.

## Highlights

- 🎲 **Adventure modules** — story, objectives, and a chaos engine, not quizzes.
- 🧑‍🤝‍🧑 **Solo or group** — one core loop, scaled; mixed-level tables welcome.
- 🛠️ **Tool-agnostic** — play with kubectl, k9s, Lens, or anything you like.
- 🕵️ **Hidden-saboteur, races, co-op, and scored mastery** — five ways to play.
- 📈 **Real progression** — badges, goose ranks, and a career that persists.
- 🧩 **Extensible** — add your own modules, chaos packs, roles, and skins.
- 🌍 **Six languages** — English, German, French, Spanish, Traditional and
  Simplified Chinese.

## Getting started

> 🚧 **Heads up:** GOOSE is in early development. The design is complete; the
> first playable build is on the way. This section describes how it will work.

goose is installed with a **one-line install script** (coming with the first
release). Once installed, just run `goose` in a terminal: a guided dialog looks
at what is configured on your machine, then walks you through creating a
cluster, using your own, or joining a session, and on to picking a module and
starting the run. Everything it does is also available as scriptable commands
(`goose session create`, `goose doctor`, …), and goose checks that you're ready
before the chaos starts.

**What you'll need:**

- A Kubernetes cluster — bring your own (any conformant Kubernetes), or a
  Hetzner account so goose can provision a disposable one for you.
- Any tool you like to operate a cluster (kubectl, k9s, Lens, …).
- A sense of humor. The goose is not sorry.

## The design

The entire game and architecture are documented in clean markdown in
[`doc/`](doc/design-process.md) — vision, core gameplay, modes and roles,
progression, the world and modules, architecture, and the full requirements.
If you want to know *why* something is the way it is, it's written down.

## Under the hood

- **Web:** Svelte + SvelteKit, TypeScript, daisyUI, Lucide icons, and a
  code-defined 2D SVG goose rig (GSAP for animation).
- **Go:** the Charm v2 ecosystem for the terminal, Cobra + Viper for the CLI,
  the official Kubernetes SDKs, and Pulumi for provisioning.
- **API:** an OpenAPI-defined operator.
- **Principle:** official SDKs and existing libraries everywhere — we don't
  reinvent what already exists.

## 🪿 License & commercial use

GOOSE is source-available under the
[PolyForm Noncommercial License 1.0.0](LICENSE). It is **free for
noncommercial use**: personal learning, hobby and self-organized groups,
research, and teaching or study at educational and nonprofit institutions.
Go learn, go teach, go break clusters with your friends.

**Commercial use is not permitted without a license**, and all commercial
rights are reserved. This includes using it to run paid or company-run training.
Not sure whether your use qualifies? Ask before you start.

### Commercial edition

**bcp-education** provides a commercial edition with extra features and
central management, and holds the sole right to it. Licenses are available
from **bcp-education**.

For commercial licensing, contact **bcp-education**.
<!-- TODO: add bcp-education contact / URL -->

---

<div align="center">

*Honk responsibly. The cluster remembers.*

</div>
