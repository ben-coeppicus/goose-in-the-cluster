# Content — World & Foundations

Status: **Agreed** (C1, confirmed in C2)

## The world

GOOSE is a **dry office satire**: geese with jobs, standup meetings, Jira
tickets, pager duty at 3am, and postmortems that assign blame to a waterfowl.
The comedy is wry workplace humor; the skills underneath are real.

The launch world is **three standalone companies**, each with a **full cast**
— named goose characters, an org chart, and internal politics that modules
reference. The companies do not share a universe; each is its own story.

## The three starter companies

Each company ships fully working applications, a full cast, and a problem
catalog (detailed in the module round).

| Company | Industry | Premise |
|---------|----------|---------|
| **Honkart** | E-commerce / retail | An online megastore where flash sales melt the checkout and merchandising blames platform. |
| **Featherworks** | IoT / manufacturing | A smart-device maker whose fleet telemetry floods in and OTA updates go sideways. |
| **St. Gander's Medical Center** | Healthcare | A hospital network balancing patient care, privacy, and an audit trail that never sleeps. |

Example application directions (fully working, see fidelity below):

- **Honkart** — storefront, cart, checkout, payments, search, and a
  flash-sale traffic generator.
- **Featherworks** — device-telemetry ingestion, fleet registry, OTA update
  service, edge gateway, and a manufacturing dashboard.
- **St. Gander's** — records service, scheduling, privacy/audit service,
  billing, and a patient portal.

## Application fidelity

The example applications are **fully working, deployable services** — not
mocks. They **generate realistic, functioning data on a schedule**: traffic,
records, telemetry, and events that look and behave like production. This
makes the cluster feel alive and gives the monitoring real signals to read,
so problems and fixes are genuine.

## The two geese

The goose is **two distinct characters**:

### Honkbert — the guide goose

The friendly face that teaches, hints, and narrates — but see the adaptive
narrator below. Honkbert is not a fixed, soothing presence; he curdles as the
night goes wrong.

### Honkifer — the chaos goose

A **mischievous trickster**. The chaos is mischief, not malice — pranks,
misdirection, and escalating sabotage. Beatable, and a little lovable. The
rival players outsmart.

## The adaptive narrator — a core mechanic

Honkbert's **voice and hint directness scale with the session's difficulty
and chaos**:

- **Calm / low chaos** — warm, patient, clear. Hints are direct and helpful.
- **Rising chaos** — terse, cryptic, and wry; hints become riddles and nudges.
- **Peak chaos** — **chaotic and evil**: taunting and leaning into the mayhem.
  The narrator becomes part of the storm.

This ties to the goose's escalation tiers and the information-scarcity
difficulty knob: difficulty is *felt in the voice*. Hint reliability is a
deliberate design lever.

**Fairness boundary (agreed):** even at peak chaos, Honkbert is **cryptic and
taunting but never states anything false**. He may riddle, omit, and mock —
never lie. High difficulty stays fair.

## Player geese

Player geese use **role-based appearance**: each role has a distinct flat-vector
look (the security goose reads as security, the intern as intern). Eight role
variants, rendered as code-defined SVG cutouts (a base rig plus role accessory
parts and palette), with the static fallback preserving accessibility.

## Tone guide

All content — briefings, hints, debriefs, company fiction — speaks in **dry
office satire**: the language of standups, tickets, SLAs, and postmortems,
played straight enough to be funny and real enough to teach.

## Where the content lives

The concept/badge map, the launch module catalog, and the capstone outline
are in **curriculum.md**. Per-company casts, application specs, and problem
catalogs are in **companies.md**; module designs are in **modules.md**.
