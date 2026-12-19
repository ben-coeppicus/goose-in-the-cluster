# Curriculum — Concepts, Badges & the Launch Catalog

Status: **Agreed** (C2, C7; locked in final review). Module titles and the
capstone company name are confirmed.

## The concept / mastery-badge map

Fine-grained: **~56 concepts** across seven domains. Each concept is a
mastery badge earned through verified play. Badge tiers: **F**oundations,
**O**perator, **S**pecialist. The capstone exercises every concept.

### A. Containers & Linux basics

| # | Concept | Tier |
|---|---------|------|
| 1 | Container images & layers | F |
| 2 | Registries & pulling | F |
| 3 | Processes & signals (PID 1, SIGTERM) | F |
| 4 | Resource requests & limits | F |
| 5 | Environment variables & args | F |
| 6 | Filesystems & volume basics | F |
| 7 | Linux permissions & users | O |

### B. Core Kubernetes workloads

| # | Concept | Tier |
|---|---------|------|
| 8 | Pods | F |
| 9 | ReplicaSets | F |
| 10 | Deployments & rollouts | F |
| 11 | Rollbacks | O |
| 12 | StatefulSets | O |
| 13 | DaemonSets | O |
| 14 | Jobs | O |
| 15 | CronJobs | O |
| 16 | Init containers & sidecars | S |

### C. Networking & traffic

| # | Concept | Tier |
|---|---------|------|
| 17 | Services (ClusterIP) | F |
| 18 | NodePort & LoadBalancer | O |
| 19 | Ingress | O |
| 20 | DNS & service discovery | F |
| 21 | Network policies | S |
| 22 | Endpoints & selectors | O |
| 23 | Port-forwarding & debugging | O |
| 24 | Service mesh basics | S |

### D. Configuration & storage

| # | Concept | Tier |
|---|---------|------|
| 25 | ConfigMaps | F |
| 26 | Secrets | F |
| 27 | PersistentVolumes & claims | O |
| 28 | StorageClasses | O |
| 29 | Volume mounts | F |
| 30 | Downward API | S |

### E. Observability

| # | Concept | Tier |
|---|---------|------|
| 31 | Logs & reading them | F |
| 32 | Events | F |
| 33 | Metrics & resource usage | O |
| 34 | Probes (liveness/readiness/startup) | O |
| 35 | Tracing basics | S |
| 36 | Alerting | O |
| 37 | Ephemeral debug containers | S |

### F. Security / DevSecOps

| # | Concept | Tier |
|---|---------|------|
| 38 | RBAC (roles & bindings) | O |
| 39 | ServiceAccounts | O |
| 40 | Security contexts | O |
| 41 | Pod security standards | S |
| 42 | Secret management & rotation | S |
| 43 | Image scanning & supply chain | S |
| 44 | Network segmentation | S |
| 45 | Audit logging | S |

### G. CI/CD & GitOps

| # | Concept | Tier |
|---|---------|------|
| 46 | Pipelines & stages | O |
| 47 | Declarative manifests | F |
| 48 | GitOps sync & drift | S |
| 49 | Progressive delivery (canary/blue-green) | S |
| 50 | Helm & templating | O |
| 51 | Kustomize & overlays | O |

### H. Cross-cutting cluster skills

| # | Concept | Tier |
|---|---------|------|
| 52 | Namespaces & isolation | F |
| 53 | Labels & annotations | F |
| 54 | Resource quotas & limit ranges | S |
| 55 | Scheduling (affinity, taints/tolerations) | S |
| 56 | Autoscaling (HPA) | O |

## The launch catalog

Cold open + three modules (one per company, balanced across length bands) +
the capstone. Titles are confirmed.

| Slot | Title (proposed) | Company | Band | Verbs | Frame |
|------|------------------|---------|------|-------|-------|
| Cold open | **First Day on the Job** | any / neutral | short | fix | co-op, solo |
| Module 1 | **Fleet Fever** | Featherworks | short (15–30) | fix, build | co-op / scored |
| Module 2 | **The Night Outage** | Honkart | medium (30–60) | investigate, fix | co-op + hidden saboteur |

The Night Outage is designed end-to-end in **modules.md**.
| Module 3 | **The Audit** | St. Gander's | long (60–120) | harden, investigate | co-op / scored |
| Capstone | **The GaggleCorp Incident** | GaggleCorp (new) | 4-day epic | all | all frames |

- **The Night Outage (Honkart)** is the flagship first module — the
  night-outage mystery, designed end-to-end in the module round.
- **First Day on the Job** is the cold open: a crash-looping pod, small and
  survivable, hints on tap, always open (never gated).
- The three modules span the verbs and the difficulty knobs; together with
  the capstone they cover the concept map.

## The capstone — a new mega-company

The 4-day saga is set at **GaggleCorp**, a brand-new conglomerate built for
the finale — large enough to exercise every concept and every frame. It is
not one of the three standalone companies; it is the event that brings the
whole curriculum together. It is **flock-scale (5–12)**, runs **full-day**
immersive sessions, and is **adaptive** to the group. Full design in
modules.md.

Four-day arc:

| Day | Theme | Focus | Frame |
|-----|-------|-------|-------|
| 1 | Welcome to GaggleCorp | foundations, workloads, the lay of the land | co-op |
| 2 | Ship It | delivery, networking, configuration | race / scored |
| 3 | Lock It Down | security, observability, hardening | hidden saboteur |
| 4 | The Grand Incident | a cascading multi-system outage; finale and aftermath | co-op + scored finale |

Each day ends on a cliffhanger; the saga is one continuous story.

## Coverage guarantee

Story-driven emergence means concepts appear where the narrative needs them.
The badge map records what each player actually demonstrated, and the
**capstone is the coverage guarantee** — an adventure designed to exercise
all ~56 concepts.
