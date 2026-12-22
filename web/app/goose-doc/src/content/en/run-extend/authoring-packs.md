---
title: Chaos packs, roles, skins and scoring variants
summary: The other four content types, one section each, with their fields and a minimal example.
order: 9
---

Besides modules, community authors can add four more kinds of content. Each is a YAML document with its own `kind`, defined by a public `pkg/` package, and validated by `goose content validate`. See [Authoring modules](/run-extend/authoring) for the shared basics.

## Chaos packs

A chaos pack is a named collection of incidents the chaos goose can draw from. Modules opt in with `chaos.packs`. Packs live in `pkg/chaos`.

`kind: ChaosPack` has `slug`, `title`, `description`, `layers` and `incidents`. The four mischief **layers** are `workload`, `infrastructure`, `security` and `misinformation`.

Each incident has:

| Field | Meaning |
| --- | --- |
| `id`, `title`, `summary` | Identity and a plain description |
| `layer` | One of the four layers; required |
| `cost` | What it costs from the chaos budget; 0 or more |
| `minTier` | The escalation tier at which it may appear |
| `severity` | `low`, `medium` or `high` |
| `effect` | A `kind` plus string `params`, interpreted against the real cluster |

The official packs use effect kinds such as `scaleDown`, `deletePod`, `badConfig`, `dnsTrouble`, `leakSecret`, `overpermissiveRBAC` and `falseLog`. The misinformation layer plants false signals such as misleading log lines; the game's narrator may riddle and mock but never states anything false.

```yaml
kind: ChaosPack
slug: my-mischief
title: My Mischief
layers: [workload]
incidents:
  - id: delete-a-pod
    title: Delete a Pod
    layer: workload
    cost: 8
    minTier: 1
    severity: low
    effect:
      kind: deletePod
      params:
        namespace: my-play-area
        name: my-app
```

:::note
The chaos actuator interprets the `effect.kind`. Reuse the official kinds unless you are also extending the engine; a kind the actuator does not know cannot affect the cluster.
:::

## Roles

A role is a goose job at the table. It maps to real cluster RBAC, grants abilities and carries information only that role has. Roles live in `pkg/role`.

`kind: Role` has `id`, `title`, `description`, `rbacTemplate` (the Role or ClusterRole template staged for it), `character` (which goose look to draw), `information` (private knowledge lines) and `abilities`.

An **ability** has `id`, `name`, `description`, `uses` (0 means unlimited) and a `kind`:

| Kind | What it is |
| --- | --- |
| `report` | A read-only forensics report |
| `favor` | A narrative favor |
| `intervention` | A one-time intervention in the game |
| `shortcut` | A guided tool shortcut |

The launch roster is `sre`, `developer`, `security`, `observability`, `network`, `release`, `lead` and `intern`. See [Roles](/world/roles) and [Roles and the table](/play/roles-and-the-table). Because player permissions are enforced by the cluster, a new role needs a matching RBAC template; a role can never see more than its template allows.

```yaml
kind: Role
id: auditor
title: Audit Goose
rbacTemplate: goose-auditor
abilities:
  - id: evidence-report
    kind: report
    name: Evidence Report
    uses: 2
```

## Skins

A skin restyles existing modules without changing their objectives: a new setting, a new company and rewritten narration. Skins live in `pkg/skin`.

`kind: Skin` has `slug`, `title`, `description`, `moduleSlugs` (which modules it applies to), an optional `companySlug` that swaps the company, and `narrative`, a map from beat id to replacement text.

```yaml
kind: Skin
slug: my-module-in-the-factory
title: My Module, Factory Edition
moduleSlugs: [my-first-module]
companySlug: featherworks
narrative:
  welcome: |
    The same problem, but the pager goes off on the factory floor.
```

Run a skin with `goose host run start MODULE --skin SLUG`.

## Scoring variants

A scoring variant is an alternative weighting of the six dimensions: `speed`, `correctness`, `cost`, `style`, `learning` and `teamwork`. Variants live in `pkg/scoring`.

`kind: ScoringVariant` has `slug`, `title`, `description`, optional `frames` it suits, and `weights`. **The weights must sum to 1** (within 0.01).

```yaml
kind: ScoringVariant
slug: my-careful-run
title: Careful Run
frames: [mastery]
weights:
  speed: 0.05
  correctness: 0.40
  cost: 0.10
  style: 0.10
  learning: 0.25
  teamwork: 0.10
```

Run one with `goose host run start MODULE --scoring SLUG`. The official variants (balanced, speed run and thoroughness) show the spread; see [Scoring](/play/scoring) for how the dimensions are measured.

## Putting it together

Put all your files in a repository, check them with `goose content validate`, and point an operator at it with `goose content sources add`. A chaos pack is chosen at run time with `--chaos-pack`, a skin with `--skin`, a scoring variant with `--scoring`.
