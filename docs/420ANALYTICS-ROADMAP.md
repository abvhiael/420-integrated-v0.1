# GEN-10.4 — 420Analytics roadmap

420Analytics is a contract-free, non-authoritative derived-data application for the 420 Integrated ecosystem. It consumes qualified public projections, computes documented metrics and historical snapshots, and presents trends without becoming canonical authority for balances, accounting, ownership, identity, rights, governance, settlement, validator state, arbitration, or protocol execution.

Development is stacked on `feature/gen10-4-420analytics-v1` and merged once after ANALYTICS-10 closeout and reconciliation with current `main`.

## Frozen architecture

- 420Analytics owns no canonical protocol state.
- Chain-derived analytics consume the qualified 420Indexer public API only; Analytics does not crawl node420 RPC or reimplement ingestion, finality, checkpointing, reorg handling, or protocol decoding.
- Metrics, KPIs, cohorts, rankings, anomaly scores, forecasts, chart series, caches and materialized views are derived and rebuildable.
- Every metric result carries chain/source provenance, methodology/version identity, observation window and indexed/finalized snapshot context.
- Historical snapshots are immutable once published for a frozen methodology + source snapshot, but remain non-canonical evidence.
- Wrong-chain, stale, degraded, incomplete or provenance-invalid upstream state fails closed for metrics that claim canonical context.
- Private Messenger content, private Commons content, private Identity fields, encrypted Resource payloads and raw Attention telemetry are excluded.
- Aggregation never authorizes deanonymization or protected-payload recovery.
- Analytics failure or replacement cannot block Wallet, RPC, Explorer, Search or underlying protocols.

## Roadmap

| Phase | Scope | Exit condition |
| --- | --- | --- |
| ANALYTICS-0 | Architecture freeze and qualification contract | Authority boundary, source boundary, metric classes, privacy exclusions and ANL invariants executable in tests |
| ANALYTICS-1 | Qualified 420Indexer consumer | Health/readiness/status/snapshot consumer fails closed on wrong-chain, stale or non-authoritative upstream state |
| ANALYTICS-2 | Metric and snapshot model | Stable metric IDs, methodology versions, windows, dimensions, units, provenance, finality and immutable snapshot identity |
| ANALYTICS-3.1 | Network and chain metrics | block production, transaction activity, gas/fee, finality and address/activity aggregates |
| ANALYTICS-3.2 | Validator and staking metrics | validator-set, lifecycle, bond, readiness and reward aggregates without creating staking authority |
| ANALYTICS-3.3 | Protocol/application metrics | public Registry, Names, Identity-public, Swap, Bridge, Governance, Market, Rights, Commons and Pulse aggregates |
| ANALYTICS-3.4 | Treasury/economic metrics | public issuance, treasury, fee, grant and payment-derived aggregates with source-accounting provenance |
| ANALYTICS-4.1 | Methodology registry | versioned formulas, dimensions, windows, inclusion/exclusion rules and deprecation semantics |
| ANALYTICS-4.2 | Time-series engine | deterministic buckets, immutable snapshot keys, gap handling and fixed-snapshot pagination |
| ANALYTICS-4.3 | Cohorts/rankings | documented non-canonical cohorts/rankings with stable tie-breaking and privacy thresholds |
| ANALYTICS-4.4 | Forecast/anomaly layer | explicitly predictive/non-canonical outputs separated from observed facts |
| ANALYTICS-5 | Analytics HTTP API | versioned metrics/series/snapshots/methodologies/capabilities/health/readiness/status endpoints with bounded inputs |
| ANALYTICS-6.1 | Privacy hardening | admission tests prevent protected/private/raw telemetry from entering derived datasets |
| ANALYTICS-6.2 | Reorg/finality/freshness | finalized snapshots never rewrite; nonfinalized projections reconcile deterministically; stale data is explicit |
| ANALYTICS-6.3 | Abuse/resource controls | query/window/cardinality/result/time bounds and rate-limit hooks |
| ANALYTICS-7.1 | Dashboard shell | network overview, navigation, filters, windows and methodology access |
| ANALYTICS-7.2 | Metric presentation | cards/charts/tables expose units, windows, source and methodology consistently |
| ANALYTICS-7.3 | Trust presentation | provenance, finality, freshness, missing-data and predictive/non-canonical labels visible to users |
| ANALYTICS-8 | Runtime/deployment | `analytics420` runtime, configuration, graceful shutdown, container packaging and operational probes |
| ANALYTICS-9 | Testnet qualification | live Indexer integration, seeded metric evidence, restart/rebuild/reorg validation and machine-readable evidence |
| ANALYTICS-10 | Genesis closeout | full ANL invariant audit, docs/readiness completion, final qualification matrix and reconciliation with current main |

## Audit remediation status

- **ANALYTICS-AUDIT-1 — exact-head repository qualification: COMPLETE**
  - qualification level: Level 1 app-specific fast qualification;
  - qualified implementation SHA: `988842ee7fcfdb804af699358458718063624af1`;
  - durable evidence commit: `aab878b282ae6815ad9d55937c549a27573d2c92`;
  - workflow: `420Analytics Audit Qualification`;
  - run: `37102656876`;
  - job: `111145094012`;
  - unit/integration, race, static analysis, runtime builds, Analytics Genesis-profile verification and explicit ANALYTICS-9 live-gate verification all PASS;
  - no Level 2 milestone run was required;
  - Level 3 repository-wide closeout qualification remains intentionally deferred.
- **ANALYTICS-AUDIT-2 — durable repository audit evidence: COMPLETE**
  - qualification level: Level 1 evidence-only app-scoped closeout;
  - qualified implementation SHA remains `988842ee7fcfdb804af699358458718063624af1`;
  - durable AUDIT-2 evidence ledger commit: `06eecb26f1a3c66a1191f807b396ac51d4d42718`;
  - retained workflow/run/job evidence: `420Analytics Audit Qualification` / `37102656876` / `111145094012`;
  - no executable source, tests, workflows, dependencies, configuration, generated/runtime artifacts, interfaces or deployment state changed in AUDIT-2;
  - no recursive CI run is required under the evidence-only qualification rule;
  - no Level 2 milestone run was required;
  - Level 3 repository-wide closeout qualification remains intentionally deferred;
  - live testnet and Genesis closeout gates remain incomplete and unchanged.
- **Next canonical roadmap step: ANALYTICS-9 — Testnet qualification.**
- Canonical product phase remains **ANALYTICS-9 / MANIFEST_ABSENT**; the Network Overview candidate awaits the published testnet manifest.

## Qualification policy

Every phase must remain green before moving forward. ANALYTICS-0 through ANALYTICS-10 remain stacked on this branch; the branch is reconciled against current `main`, fully requalified, and merged once at GEN-10.4 closeout.


## Testnet launch scope

The first testnet release exposes the Network Overview. It includes indexed height, observed source head and lag when Indexer reports lag, safe height under the confirmations or finalized policy, and finalized height under the finalized policy. The browser and origin use one bounded overview response and label missing finality information as unavailable. Data routes return 503 during stale or unqualified projection intervals.

Validator, protocol, economic, cohort, ranking, time-series, forecast and anomaly views move to post-overview qualification. Their implementation packages remain available for future work. The live API advertises only overview, metrics, snapshots and their methodologies.

The in-memory catalog keeps the latest observation and at most 256 total records, retaining prior snapshots only when their indexed head was finalized. Restart reconstructs the current checkpoint from Indexer; it begins a new local history. Each origin process permits 120 API requests per second with a burst of 240. Health and readiness remain available during throttling. A 429 includes Retry-After.

### Release evidence

Build with `--build-arg ANALYTICS_RELEASE_SHA=<full commit SHA>` and configure `ANALYTICS_GENESIS_HASH` from the approved deployment. The exact SHA and bound Indexer endpoint identity are checked at the public Analytics endpoint.

Release qualification requires the published testnet network manifest and an approved deployment manifest passed in `ANALYTICS_RELEASE_MANIFEST`. Its schema is `420-analytics-release-v1`. Supply `deployment` with `releaseSha`, `analyticsUrl`, `indexerUrl`, `chainId`, `genesisHash`, `networkSha256` (the official manifest file hash) and `checkpoint` (exact Overview snapshot provenance). Supply one `drills` record per required drill with `name` and `sha256`. Each receipt resides at `receipts/<name>.json` beside the manifest and contains its name, the same deployment, a boolean pass result and concrete observations. Review original drill receipts before recording them.

Run the validator during a stable approved checkpoint. Save the original qualified report as `testnet/public-services/analytics/evidence/live-report.json`, place the approved manifest beside it as `deployment.json`, and preserve the referenced receipts. CI verifies bindings and checksums offline. The live validator checks Indexer health, readiness, genesis and checkpoint directly before and after public API probes. Use `ANALYTICS_LIVE_MODE=diagnostic` for the legacy diagnostic; those reports carry `qualified: false`.

Repository status is `MANIFEST_ABSENT`, `NETWORK_PUBLISHED_ANALYTICS_PENDING`, or `LIVE_QUALIFIED`, according to the published network and verified release evidence. The candidate artifact contains SHA-256 sums, tool versions, job identity and logs. Preserve release candidates beyond the repository's Actions retention window on the evidence branch.
