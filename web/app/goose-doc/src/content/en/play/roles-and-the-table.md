---
title: Roles and the table
summary: Eight goose roles that change what you see, what the cluster lets you do, and what you can call on, plus how mixed-level tables and solo play work.
order: 2
---

Every player is a goose with a job. Roles are mechanical, not costumes: a role changes what you know, what you are allowed to touch and what special actions you can take. The full role descriptions are on the [Roles](/world/roles) page.

## What a role changes

1. **Information.** Different roles receive different clues, briefings and secrets. These arrive through private briefings in your player view, role-only clues in the cluster, secret objectives in the browser and whispers from Honkbert.
2. **Permissions.** Each role maps to real cluster access through a predefined RBAC template that the game stages. The security goose can touch RBAC; the developer goose cannot. **The cluster itself enforces this**, not the interface.
3. **Abilities.** Actions beyond cluster access, of four kinds: request reports (special read-only forensics), narrative favors (interview a character, pull a record), one-time interventions (briefly freeze chaos, force a reveal) and tool shortcuts (guided helpers for common tasks).

:::note
Permissions come from real Kubernetes RBAC. If your role cannot do something, `kubectl` will tell you so, exactly as it would at work.
:::

## The eight roles

| Role | Seat at the table |
|------|-------------------|
| On-call / SRE goose | The incident responder. Keeps the lights on, reads the vitals, leads the fix. |
| Developer goose | The builder. Deployments, configs, shipping what the mission needs. |
| Security goose | The guardian. RBAC, secrets, policies, catching breaches. |
| Observability goose | The detective. Logs, metrics, traces, the signal in the noise. |
| Network goose | The plumber. Services, ingress, DNS, traffic flow. |
| Release / CI goose | The quartermaster. Pipelines, releases, GitOps flows. |
| Lead / manager goose | The coordinator. Objectives, delegation, keeping the flock aligned. |
| Intern goose | The newcomer. Simpler tasks, mentor mechanics attached, a safe seat for beginners. |

::media[The role picker showing the eight geese and their seats](id=play-roles-picker, alt="Eight role cards, each with a distinct goose illustration")

Each role has its own look, so the security goose reads as security and the intern reads as intern. Modules recommend roles to bring to the table.

## Mixed-level tables

GOOSE is designed first for tables where skill varies widely: teams, classrooms, communities. A beginner and an expert should both be challenged and both be useful. Four mechanisms work together:

1. **Role-based difficulty.** Beginner-friendly roles carry simpler tasks, expert roles carry deeper ones. Same mission, different weight.
2. **Mentor mechanics.** Explaining, demonstrating or handing off a task earns rewards for both mentor and learner.
3. **Adaptive objectives.** Each player gets personal objectives matched to their level, alongside the shared mission.
4. **Open contribution.** One shared goal, and everyone contributes however they can. The fiction carries the difference, not a gate.

## Mentoring

Mentoring is a scored mechanic. It earns teamwork points, badge progress and career reputation, and **both sides benefit**. Asking for help is not a weakness here, and the intern role leans on it. Explaining a concept back to your mentor can earn badge progress.

## Solo play

There is no separate solo game. A group module played alone **scales down automatically**: fewer parallel tasks, the same story, the same verbs, the same quality of ending. One goose holds the whole mission. Solo and group play are equal citizens from day one.

:::tip
Want to try a module before bringing the team? Play it solo first. You will see the same story, just with fewer simultaneous fires.
:::

:::note[Status]
Role definitions, RBAC templates, abilities and solo auto-scaling are implemented in the engine. The browser screens for role selection, role swaps, mentoring and personal objectives are in progress per the roadmap.
:::

See also [Modes and frames](/play/modes-and-frames) for how roles play out in saboteur and gathering formats, and [Host controls](/run-extend/host-controls) for how a human host can help a struggling table.
