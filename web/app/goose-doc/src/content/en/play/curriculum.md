---
title: Curriculum and badges
summary: GOOSE teaches by story, not syllabus. Mastery badges record what you demonstrated, and the capstone guarantees the whole map is covered.
order: 7
---

There is no lesson one. You are dropped into a company with a problem, and you learn what the problem demands.

## Story-driven emergence

Concepts are not organized into enforced topic tracks. They appear where the narrative needs them. A mystery about nightly outages teaches crash loops because the story demands it, not because a syllabus says so. Learning is incidental but real, and it is recorded.

The scope of the first version covers:

- Core Kubernetes concepts and operations
- DevSecOps and security: RBAC, secrets, policies, supply chain, hardening
- CI/CD and GitOps
- Observability: logs, metrics, traces, alerting
- Networking and traffic: services, ingress, DNS, network policies, mesh basics
- Containers and Linux basics

After playing, you should be able to explain core concepts, operate a cluster (diagnose, scale safely, roll out without breaking things) and handle incidents calmly. Certification exam preparation is explicitly not a goal of the first version.

## Mastery badges

The concept map is fine-grained: **56 concepts**, each one a mastery badge. A badge is earned through **verified play**: you demonstrated the concept against the real cluster, not by ticking a box. Badges come in three tiers: Foundations, Operator and Specialist.

| Domain | Badges |
|--------|--------|
| Workloads | 17 |
| Security | 10 |
| Observability | 7 |
| Networking | 8 |
| CI/CD | 6 |
| Storage | 4 |
| Cross-cutting cluster skills (namespaces, labels, quotas, scheduling) | 4 |

Browse every badge, with the concept behind it, on [Badges & concepts](/world/badges).

::media[The badge shelf with earned and unearned concepts](id=play-curriculum-badges, alt="A grid of mastery badges, some lit and some greyed out")

:::note
Learning evidence is more than badges alone. It combines badges from verified play, debrief comprehension checks, optional pre and post quizzes, retention and replay signals, and instructor feedback.
:::

## The catalog covers the map

The launch catalog is one cold open, three standalone modules and a capstone:

| Slot | Module | Length |
|------|--------|--------|
| Cold open | First Day on the Job | Short |
| Module | Fleet Fever | Short |
| Module | The Night Outage | Medium |
| Module | The Audit | Long |
| Capstone | The GaggleCorp Incident | Up to four days |

Each has its own entry on the [Modules](/world/modules) page, for example [The Night Outage](/world/modules/the-night-outage). The three standalone modules each lean toward a different domain, and each company in the [world](/world/companies) leans toward a teaching domain too: workloads and resources, networking and delivery, and security.

## The capstone is the guarantee

Because concepts show up wherever the story needs them, any single module only touches some of the map. The **capstone is the coverage guarantee**: one continuous four-day saga designed to exercise every concept and every competitive frame. If you play it, the map is covered. See [Progression and campaigns](/play/progression) and [Campaigns](/world/campaigns).

## Difficulty is separate from the map

Concept tier is one of five dials tuning a module's challenge, alongside chaos intensity, time pressure, information scarcity and coordination complexity. A beginner-friendly module is not a lesser module. It is the same game with the dials set low.

:::tip
Not sure what you already know? Start with the cold open, then check the entry requirements shown for each module: assumed knowledge, recommended roles and time budget.
:::

:::note[Status]
The badge definitions and the engine's verified-play evidence are implemented. The in-browser badge shelf and career displays are in progress per the roadmap.
:::
