# 420BnB — Phase 6 canonical working roadmap

Status: Phase 6 proposed sequence accepted for execution by the owner's BNB-6.1 request on 2026-10-15. This file records the step sequence without claiming any Phase 6 acceptance has passed. Repository truth and independent authority remain controlling.

## Starting prerequisite

Phase 5 repository qualification was recorded in [BNB-5.14-PHASE5-LEVEL3-CLOSEOUT.md](BNB-5.14-PHASE5-LEVEL3-CLOSEOUT.md), with original exact-SHA global evidence preserved. PRs #644 and #665 merged; initial Phase 6 baseline main `19166dfbdafd1f51a9cd9bbd2a22abfe95b8d451`. Genuine external acceptance remains in [BNB-TESTNET-WORK-ROADMAP.md](BNB-TESTNET-WORK-ROADMAP.md).

## Phase 6 — Operational readiness, release engineering, and external integration preparation

| Step | Name | Original requirements / exit criteria |
| --- | --- | --- |
| BNB-6.1 | Phase 5 inheritance and release baseline | Verify Phase 5 merge provenance, certificates, current main, deployment artifacts, outstanding limitations and testnet dependencies. Inventory remaining repository-side gaps without reopening qualified work. |
| BNB-6.2 | Release configuration and environment contracts | Versioned environment schemas; mandatory config validation, secret references, service identity, feature-flag enforcement and fail-closed startup; verify negative inputs. |
| BNB-6.3 | Production-equivalent deployment manifests | Reproducible API, worker, PostgreSQL, ingress and consumer deployment definitions; TLS, isolation, limits, health checks, nonroot execution and artifact provenance. |
| BNB-6.4 | Database lifecycle and migration safety | Forward-only migrations, rolling deployment compatibility, restore/replay, migration locking, retention and interrupted-upgrade recovery. |
| BNB-6.5 | External provider adapter readiness | Deployable fail-closed contracts and config for Identity, Pay/Wallet, Compliance, Search, Travel, Location and Notifications; independently controlled live approval remains deferred. |
| BNB-6.6 | M6-A Level 2 integration milestone | One exact-SHA accumulated deployment, config, migration and provider-boundary integration with failure/restart/recovery/security regressions. |
| BNB-6.7 | Operational observability and incident response | Bounded redacted logs/metrics/tracing/alerts, health and incident procedures; test misleading health and data leakage. |
| BNB-6.8 | Release promotion and rollback controls | Immutable image digests, release manifests, compatibility, approvals, promotion, rollback and DB recovery procedures. |
| BNB-6.9 | Security and abuse readiness | Revocation, least privilege, issuer outage/compromise, replay, rate limits, cross-account/privacy, abuse and dependency exhaustion. |
| BNB-6.10 | Recovery and disaster-readiness rehearsal | Isolated multi-instance failure, backup/restore, interrupted rollout, consumer recovery, rollback and measured objectives. |
| BNB-6.11 | M6-B Level 2 integration milestone | One exact-SHA integrated deployment/recovery lifecycle, monitoring, operator controls, privacy and provider-boundary validation. |
| BNB-6.12 | Final Level 3 phase closeout | Reconcile main once; freeze executable SHA and manifests; preserve reusable global evidence when policy allows; qualify missing canonical global, Docs, app/security/deployment suites; certificate and authorized merge. |

## Qualification and authority

Level 1 for BNB-6.1–6.5 and 6.7–6.10: affected app-specific checks only. Level 2 at BNB-6.6 and BNB-6.11. Level 3 once at BNB-6.12, after frozen-input preflight; Solidity owns complete Foundry, independent Genesis only authority, Integrated runtime, full Docs and retained BnB. Do not redundantly rerun qualified unchanged global inputs. Original workflow SHA and evidence SHA must never be conflated.

**Release gates:** `booking_enabled=false`, `travel.bnb_booking=false`, `financial_execution=false`. No live booking/payment/property publication, synthetic provider approval or unauthorized production release. All external acceptance gates remain wholly in the canonical testnet work roadmap.

Initial current step BNB-6.1; successor BNB-6.2 only upon an exact-SHA Level 1 PASS certificate. Any future roadmap amendment must be explicit, approved and documented; no silent renumbering.

## BNB-R17 — qualification and operational release reconciliation (2026-12-19)

**Status: repository qualification evidence retained; official testnet release, operational acceptance and formal closure OPEN.** [Implementation PR #1729](https://github.com/abvhiael/420-integrated-v0.1/pull/1729) remains separate from this documentation reconciliation. The qualified pre-network release candidate is pinned to `3087e092687a8691cb2060a969ceca6d1e0ac93c` ([source](https://github.com/abvhiael/420-integrated-v0.1/commit/3087e092687a8691cb2060a969ceca6d1e0ac93c)); this is not an approved official release.

The 76 passing checks comprise **75 focused tests at inherited source `45b0a174b09a6aba4ab56b0cc9bb203cf4306e93`** ([run 50533763229](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50533763229)) and **one isolated Compose rehearsal at `bb5e834`** ([run 50536484653](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50536484653)). The earlier run failed during rehearsal collection after the focused tests passed; the later source fixes only the rehearsal import path. [Full Runtime Slice run 50533762531](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50533762531) succeeded at `45b0a174`, with 1,199 runtime tests passed and one skipped, plus 19 classifier and eight migration/deployment tests passed. These historical receipts are retained with their original identities.

The subsequent [R17 deployment run 50540860814](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50540860814) passed 75 focused checks plus one Compose rehearsal on the exact pinned candidate, with zero failures, errors or skips. Its downloaded artifact 17330858093 SHA-256 `cd569e67ca7cdf7e9f029a56c7df753417cba5e21999533af8960f9499b9db23` matches GitHub metadata; all seven embedded checksum entries were independently verified. The receipt records `scope=isolated_ci_only`, `official_testnet_accepted=false` and `cross_release_rollback_accepted=false`. [Runtime Slice 50540860774](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50540860774) also passed at this exact source. The new ZIP is not yet claimed permanently archived.

The [commit-addressed original evidence archive](https://github.com/abvhiael/420-integrated-v0.1/tree/66a57be087d698f2dabfc5e6f2318083fcdffff7/qualification/bb5e83478866968e1829b83c60a5cdfbd7debffd) retains four original artifact ZIPs, three job logs, original run receipts, metadata, independent integrity results and SHA256SUMS. All four ZIP digests match GitHub's artifact digests; all nine embedded checksum entries verify. All 15 archived files were downloaded from commit `66a57be087d698f2dabfc5e6f2318083fcdffff7` and their hashes and archive manifest independently verified. The evidence branch reported `protected=false`; branch deletion/force-push restrictions and authorized-writer controls must be confirmed before claiming administrative immutability.

The rehearsal qualifies isolated TLS, both API replica failovers/restarts, PostgreSQL restart with committed-state persistence, all 33 migration entries and tampered-ledger rejection/recovery. Its receipt explicitly records `official_testnet_accepted=false` and `cross_release_rollback_accepted=false`. Temporary `localhost:5000` API/web images, `.invalid` origins, fixture issuer keys and synthetic network/checkpoint hashes cannot become official release inputs by relabeling them.

Remaining R17 gates, without reopening retained tests merely for archival:

- Supply independently approved official network/protocol and issuer-keyset bindings, release/deployment approval root and references. The required `developer-hub/manifests/testnet.json` returned 404 on main and the implementation branch; `testnet/public/metadata/chain.json` marks chain ID 420 as candidate, `testnet/services/endpoints.json` contains placeholder endpoints, and `config/protocol.json` leaves chain ID null. Do not substitute these for an official release.
- Publish API/web/ingress images to the approved durable registry and verify approved immutable digests against the pinned exact release source. CI used an ephemeral registry, removed after rehearsal; no approved durable registry or independent release/deployment approval was established.
- Supply approved API/web/Travel HTTPS origins, issuer identities/audiences, key fingerprints, secret-manager references and an identified operational infrastructure target.
- Provision the approved operational PostgreSQL database; reconcile all 33 exact migration checksums, ownership and least-privilege roles against that database.
- Deploy the approved infrastructure; witness live HTTPS, readiness and replica health, operational restart/failover and persistent-state recovery.
- Qualify rollback between **two independently approved immutable releases** with database compatibility/recovery evidence; the same-release tampered-ledger recovery rehearsal is insufficient.
- Archive and independently verify operational acceptance evidence, reconcile applicable exact-source and target-branch qualification/review requirements, merge PR #1729 with its expected HEAD, and obtain formal R17 closeout.

Keep `booking_enabled=false`, `travel.bnb_booking=false` and `financial_execution=false`. Existing T-BNB gates and independent authority remain mandatory.
