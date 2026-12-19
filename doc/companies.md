# Companies — Casts, Applications & Problem Catalogs

Status: **Agreed** (C5; locked in final review). Names, casts, applications,
and problems below are confirmed.

Each company ships **3–4 fully working applications** with **built-in
scheduled data generators**, a **full cast of 3–5 key geese**, and a
**problem catalog of 8–12 incidents**. Architecture style is **mixed per
company**. Difficulty is an **ordered progression**, and each company
**leans to a teaching domain**.

| Company | Difficulty | Domain lean | Architecture |
|---------|-----------|-------------|--------------|
| Featherworks | 1 — easiest | Workloads & resources | Modular monolith + workers |
| Honkart | 2 — medium | Networking & delivery | Microservices |
| St. Gander's | 3 — hardest | Security / DevSecOps | Segmented services |

---

## Featherworks — IoT / manufacturing (easiest)

**Premise.** A smart-device maker where the fleet never sleeps and the
factory floor runs on duct tape and good intentions. Telemetry floods in,
OTA updates go out, and someone has to keep the line moving.

**Architecture.** A modular monolith core plus worker services — a gentle
introduction to workloads and resources.

**Applications (4).**

| App | Role |
|-----|------|
| fleet-registry | Monolith core: device registry & management API |
| telemetry-ingest | Worker: ingests device telemetry (scheduled generator) |
| ota-updater | Job/CronJob: rolls out firmware updates |
| factory-dashboard | Frontend: the manufacturing floor view |

**Cast (4).** Foreman Goose (ops lead), Firmware Goose (OTA developer),
Telemetry Goose (data/observability), and an Intern Goose.

**Problem catalog (10) — workloads & resources.**

1. Crash-looping telemetry-ingest from a bad config.
2. OOMKilled ingest under a telemetry flood (resource limits).
3. OTA CronJob overlaps / runs too long (concurrency).
4. Failed fleet-registry rollout (bad image).
5. Pending pods — insufficient resources / wrong requests.
6. A misconfigured probe kills healthy pods.
7. Telemetry generator floods the ingest (scaling/HPA).
8. A stuck Job blocks firmware updates.
9. ConfigMap drift breaks ingest.
10. Node pressure evicts pods.

---

## Honkart — e-commerce / retail (medium)

**Premise.** An online megastore where flash sales melt the checkout and
merchandising blames platform. Home of **The Night Outage**.

**Architecture.** Microservices — the natural home for networking and
delivery lessons.

**Applications (4).**

| App | Role |
|-----|------|
| storefront | Frontend service |
| cart | Cart service |
| checkout | Checkout service (the one that keeps dying) |
| payments | Payments service |

Supporting: search, and a flash-sale traffic generator.

**Cast (5).** Platform Goose (SRE lead), Merchandising Goose (business,
blames platform), Checkout Goose (developer), Payments Goose, and an Intern
Goose.

**Problem catalog (10) — networking & delivery.**

1. **The Night Outage** — the rogue CronJob (flagship module).
2. Service selector mismatch — no traffic to checkout.
3. Ingress misroute — storefront 404s.
4. DNS resolution failure between services.
5. A bad nightly rollout (deployment).
6. Flash-sale traffic spike overwhelms checkout (HPA/limits).
7. A NetworkPolicy blocks payments.
8. A canary goes wrong (progressive delivery).
9. Cart service-discovery failure.
10. An expired ingress TLS certificate.

---

## St. Gander's Medical Center — healthcare (hardest)

**Premise.** A hospital network balancing patient care, privacy, and an
audit trail that never sleeps. The stakes are real; the goose is not.

**Architecture.** Segmented services with strict boundaries — the home for
security and DevSecOps.

**Applications (4).**

| App | Role |
|-----|------|
| records-service | Patient records |
| scheduling | Appointments |
| privacy-audit | Audit & compliance |
| patient-portal | Frontend |

Supporting: billing.

**Cast (5).** Chief Medical Goose (leadership), Privacy Goose
(security/compliance), Records Goose (developer), Night-shift Goose (ops),
and an Intern Goose.

**Problem catalog (10) — security / DevSecOps.**

1. An over-permissive RBAC role.
2. A leaked secret (database credentials).
3. A suspicious / unscanned image.
4. Missing network segmentation — records reachable.
5. ServiceAccount token misuse.
6. Audit logging disabled or full of gaps.
7. A secret that was never rotated.
8. A pod-security-standard violation (privileged pod).
9. The privacy audit finds an exposed endpoint.
10. Lateral movement via a misconfigured policy.

---

## Notes

- All applications are fully working and generate realistic data on a
  schedule (FR-58); the problem catalogs are what the goose draws from and
  what modules are built on.
- The ordered progression and domain leans guide the curriculum; the
  capstone (GaggleCorp) exercises everything.
- Casts, app names, and specific problems are confirmed (locked in final
  review).
