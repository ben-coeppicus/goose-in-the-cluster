---
title: Authoring modules
summary: The module YAML format, from identity and difficulty to beats, objectives, staging and chaos, with a minimal skeleton and validation.
order: 8
---

A module is an adventure: a story, objectives verified against a real cluster, a set of workloads to stage, and a chaos economy. Modules are plain YAML files, loaded and validated by the public `pkg/module` and `pkg/content` packages. Community authors can ship full modules from their own repositories (see [Extending goose](/run-extend/extending)).

This page describes the shape of the format. For what the official modules teach, see [Modules](/world/modules).

## One document per file

Every content document starts with a `kind` discriminator. For modules it is `kind: Module`. The loader reads every `.yaml` or `.yml` file in a directory tree and sorts documents by their kind (`Module`, `Company`, `Role`, `Badge`, `ChaosPack`, `ScoringVariant`, `Skin`, `Campaign`). A document without a kind is an error.

## The fields

### Identity and fit

| Field | Meaning |
| --- | --- |
| `slug`, `title`, `tagline`, `description` | Names and blurb; `description` is markdown |
| `companySlug` | The example company the module is set in (may be empty) |
| `campaignSlug` | Optional campaign the module belongs to |
| `lengthBand` | `short`, `medium`, `long` or `capstone` in the official content |
| `frames` | Which competitive frames it supports: `coop`, `race`, `saboteur`, `parallel`, `mastery` |
| `minPlayers`, `maxPlayers` | Table size; solo is `minPlayers: 1` |
| `difficulty` | `gentle`, `standard` or `spicy` in the official content |
| `hardening` | `relaxed`, `standard` or `hardened`: the cluster hardening the module expects |
| `clusterPaths` | `byo`, `provisioned` or both |
| `assumedKnowledge`, `recommendedRoles`, `concepts` | What players should know, which roles suit it, and the badge ids it exercises |
| `entryRequirements` | `tools`, `knowledge` and `clusterPaths` a table needs before play |
| `unlockGate` | Optional gentle gate locking the module |
| `endgame` | For saboteur frames: any of `vote`, `race`, `reveal`; empty means all three |

### Difficulty knobs

Five numbers describe how hard the module feels, each 0 to 100 except `conceptTier`, which is 1 to 5: `conceptTier`, `chaosIntensity`, `timePressure`, `informationScarcity` and `coordinationComplexity`.

### Scoring weights

`scoringWeights` weights the six dimensions: `speed`, `correctness`, `cost`, `style`, `learning` and `teamwork`. **They must sum to 1** (within 0.01) or validation fails. A [scoring variant](/run-extend/authoring-packs#scoring-variants) can replace them at run time. See [Scoring](/play/scoring).

### Replay modifiers

`availableModifiers` declares replayability options: `twists` (each with an `id`, `title` and `description`), `roleRotation`, `saboteurRotation` and `chaosSeeds`.

### Beats

`beats` are the scripted story moments. A beat has an `id`, `title`, `kind` (`scripted`, `chaos`, `reactive` or `choice`), `body` in markdown, optional `speaker`, `tone` and `summary`, and a `trigger`.

A trigger says when the beat fires with `on`: `phase` (with `phase`), `objective` (with `objectiveId`), `declaration` (with `declarationKind`), `time` (with `afterMinutes`), `manual`, `defeat` or `aftermath`. A `choice` beat carries `choices`, each with `options`. Beat ids must be unique.

### Objectives

`objectives` are what players do, verified by the cluster.

| Field | Meaning |
| --- | --- |
| `id`, `title`, `description` | Required id and title |
| `verb` | `investigate`, `fix`, `build` or `harden` |
| `verification` | `monitoring`, `declaration` or `hybrid` |
| `weight` | Share of the module |
| `scope` | `flock` or `session` for shared fate |
| `concepts` | Badge ids earned |
| `secret`, `assignedRoleIds` | Secret objectives and role assignment |
| `check` | A `kind` plus `params`; monitoring reads real cluster state |
| `hints` | Up to three levels, from nudge to near-answer |

The official checks include `podRunning`, `deploymentHealthy`, `networkPolicyExists`, `rbacTightened`, `resourceLimitsSet`, `secretRotated`, `cronjobSuspended` and `securityAudit`. Monitoring is the scoring authority: a declaration steers the story but never earns points alone.

### Staging

`staging` describes what the module deploys into the play area:

- `namespaces`: the play-area namespaces;
- `manifests`: Kubernetes objects as `apiVersion`, `kind`, `name`, `namespace` and a free-form `spec`. Optional `forObjectives` lists objective ids the manifest exists for; when solo auto-scaling folds all of them away, the manifest is not staged;
- `rbac`: which Role or ClusterRole template each role gets;
- `roleClues`: clues in the cluster that only one role can read.

### Chaos, briefings and quizzes

- `chaos`: `budget`, `regenPerMinute`, `packs` (slugs), `tierThresholds` (escalation tier 2 to 5 mapped to minutes) and `directorMode` (`adaptive` or `manual`).
- `briefings`: per-role private briefings with optional `roleNotes` and `whispers`.
- `quizzes`: `pre`, `post` or `debrief` phases with multiple-choice `questions`.

## A minimal skeleton

```yaml
kind: Module
slug: my-first-module
title: My First Module
description: |
  A short description in markdown.
companySlug: ""
lengthBand: short
frames: [coop]
minPlayers: 1
maxPlayers: 8
difficulty: gentle
hardening: relaxed
clusterPaths: [byo, provisioned]
recommendedRoles: [sre]
concepts: [pods]
entryRequirements:
  tools: [kubectl]
difficultyKnobs:
  conceptTier: 1
  chaosIntensity: 10
  timePressure: 0
  informationScarcity: 5
  coordinationComplexity: 5
scoringWeights:
  speed: 0.10
  correctness: 0.30
  cost: 0.05
  style: 0.10
  learning: 0.35
  teamwork: 0.10
beats:
  - id: welcome
    title: Welcome
    kind: scripted
    body: Something is wrong with a pod.
    trigger:
      on: phase
      phase: adventure
objectives:
  - id: fix-the-pod
    title: Fix the pod
    verb: fix
    verification: monitoring
    weight: 1.0
    scope: flock
    concepts: [pods]
    check:
      kind: podRunning
      params:
        namespace: my-play-area
        name: my-app
    hints:
      - Which pod is not Ready?
staging:
  namespaces: [my-play-area]
  manifests: []
chaos:
  budget: 20
  regenPerMinute: 1
  packs: [workload-mischief]
  directorMode: adaptive
```

:::tip
Start from this skeleton, list one objective, and get it passing validation. Add beats, hints, briefings and chaos once the bones are valid.
:::

## Validate

```shellsession
$ goose content validate ./my-content
$ goose content list --path ./my-content
```

`validate` applies the same rules the operator does and prints errors and warnings. Errors include a module with no beats or no objectives, scoring weights that do not sum to 1, a duplicate objective or beat id, an invalid verb or verification, and a manifest whose `forObjectives` names an unknown objective. Warnings cover cross-references: an unknown company, an unknown badge id in `concepts`, or a campaign naming an unknown module.

## Try it

Point a running operator at your repository to play your module:

```shellsession
$ goose content sources add https://example.com/my-goose-content.git --ref main
$ goose content sources sync SOURCE_ID
```

:::note[Status]
Community validation and an open library of published community content are planned (see the project roadmap) but not shipped. For now, validate locally and share your repository.
:::

Next: [chaos packs, roles, skins and scoring variants](/run-extend/authoring-packs).
