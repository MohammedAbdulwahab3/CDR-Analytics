# Telecom CDR Analytics Platform
### Project Documentation & Technical Report

| | |
|---|---|
| **Project** | Lawful-Interception CDR (Call Detail Record) Analytics Platform |
| **Type** | Polyglot, container-orchestrated analytics system (internal demo / educational build) |
| **Context** | INSA Ethiopia internal demo |
| **Document version** | 2.0 |
| **Date** | 2026-06-19 |
| **Status** | Working build — all layers implemented and verified |
| **Data classification** | 100% synthetic (Faker-generated); no real subscriber data |

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [Introduction](#2-introduction)
   - 2.1 Background
   - 2.2 Statement of the Problem
   - 2.3 Motivation & Significance
3. [Objectives](#3-objectives)
4. [Scope and Limitations](#4-scope-and-limitations)
5. [Domain Background](#5-domain-background)
6. [System Overview & Architecture](#6-system-overview--architecture)
7. [Technology Stack](#7-technology-stack)
8. [Methodology](#8-methodology)
9. [Data Model](#9-data-model)
10. [System Components](#10-system-components)
11. [Features](#11-features)
12. [How It Works — Request Lifecycle & Engines](#12-how-it-works--request-lifecycle--engines)
13. [The Advanced Flagging Engine](#13-the-advanced-flagging-engine)
14. [Security, Privacy & Governance](#14-security-privacy--governance)
15. [API Reference](#15-api-reference)
16. [Performance & Scalability](#16-performance--scalability)
17. [Deployment & Operations](#17-deployment--operations)
18. [Testing & Verification](#18-testing--verification)
19. [Future Work / Roadmap](#19-future-work--roadmap)
20. [Glossary](#20-glossary)
21. [Appendices](#21-appendices)

---

## 1. Executive Summary

The **Telecom CDR Analytics Platform** is a polyglot, `docker compose`-orchestrated
system that ingests, stores, and analyzes telecom **Call Detail Records (CDRs)**
for investigative analysis under a lawful-interception governance model. It
demonstrates how a single synthetic event stream can be fanned out to two
purpose-built datastores — a **columnar OLAP engine (ClickHouse)** for
time-series and aggregate analytics, and a **graph database (Memgraph)** for
relationship/network analysis — fronted by a **Go (Fiber) REST API** with a
**Redis** cache and a **React** analyst console.

The platform turns ~500,000 synthetic CDRs across ~2,000 subscribers into an
interactive investigation tool: subscriber profiles, call-location maps,
pattern-of-life heatmaps, contact-network graphs, movement trajectories, link
analysis between two numbers, temporal co-location, dataset-wide anomaly
detection, and — its centerpiece — an **advanced risk-flagging engine** that
scores any subscriber 0–100 from ~15 behavioral, device, mobility, and **network**
signals, including how many *flagged persons* they are connected to.

Every analyst action is governed: a **JWT login**, an **active-warrant check** on
every per-number access, and an **append-only audit log** model the legal
controls a real lawful-interception tool must enforce.

All data is **synthetic**. The system is an educational/demonstration build.

---

## 2. Introduction

### 2.1 Background

Mobile networks generate a **Call Detail Record (CDR)** for every call, SMS, and
data session. A CDR captures *who* contacted *whom*, *when*, for *how long*, from
*which cell tower* (and therefore approximately *where*), on *what device*
(IMEI), under *which subscriber identity* (IMSI), and at *what cost*. At national
scale this is billions of records — a dataset that is simultaneously:

- **High-volume and time-series in nature** (counts, durations, volumes over
  time) — suited to a columnar analytical database, and
- **Fundamentally relational** (who-calls-whom, who-shares-a-device,
  who-was-where) — suited to a graph database.

Investigative and lawful-interception units need to query this data quickly and
*accountably*: every lookup of a real person must be authorized and recorded.

### 2.2 Statement of the Problem

Building an analyst-facing CDR investigation tool poses several intertwined
challenges that a single conventional database cannot address well:

1. **Mixed query workloads.** Point lookups ("all of one number's calls"),
   range aggregations ("call volume per day"), and graph traversals ("shortest
   path between two numbers") have conflicting storage/index requirements. A
   row-store is slow for analytics; an OLAP store is poor at multi-hop
   traversal.
2. **Scale vs. latency.** Per-number queries must stay near-constant in latency
   even as the total dataset grows to billions of rows.
3. **Weak/naïve risk detection.** Simplistic single-signal heuristics (e.g.
   "active at night") produce noise and miss the signals investigators actually
   care about — especially **relationship-based** risk (who a subject associates
   with).
4. **Governance.** A lawful-interception tool must enforce *authorization*
   (warrants) and *accountability* (audit) on every access — controls that are
   often bolted on late and inconsistently.
5. **Operability.** The whole system must be reproducible and runnable by a
   single command for evaluation, with realistic data.

### 2.3 Motivation & Significance

The project's distinguishing value — its "selling point" — is a **rich,
explainable risk-flagging engine** combined with a **defensible governance
model**. Rather than a black-box score, every flag is a discrete, human-readable
signal with a severity and a weighted contribution to a transparent 0–100 risk
score. Network-aware flags ("connected to N flagged individuals") capture the
relationship dimension that single-subject heuristics miss. The dual-store
architecture demonstrates a pragmatic, production-shaped answer to the
mixed-workload problem.

---

## 3. Objectives

### 3.1 General Objective

To design and implement a reproducible, end-to-end CDR analytics platform that
supports fast investigative analysis over both the *temporal* and *relational*
dimensions of call data, under enforced lawful-interception governance, with an
advanced, explainable risk-flagging capability.

### 3.2 Specific Objectives

1. Generate realistic **synthetic CDRs** with embedded, detectable patterns
   (shared devices, burner profiles, night-activity clusters, geographic spread).
2. Model the data in **two complementary stores** — ClickHouse (columnar OLAP +
   rollups + projections) and Memgraph (contact/device/cell graph) — and
   **dual-write** a single ingest stream to both.
3. Expose a **secure REST API** that serves point, range, aggregate, and graph
   queries with **parameterized** queries and a short-TTL **result cache**.
4. Enforce **authentication (JWT)**, **per-number warrant authorization**, and
   **audit logging** on every access.
5. Build an **analyst console** (web) presenting profiles, maps, graphs,
   heatmaps, trajectories, charts, and investigation workflow tools.
6. Implement an **advanced multi-signal risk-flagging engine** with a curated
   **flagged-persons registry** and **network-connection scoring**.
7. Provide **investigation-workflow** features: cases, watchlists, warrant
   management, cross-dataset search, comparison, and a live event feed.
8. **Verify** correctness of all database queries and application builds.

---

## 4. Scope and Limitations

**In scope**
- Synthetic data generation, dual-store persistence, REST API, web console.
- Authentication, warrant authorization, audit logging.
- Per-number and dataset-wide analytics; the advanced flagging engine.
- Single-node deployment via `docker compose`.

**Out of scope / limitations**
- **Synthetic data only.** No real subscribers, no real network integration
  (no live CDR feed from an MSC/SGSN/HLR; the "live feed" is simulated).
- **Demo-grade identity.** Analyst credentials are a static list and the JWT
  secret is a demo value; a production build would use an IdP/OIDC, secret
  management, and per-role permissions (RBAC).
- **Demo-grade warrants.** By default a warrant is auto-seeded for every
  subscriber so any real number opens; revocation uses a ClickHouse mutation.
- **Single-node.** No clustering, replication, or HA; these are noted as future
  work but not implemented.
- **Map tiles** require network access (OpenStreetMap); markers/overlays render
  regardless.

---

## 5. Domain Background

**Call Detail Record (CDR).** A structured record emitted per communication
event. Key fields modeled here: caller/callee MSISDN, subscriber name, IMSI
(subscriber identity), IMEI (device identity), operator, call type
(voice/SMS/data/video), direction, start/end timestamps, duration, result
(answered/missed/busy/failed), serving cell (`cell_id`, `lac_tac`) with
lat/long and a human location, roaming flag, network type (2G–5G), charge, and
data volume.

**Why two identities matter.** A **SIM** (→ MSISDN/IMSI) and a **handset**
(→ IMEI) are independent. One handset used by several MSISDNs (a shared IMEI) is
a classic **SIM-swap** signal; one MSISDN across many IMEIs is **device hopping**.
The graph model makes these first-class relationships.

**Lawful interception (LI).** The legal framework under which authorities may
access communications metadata, *subject to authorization* (a warrant scoped to
a target and time window) and *accountability* (an audit trail). This platform
models both controls explicitly rather than treating them as afterthoughts.

**Pattern-of-life & network analysis.** Investigators infer behavior from
metadata: habitual locations (home/work), activity rhythms (day-of-week × hour),
movement (tower sequence over time), and — crucially — *associations* (the
contact network, shared devices, and physical co-location in time and space).

---

## 6. System Overview & Architecture

A single synthetic ingest stream fans out to two stores; a Go API reads both
(through a Redis cache) and serves a React analyst console.

```
┌──────────────────────────────────────────────────────────────────────────┐
│  INGEST (Python · Faker)  — generator.py builds the world; writers.py I/O  │
│  ~500k CDRs / ~2,000 subscribers (Ethiopian geo); runs once on startup     │
└──────────────┬─────────────────────────────────────────────┬─────────────┘
   batched HTTP INSERT (8123)                       UNWIND/MERGE over Bolt (7687)
               ▼                                                 ▼
┌───────────────────────────────────────────┐   ┌───────────────────────────────┐
│  STORAGE A — ClickHouse (columnar OLAP)    │   │  STORAGE B — Memgraph (graph)  │
│  cdr (MergeTree, PARTITION BY month,       │   │  (:Subscriber)-[:CALLED]->()   │
│   ORDER BY caller_number, PROJECTION by    │   │  (:Subscriber)-[:USED]->(:Dev) │
│   callee), SummingMergeTree rollups via    │   │  (:Subscriber)-[:CONNECTED_AT] │
│   materialized views, warrants, audit_log, │   │            ->(:Cell)           │
│   flagged_persons (ReplacingMergeTree)     │   │  indexes: number, imei, cell   │
└───────────────┬────────────────────────────┘   └───────────────┬───────────────┘
        native protocol (9000)                              Bolt (7687)
                ▼                                                 ▼
┌──────────────────────────────────────────────────────────────────────────┐
│  BACKEND — Go (Fiber / fasthttp)                                           │
│   requireAuth (JWT) ─► warrantGate (active-warrant + audit) ─► handler     │
│   Redis: short-TTL result Cache  +  durable Store (cases / watchlist)      │
│   SSE /live event stream                                                   │
└───────────────────────────────┬────────────────────────────────────────────┘
                  HTTP/JSON (nginx proxies /api → :8080 internally)
                                ▼
┌──────────────────────────────────────────────────────────────────────────┐
│  FRONTEND — React + Vite + TanStack Query + Recharts (served by nginx)     │
│  Sidebar shell: Overview · Investigate · Find · Alerts · Flagged · Cases · │
│  Watchlist · Warrants · Audit   (light/dark theme)                         │
└──────────────────────────────────────────────────────────────────────────┘
```

**Why two stores (the central design decision).** The workload splits cleanly:

- *Temporal / aggregate* queries (counts, minutes, volume over time, map points,
  heatmaps, anomalies) → **ClickHouse**, where columnar storage, partition
  pruning, sparse primary-key indexing, projections, and pre-aggregated rollups
  make them cheap and near-constant per number.
- *Relational* queries (contact network, shortest path, shared devices,
  co-located towers, key players) → **Memgraph**, an in-memory graph with
  label+property indexes where multi-hop traversal and BFS are local and
  millisecond-scale.

A single ingest job **dual-writes** so both views stay consistent from one
source of truth.

See also [ARCHITECTURE.md](ARCHITECTURE.md) for the performance-focused diagram.

---

## 7. Technology Stack

| Layer | Technology | Version | Role & rationale |
|------|------------|---------|------------------|
| OLAP store | **ClickHouse** | 24.8 | Columnar analytics; partitioning, projections, SummingMergeTree rollups, `LowCardinality` encoding. Scales to billions of rows. |
| Graph store | **Memgraph** | 2.18.1 | In-memory, Bolt-protocol graph DB; Cypher; label/property indexes for O(1)-ish lookups + fast BFS. |
| Cache & state | **Redis** | 7 | Short-TTL JSON result cache *and* a durable key store for cases/watchlists. |
| Backend | **Go + Fiber (fasthttp)** | Go 1.24 | High-throughput, low-allocation HTTP; connection pooling; parameterized queries; clean middleware seams. |
| Backend libs | clickhouse-go v2, neo4j-go-driver v5 (Bolt), go-redis v9, golang-jwt v5 | — | Native protocol clients + JWT. |
| Ingest | **Python + Faker** | 3.11 | Pure, testable synthetic data generation; `clickhouse-connect` (HTTP) + `neo4j` (Bolt) writers. |
| Frontend | **React + Vite** | 18 / 5 | SPA; fast dev/build; code-split vendor chunks. |
| Frontend libs | TanStack Query v5, Recharts 3, Leaflet + react-leaflet, react-force-graph-2d, react-window | — | Client cache/dedupe, charts, maps, force-graph, virtualized lists. |
| Web server | **nginx** | 1.27-alpine | Serves the SPA and reverse-proxies `/api` (and SSE) to the Go service. |
| Orchestration | **Docker Compose** | — | One-command, reproducible multi-service bring-up with health checks. |
| Verification | **chdb** (embedded ClickHouse), `go test` | — | Run ClickHouse SQL against an embedded engine without a server. |

---

## 8. Methodology

The platform was built **incrementally, layer by layer, verifying each before the
next** (storage → ingest → API → web → analytics → auth → advanced flagging).

**Design principles applied**
- **Single source of truth, dual projection.** One generated event stream;
  ClickHouse and Memgraph are two views of it.
- **Pre-aggregate at write time.** Materialized views maintain rollups so read
  queries touch tiny tables, not the 500k-row fact table.
- **Parameterize everything.** All ClickHouse (`?`) and Cypher (`$param`)
  queries bind values — never string concatenation — preventing injection.
- **Pure, testable generation.** `generator.py` does no I/O; it returns Python
  objects, so the data logic is unit-testable and the SQL is verifiable.
- **Verification-first for queries.** Because the database *servers* aren't
  always available during development, every ClickHouse query is validated
  against **chdb** (an embedded ClickHouse engine) with a small fixture. This is
  not cosmetic: it caught a real `ILLEGAL_AGGREGATION` bug (an aggregate alias
  shadowing a raw column in a `WHERE` clause) and confirmed the advanced-flagging
  SQL before deployment. A live Memgraph session likewise surfaced a Cypher
  dialect issue (list-comprehension projection unsupported in 2.18; fixed with
  `extract()`).
- **Clean middleware seams.** Auth/warrant/audit are middleware, so governance is
  uniform across routes.

**Synthetic data methodology.** Subscribers are created with realistic Ethiopian
names, operator-correct MSISDN prefixes (251-9… Ethio Telecom, 251-7…
Safaricom), IMSI/IMEI, and a home city. A small number of **devices are
deliberately shared** across 2–3 subscribers (SIM-swap signal); some subscribers
are assigned **burner** and **night-owl** behaviors. Each subscriber gets a
contact list; calls are drawn mostly (90%) from contacts so the contact graph has
realistic clustering. Cell towers jitter around five real Ethiopian city centers,
so the map and trajectory views look believable.

---

## 9. Data Model

### 9.1 ClickHouse (Storage A)

**`telecom.cdr` — raw fact table (MergeTree).** 26 columns (see
[schema.sql](../clickhouse/schema.sql)). Key design:

- `PARTITION BY toYYYYMM(call_start)` → date-range queries prune whole months.
- `ORDER BY (caller_number, call_start)` + sparse PK index (granularity 8192) →
  A-party lookups read only matching granules.
- `PROJECTION proj_by_callee (ORDER BY (callee_number, call_start))` → the same
  data re-sorted by callee, so a number is found efficiently whether it is the
  **A-party or B-party** of a call.
- `LowCardinality(String)` on operator/type/result/network/etc. →
  dictionary-encoded, less I/O, faster `GROUP BY`.
- `warrant_id String DEFAULT ''` → a per-record seam for future warrant tagging.

**Rollups (SummingMergeTree, fed by materialized views).**
- `cdr_daily_rollup (number, call_day, operator → call_count, total_duration_sec)`
  — fast call counts / minutes per number, counted whether the number is A- or
  B-party (two MVs fan each CDR into both rows).
- `cdr_location_rollup (number, cell_id, lat, lon, location → hits)` — map points
  = one row per tower, not per call.

**Governance & flagging tables (MergeTree / ReplacingMergeTree).**
- `warrants (warrant_id, target_number, analyst, reason, valid_from, valid_to)`.
- `audit_log (ts, analyst, action, target, warrant_id, result, client_ip)` —
  append-only.
- `flagged_persons (number, category, severity, reason, analyst, flagged_at,
  removed, version)` — **ReplacingMergeTree(version)** keyed by `number`:
  re-flagging updates in place; an "unflag" inserts a tombstone (`removed=1`) with
  a newer version; reads use `FINAL WHERE removed=0`.

### 9.2 Memgraph (Storage B)

Graph model written by the ingest job:

```
Nodes:  (:Subscriber {number, name, imsi, operator, reg_date})
        (:Device     {imei, model})
        (:Cell       {cell_id, lat, lon, location_name})
Edges:  (:Subscriber)-[:CALLED {calls, total_duration, start, duration, type}]->(:Subscriber)
        (:Subscriber)-[:USED]->(:Device)
        (:Subscriber)-[:CONNECTED_AT {time, connections}]->(:Cell)
Indexes: Subscriber(number), Device(imei), Cell(cell_id)
```

**Crucial modeling choice:** `CALLED` edges are **aggregated per
(caller, callee) pair** (with a `calls` count) rather than one edge per call.
The per-call event log lives in ClickHouse (the timeline); the graph models
*relationships*, keeping it small (tens of thousands of edges) so depth-1/2
traversals and BFS shortest-path stay millisecond-scale.

### 9.3 Illustrative dataset figures (one seeded run)

~500,000 CDRs · ~2,000 subscribers · 30 cell towers · ≈5.28M total minutes ·
~8% roaming · 91-day window (2026-03-20 → 2026-06-18) · operator split ≈ 50/50 ·
call types ≈ voice 55% / SMS 25% / data 15% / video 5% · 37 seeded flagged
persons (15 hubs, 12 SIM-swap, 10 burners).

---

## 10. System Components

### 10.1 Ingest (`ingest/`)
- `generator.py` — **pure** world-builder: cells, subscribers, devices, contact
  lists, and a CDR stream with embedded patterns. No I/O → unit-testable.
- `writers.py` — `ClickHouseWriter` (batched HTTP inserts; idempotent
  `ensure_all_warrants` and `ensure_flagged_persons` seeders) and
  `MemgraphWriter` (batched `UNWIND`/`MERGE`, index creation).
- `main.py` — orchestration: connect with retry, generate, stream-insert to
  ClickHouse, aggregate the graph in memory, batch-write to Memgraph, seed
  warrants + flagged persons. **Idempotent**: skips CDR reseeding if data exists
  (unless `FORCE_RESEED=true`).

### 10.2 ClickHouse / 10.3 Memgraph
As modeled in §9; created from `schema.sql` (ClickHouse, on first init) and by
the ingest job (Memgraph constraints/indexes + data).

### 10.4 Backend API (`api/`, Go + Fiber)
- `main.go` — wiring: middleware (recover, logger, CORS), routes, store
  connections with retry.
- `config.go` — env-driven configuration.
- `auth.go` / `middleware.go` — JWT issue/verify; `requireAuth`, `warrantGate`,
  `auditOnly` middleware.
- `clickhouse.go` / `memgraph.go` — datastore clients (parameterized queries).
- `cache.go` — Redis short-TTL JSON result cache (best-effort).
- `store.go` — durable Redis store for **cases** and **watchlists**.
- `stats.go` — dataset-wide KPIs & chart series.
- `intel.go` — fuzzy **find**, **compare**, temporal **anomaly** detection.
- `graph_analytics.go` — ego-network analytics (key players, cohesion/density).
- `warrants.go` — warrant list/create/revoke.
- `flagging.go` — **flagged-persons registry + the advanced risk engine** (§13).
- `live.go` — Server-Sent Events live feed.
- `handlers*.go` — HTTP handlers.

### 10.5 Frontend (`web/`, React)
- `App.jsx` — sidebar shell + view routing; `main.jsx` — providers
  (QueryClient, Theme, Toast).
- `ui/` — theme (light/dark), toasts, primitives (KPI, skeletons, pills).
- `components/` — SearchBar, ProfilePanel, MapPanel (Leaflet), GraphPanel
  (force-graph), PatternsPanel (heatmap), TrajectoryPanel (playback), LinkPanel,
  ComparePanel, CoLocationPanel, TimelineTable (virtualized), charts (Recharts),
  LiveTicker, NetworkPanel, AnomalyPanel, **FlagsPanel** (risk gauge), Sidebar,
  SubjectActions.
- `views/` — OverviewView, SearchView, FindView, CasesView, WatchlistView,
  WarrantsView, **FlaggedView**.
- `api.js` — typed fetch + TanStack Query hooks; SSE subscription.

---

## 11. Features

**Investigation (per subscriber)**
- **Profile & stats** — identity, device, operator, call count, total minutes.
- **Call-location map** (Leaflet) — tower hits sized by frequency.
- **Pattern-of-life heatmap** — day-of-week × hour activity; inferred home/work
  towers.
- **Contact-network graph** (force-graph) — depth 1–2 with shared-device and
  co-located-tower detection.
- **Movement trajectory** — chronological tower sequence with play/scrub.
- **Network intelligence** — ego reach, contact-circle cohesion/density, key
  players.
- **Activity anomalies** — daily volume with z-score spike detection.
- **Compare** — two subscribers side by side (+ direct & shared links).
- **Link analysis** — direct calls, common contacts, shared towers, BFS shortest
  path between two numbers.
- **Co-location in time** — others at the same tower within ±window minutes.
- **Virtualized timeline** — paginated, date-filtered raw CDRs.

**Dataset-wide analytics**
- **Operations Overview** — KPIs + charts (call-volume time series; operator /
  call-type / network splits; busiest towers; hour-of-day).
- **Find** — fuzzy search by number / name / IMEI / location.
- **Alerts** — dataset-wide SIM-swap / burner / night-active detection.

**Advanced flagging (centerpiece, §13)**
- **Risk score** 0–100 + level; ~15 grouped, explainable flags.
- **Flagged-persons registry** — designate suspects (category + severity).
- **Network-connection flags** — score by connections to flagged persons.

**Investigation workflow**
- **Cases** — create, attach targets/notes, open/close, CSV export.
- **Watchlist** — flag numbers for follow-up.
- **Warrant management** — issue / list / revoke.

**Governance & live**
- **Audit log** — live view of every access (allowed/denied).
- **Live feed** — SSE ticker of synthetic CDRs + alerts.
- **Theme** — light/dark; loading skeletons; toasts.

---

## 12. How It Works — Request Lifecycle & Engines

### 12.1 Request lifecycle (per-number route)

```
Browser → nginx (/api proxy) → Fiber
  → requireAuth   : verify JWT bearer; attach analyst id (401 if invalid)
  → warrantGate   : for each target param (number / a / b):
                    look up an ACTIVE warrant; if none → write 'denied' audit, 403
                    else → write 'allowed' audit, attach warrant_id
  → cached()      : key = route+params; HIT → return cached JSON (X-Cache: HIT)
                    MISS → run handler → datastore query → cache → return
  → handler       : ClickHouse / Memgraph query (parameterized) → JSON
```

Dataset-wide routes (`/stats`, `/alerts`, `/find`, `/audit`) use `auditOnly`
(recorded, no per-number warrant). The **flags** route is intentionally
*uncached* so a new designation is reflected immediately.

### 12.2 Caching strategy

A **short-TTL (30 s) Redis result cache** fronts read endpoints: `key =
route+params → JSON`. Popular/repeated queries skip the datastore entirely. The
cache is **best-effort** — if Redis is down, the API serves uncached. A separate
**durable** Redis keyspace (`Store`) holds cases and watchlists without
expiry.

### 12.3 Why each query is fast

- **Point/range** (`/search`, `/timeline`, `/patterns`, `/trajectory`,
  `/anomalies`, `/flags`) → rollup tables, PK range scans, or the callee
  projection → cost scales with *that number's* data, near-constant as the
  dataset grows.
- **Graph** (`/graph`, `/link`, `/network`) → in-memory traversal/BFS over
  aggregated edges → millisecond-scale.
- **Full-scan aggregation** (`/stats`, `/alerts`, `/colocation`, `/find`) →
  O(N) columnar scans, mitigated by ClickHouse's scan speed + the 30 s cache.

---

## 13. The Advanced Flagging Engine

The flagging engine ([api/flagging.go](../api/flagging.go)) is the platform's
analytical core. It produces a **transparent, explainable risk score** rather
than an opaque number.

### 13.1 The flagged-persons registry

Analysts designate a number as a flagged individual with a **category**
(`suspect`, `known_offender`, `poi`, `associate`, `informant`) and a **severity**
(`low`, `medium`, `high`, `critical`), stored in `telecom.flagged_persons`
(ReplacingMergeTree, §9.1). This registry is curated from the UI (the **Flagged**
view or inline on a profile) and seeded at ingest with realistic candidates
(network hubs, SIM-swap handsets, burner profiles).

### 13.2 Signal computation

For a queried number the engine computes, mostly in a single pass over that
number's records (counting it as A- or B-party):

- **Volume/behavior:** total calls, outgoing count, distinct contacts, active
  days, calls/active-day, out-ratio, night-ratio (00:00–05:00), short-call ratio
  (answered ≤10 s), failed/missed ratio.
- **Device:** distinct handsets used (IMEIs), numbers sharing the subject's IMEI.
- **Mobility:** distinct regions, roaming ratio, **max dormancy gap** (largest
  span between consecutive active days).
- **Network:** designation status; **direct contacts that are flagged persons**
  (an INNER JOIN of the number's contacts against the registry, with per-contact
  call counts and the contact's category/severity); shared-device-with-a-flagged
  person.

### 13.3 Signals → score

Each fired signal contributes a weight; the sum is capped at 100 and mapped to a
level.

| Signal | Category | Severity | Weight |
|--------|----------|----------|--------|
| `flagged_person` (designation) | designation | per-designation | 20 / 35 / 45 / 55 (low→critical) |
| `connected_to_flagged` | network | medium→critical | 8 × count (+6 per high/critical), capped 40 |
| `shared_device_flagged` | network | critical | 30 |
| `shared_device` (SIM-swap) | device | high | 20 |
| `multi_device` | device | medium | 14 |
| `burner` | behavioral | high | 20 |
| `high_velocity` | behavioral | medium | 12 |
| `broadcaster` (fan-out) | behavioral | medium | 12 |
| `short_calls` | behavioral | medium | 10 |
| `night_activity` | behavioral | medium | 10 |
| `high_failed` | behavioral | low | 8 |
| `dormant_reactivated` | behavioral | medium | 8 |
| `mostly_outgoing` | behavioral | low | 5 |
| `high_mobility` | mobility | medium | 8 |
| `roaming_heavy` | mobility | low | 8 |
| `hub` (high degree) | network | low | 6 |

**Risk level:** `score ≥ 70` critical · `≥ 45` high · `≥ 20` medium · else low.
Flags are returned **sorted by severity then weight**, so the most important
appear first. The `connected_to_flagged` flag lists *which* flagged persons and
how many are high/critical — the network dimension competitors' single-subject
heuristics miss.

### 13.4 Worked example (verified live)

A subject scored **14 (low)** with `high_mobility` + `hub`. After an analyst
flagged one of its direct contacts (`suspect`/`high`), the same subject —
re-queried immediately (uncached) — scored **28 (medium)** with a new
`connected_to_flagged` flag: *"In direct contact with 1 flagged individual(s)
(1 high/critical): Nardos Demeke (high)."*

---

## 14. Security, Privacy & Governance

**Authentication.** `POST /auth/login` verifies an analyst credential and issues
an **HS256 JWT** (8 h TTL). All non-public routes require a valid
`Authorization: Bearer` token. (The SSE feed accepts the token as a query
parameter because `EventSource` cannot set headers.)

**Authorization (warrants).** Every access to a *specific number* requires an
**active warrant** (`valid_from ≤ now ≤ valid_to`) in `telecom.warrants`;
otherwise the API returns **403**. Warrants can be issued/revoked from the UI;
revocation expires the warrant (kept for history) via a ClickHouse mutation.

**Accountability (audit).** Every access — *allowed or denied* — is written to
the append-only `telecom.audit_log` (analyst, action, target, warrant id,
result, client IP, timestamp) and shown live in the **Audit** view. Flag/unflag
and warrant actions are also audited.

**Injection safety.** All queries are parameterized (ClickHouse `?`, Cypher
`$param`); user input is never concatenated into SQL/Cypher. Number inputs are
validated against a strict `^\d{6,15}$` regex.

**Operational notes.** Auth can be disabled (`AUTH_ENABLED=false`) for local
dev. Demo credentials and JWT secret are placeholders; production would use an
IdP, secret manager, RBAC, and TLS everywhere.

---

## 15. API Reference

Base path (host): the API is published on **`:8088`** in the current deployment
(host `:8080` was occupied by a local Apache); inside the Docker network it
listens on `:8080` and the dashboard reaches it via the nginx `/api` proxy.

| Endpoint | Description |
|----------|-------------|
| `POST /auth/login` | analyst login → JWT |
| `GET /me` | current analyst identity |
| `GET /search/:number` | profile + call count + total minutes + map points |
| `GET /graph/:number?depth=1\|2` | contact network + shared devices + co-located towers |
| `GET /timeline/:number?page=&page_size=&from=&to=` | paginated CDRs with date filter |
| `GET /flags/:number` | **advanced risk engine**: 0–100 score + level, ~15 signals, flagged-contact connections (uncached) |
| `GET /flagged` · `POST /flagged` · `DELETE /flagged/:number` | flagged-persons registry: list / designate / clear |
| `GET /patterns/:number` | day×hour heatmap + inferred home/work towers |
| `GET /trajectory/:number?from=&to=&limit=` | tower sequence for movement playback |
| `GET /colocation/:number?window=<min>` | others at the same tower within ±window |
| `GET /network/:number` | ego-network reach, cohesion/density, key players (Memgraph) |
| `GET /anomalies/:number` | daily volume series + z-score spikes |
| `GET /compare/:a/:b` | side-by-side metrics + direct/shared links |
| `GET /link/:a/:b` | direct calls, common contacts, shared towers, shortest path |
| `GET /stats` | dataset KPIs + chart series |
| `GET /find?q=` | fuzzy search by number / name / IMEI / location |
| `GET /alerts` | dataset-wide SIM-swap / burner / night-active detection |
| `GET /cases` · `POST /cases` · `GET/DELETE /cases/:id` | investigation cases |
| `POST /cases/:id/notes` · `/targets` · `/status` | attach notes/targets, open/close |
| `GET/POST /watchlist` · `DELETE /watchlist/:number` | analyst watchlist |
| `GET /warrants` · `POST /warrants` · `POST /warrants/:id/revoke` | warrant lifecycle |
| `GET /audit` | recent analyst access log |
| `GET /live` | SSE feed of synthetic CDRs + alerts (token via query param) |
| `GET /health` | health check (public) |

Responses set `X-Cache: HIT|MISS` where cached.

---

## 16. Performance & Scalability

| Class | Endpoints | Data path | Cost |
|-------|-----------|-----------|------|
| Point / range | `/search`, `/timeline`, `/patterns`, `/trajectory`, `/anomalies`, `/flags`, `/compare` | rollup / PK range / projection | scales with the number's data; ~constant as dataset grows |
| Graph | `/graph`, `/link`, `/network` | in-memory traversal / BFS | millisecond-scale |
| Full-scan aggregation | `/stats`, `/alerts`, `/find`, `/colocation` | columnar scan / temporal self-join | O(N); mitigated by scan speed + 30 s cache |

**Scaling notes.** ClickHouse scales to billions of rows; rollups + the projection
keep per-number queries cheap regardless of total size. The full-scan endpoints
are the first optimization target at very large scale (e.g. a daily per-number
behavior rollup and a data-skipping index on `cell_id`). Memgraph's aggregated
edges keep the graph small and traversals local.

---

## 17. Deployment & Operations

**One-command bring-up**
```bash
docker compose up --build
```
Starts ClickHouse, Memgraph, Redis, the Go API, and the React dashboard, then
runs the ingest job once to seed ~500k CDRs and the graph. First run takes a few
minutes (image pulls + seeding). Services are health-checked and the API/ingest
wait for dependencies.

**Service endpoints**

| Service | URL |
|---------|-----|
| Dashboard | http://localhost:3000 |
| API | http://localhost:8088 *(host; internal `:8080`)* |
| ClickHouse (HTTP) | http://localhost:8123 |
| Memgraph (Bolt) | bolt://localhost:7687 |

**Demo login:** `agent.alem` / `insa-demo` (or `supervisor.bekele` / `insa-demo`).

**Key configuration (env, `docker-compose.yml`)**
- Ingest: `NUM_SUBSCRIBERS`, `NUM_CALLS`, `BATCH_SIZE`, `SEED`, `FORCE_RESEED`,
  `START_DATE`, `END_DATE`.
- API: `AUTH_ENABLED`, `JWT_SECRET`, `ANALYSTS`, `TOKEN_TTL_HOURS`,
  `CACHE_TTL_SECONDS`, store hosts/ports.

**Reseeding.** Ingest is idempotent (skips if CDRs exist). Set
`FORCE_RESEED=true` or `docker compose down -v` to wipe the volume and
regenerate.

**Operational note (this deployment).** Because the host's port 8080 was in use
by Apache, the API is published on **8088**; the dashboard is unaffected (it
reaches the API over the internal Docker network). Schema changes made after the
first init (e.g. `flagged_persons`) are applied to the running ClickHouse
directly and are also in `schema.sql`/ingest for fresh deployments.

---

## 18. Testing & Verification

**Backend.** `go build ./...`, `go vet ./...`, and `go test ./...` pass. Tests
cover number validation, route wiring, and the auth flow (no-token 401, bad
creds 401, good creds → token).

**ClickHouse SQL.** Every query is validated against **chdb** (embedded
ClickHouse) with a synthetic fixture — including the advanced-flagging SQL
(metrics CTE, device/region counts, dormancy, the flagged-contacts INNER JOIN,
ReplacingMergeTree `FINAL` reads, and the seeding `INSERT … SELECT`s). This
process caught a real `ILLEGAL_AGGREGATION` bug before deployment.

**Memgraph Cypher.** Exercised against the live database; a 2.18 dialect issue
(list-comprehension projection) was found and fixed using `extract()`.

**Frontend.** `vite build` succeeds; heavy libraries (charts, map, graph) are
split into separate vendor chunks for faster initial load.

**End-to-end (live).** Verified over HTTP against the running stack: login,
`/stats` KPIs, per-number analytics, the flagged registry, and the reactive
`connected_to_flagged` scoring (flag a contact → score updates immediately).

---

## 19. Future Work / Roadmap

- **Graph algorithms** — community detection (Louvain) and betweenness
  centrality via Memgraph MAGE (requires the `memgraph-mage` image).
- **Identity & RBAC** — OIDC/IdP integration, per-role permissions, secret
  management, TLS.
- **Warrant model** — richer scoping (time/region), approval workflow, and
  per-record `warrant_id` enforcement.
- **Real streaming ingest** — Kafka/Pulsar feed with windowed alerting (replace
  the simulated SSE feed).
- **Scale optimizations** — per-number daily behavior rollup; data-skipping
  index on `cell_id`; ClickHouse cluster + Memgraph HA.
- **Reporting** — PDF case reports; dataset-wide "most connected to flagged"
  leaderboard.
- **ML risk scoring** — learned weights / anomaly models alongside the
  rule-based engine.

---

## 20. Glossary

| Term | Meaning |
|------|---------|
| **CDR** | Call Detail Record — a per-event metadata record. |
| **MSISDN** | The phone number (subscriber's dialing number). |
| **IMSI** | International Mobile Subscriber Identity — the SIM/subscriber identity. |
| **IMEI** | International Mobile Equipment Identity — the handset identity. |
| **Cell / LAC-TAC** | Serving cell tower and its location/tracking area code. |
| **SIM-swap** | One handset (IMEI) used by multiple numbers — a fraud/evasion signal. |
| **Burner** | A short-lived, low-volume, few-contact phone. |
| **Pattern-of-life** | Behavioral routine inferred from metadata (locations, rhythms). |
| **Co-location** | Two subjects at the same cell within a time window. |
| **Lawful interception** | Authorized, audited access to communications metadata. |
| **Warrant** | A time-scoped authorization to access a target number. |
| **Rollup** | A pre-aggregated summary table maintained at write time. |
| **Projection** | A second physical ordering of a ClickHouse table for alternate access. |
| **BFS** | Breadth-first search (used for shortest path in the graph). |
| **Risk score** | The 0–100 weighted sum of fired flag signals. |

---

## 21. Appendices

### Appendix A — Sample ad-hoc queries

**ClickHouse — busiest towers**
```sql
SELECT location_name, sum(hits) h
FROM telecom.cdr_location_rollup
GROUP BY location_name ORDER BY h DESC;
```

**Memgraph — shared-device detection**
```cypher
MATCH (a:Subscriber)-[:USED]->(d:Device)<-[:USED]-(b:Subscriber)
WHERE a.number < b.number
RETURN d.imei, collect(a.number)+collect(b.number) LIMIT 10;
```

**API — flag a person, then observe connection scoring**
```bash
TOKEN=$(curl -s :8088/auth/login -H 'content-type: application/json' \
  -d '{"username":"agent.alem","password":"insa-demo"}' | jq -r .token)
curl -s :8088/flagged -H "Authorization: Bearer $TOKEN" \
  -d '{"number":"<num>","category":"suspect","severity":"high"}'
curl -s ":8088/flags/<connected-num>" -H "Authorization: Bearer $TOKEN"
```

### Appendix B — Repository layout

```
clickhouse/schema.sql        ClickHouse DDL: cdr + projection + rollups + MVs +
                             warrants + audit_log + flagged_persons
ingest/                      generator.py (pure) · writers.py (I/O) · main.py
api/                         Go/Fiber service (handlers, stores, auth, flagging, live)
web/                         React + Vite SPA (views, components, ui, api.js)
docs/                        ARCHITECTURE.md · DOCUMENTATION.md (this file) · images
docker-compose.yml           full-stack orchestration
README.md                    quick start + endpoint summary
```

---

*End of document. All data described herein is synthetic; this is an
educational/demonstration build.*
