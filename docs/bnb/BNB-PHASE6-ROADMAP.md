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

**Status: PRE-TESTNET R17 CLOSED (2026-12-19).** Repository qualification, candidate publication and evidence reconciliation complete. Independent release approval and operational deployment acceptance remain mandatory deferred testnet work by explicit owner authorization; no official release or live acceptance is claimed. [Implementation PR #1729](https://github.com/abvhiael/420-integrated-v0.1/pull/1729) was merged, followed by documentation PR #1730. The qualified pre-network release candidate is pinned to `3087e092687a8691cb2060a969ceca6d1e0ac93c` ([source](https://github.com/abvhiael/420-integrated-v0.1/commit/3087e092687a8691cb2060a969ceca6d1e0ac93c)); this is not an approved official release.

The 76 passing checks comprise **75 focused tests at inherited source `45b0a174b09a6aba4ab56b0cc9bb203cf4306e93`** ([run 50533763229](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50533763229)) and **one isolated Compose rehearsal at `bb5e834`** ([run 50536484653](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50536484653)). The earlier run failed during rehearsal collection after the focused tests passed; the later source fixes only the rehearsal import path. [Full Runtime Slice run 50533762531](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50533762531) succeeded at `45b0a174`, with 1,199 runtime tests passed and one skipped, plus 19 classifier and eight migration/deployment tests passed. These historical receipts are retained with their original identities.

The subsequent [R17 deployment run 50540860814](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50540860814) passed 75 focused checks plus one Compose rehearsal on the exact pinned candidate, with zero failures, errors or skips. Its downloaded artifact 17330858093 SHA-256 `cd569e67ca7cdf7e9f029a56c7df753417cba5e21999533af8960f9499b9db23` matches GitHub metadata; all seven embedded checksum entries were independently verified. The receipt records `scope=isolated_ci_only`, `official_testnet_accepted=false` and `cross_release_rollback_accepted=false`. [Runtime Slice 50540860774](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50540860774) also passed at this exact source. The original ZIP is now permanently retained in the [verified R17 closeout archive](https://github.com/abvhiael/420-integrated-v0.1/tree/ed4d2c39474a56a948522120ef31f9d970bc2604/qualification/3087e092687a8691cb2060a969ceca6d1e0ac93c/r17-publication).

The [commit-addressed original evidence archive](https://github.com/abvhiael/420-integrated-v0.1/tree/66a57be087d698f2dabfc5e6f2318083fcdffff7/qualification/bb5e83478866968e1829b83c60a5cdfbd7debffd) retains four original artifact ZIPs, three job logs, original run receipts, metadata, independent integrity results and SHA256SUMS. All four ZIP digests match GitHub's artifact digests; all nine embedded checksum entries verify. All 15 archived files were downloaded from commit `66a57be087d698f2dabfc5e6f2318083fcdffff7` and their hashes and archive manifest independently verified. The evidence branch reported `protected=false`; branch deletion/force-push restrictions and authorized-writer controls must be confirmed before claiming administrative immutability.

The rehearsal qualifies isolated TLS, both API replica failovers/restarts, PostgreSQL restart with committed-state persistence, all 33 migration entries and tampered-ledger rejection/recovery. Its receipt explicitly records `official_testnet_accepted=false` and `cross_release_rollback_accepted=false`. Temporary `localhost:5000` API/web images, `.invalid` origins, fixture issuer keys and synthetic network/checkpoint hashes cannot become official release inputs by relabeling them.

Pre-testnet R17 acceptance: [candidate publication run 50555073477](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50555073477) **PASS** on isolated workflow commit `6ad3084309718d3d3813b7f208ab498ad692cf52`. The API, web and ingress images were published to GHCR and pulled by immutable digest with configuration identity verification. The publication receipt, exact-source R17 qualification and R17.2 preparation qualification are permanently retained in the repository's [commit-addressed evidence archive](https://github.com/abvhiael/420-integrated-v0.1/tree/ed4d2c39474a56a948522120ef31f9d970bc2604/qualification/3087e092687a8691cb2060a969ceca6d1e0ac93c/r17-publication) (three original ZIPs, 24 embedded checksum entries verified, all three ZIP SHA-256 hashes independently verified after repository readback). The 33-entry publication migration inventory digest matches the previously qualified Neon ledger. The original rehearsal binaries and rebuilt registry candidates are distinct: publication and source qualification do not establish independent approval or live binary acceptance; those exact-digest acceptance requirements remain deferred to testnet. No repeated qualification of unchanged implementation or database-side controls.

**Explicitly deferred by project owner, 2026-12-19:** independent approval and operational deployment/acceptance, including dependent final database checks, are tracked exclusively in the [canonical testnet work roadmap](BNB-TESTNET-WORK-ROADMAP.md#bnb-r17--qualification-and-operational-release-reconciliation-2026-12-19). They are not pre-testnet closure blockers.

Keep `booking_enabled=false`, `travel.bnb_booking=false` and `financial_execution=false`. Existing T-BNB gates and independent authority remain mandatory.

### BNB-R17.3 — operational PostgreSQL acceptance register (2026-12-19)

**Pre-testnet database scope COMPLETE — dedicated database provisioned and SQL-level qualification passed. Final approved-release and deployment-host secure-connection acceptance deferred to testnet by owner authorization.** The database is not a live BnB application deployment.

| Criterion | Status / evidence |
| --- | --- |
| Dedicated PostgreSQL 16 database | PASS — Neon project `420bnb-r17`, database `bnb`, version 16.16. No shared database changed. |
| Exact candidate migration ledger | PASS — 33/33 applied and reconciled against qualified source `3087e092687a8691cb2060a969ceca6d1e0ac93c`; inventory SHA-256 `48871c5b5679d3db3d57f9e13560f9bbd539ccdfdcc2358373b58e4bf69c2e40`. |
| Schema ownership and least privilege | PASS — 63/63 table owners and policy checks; non-login owner, restricted migrator/runtime, independent credentials and negative permission probes. |
| Repeat migration reconciliation | PASS (SQL scope) — two advisory-locked checks as migrator assuming owner; exact 33-row ledger and original applied timestamps unchanged; zero pending migrations. Not a packaged Python migration invocation. |
| Direct operational deployment-host connectivity, verify-full TLS and SCRAM channel binding | DEFERRED TO TESTNET — connector session reports `pg_stat_ssl.ssl=false`; local direct DNS resolution fails. Approved deployment host not established. |
| Approved secret manager and separate read-only live mounts | DEFERRED TO TESTNET — provider credentials exist, but approved deployment secret delivery and live mount isolation are not witnessed. |
| Packaged production database validation and repeat packaged migration | DEFERRED TO TESTNET — no approved deployment host with secure mounts and verified direct transport. Preserve production TLS fail-closed guard. |
| Independently approved immutable release compatibility | DEFERRED TO TESTNET — candidate schema compatibility proven; official testnet manifest still absent. |
| Evidence | PASS — [commit-addressed live SQL qualification and follow-up receipts, SHA256SUMS](https://github.com/abvhiael/420-integrated-v0.1/tree/2f733739d2714ea708f700b1ab693b5d2af58057/qualification/3087e092687a8691cb2060a969ceca6d1e0ac93c/r17.3); both receipts and manifest retrieved and verified byte-for-byte. Administrative archive immutability not yet established. |
| Pre-testnet closure | COMPLETE for R17.3 database-side scope; the two final checks remain mandatory testnet acceptance, not passed. |

PRs [#1729](https://github.com/abvhiael/420-integrated-v0.1/pull/1729), [#1730](https://github.com/abvhiael/420-integrated-v0.1/pull/1730) and [#1731](https://github.com/abvhiael/420-integrated-v0.1/pull/1731) are merged. Retain the 76 exact-candidate R17 checks and R17.2 focused qualification. No requalification solely for this administrative reconciliation. Keep booking and financial activation disabled.

### BNB-R17 — final pre-testnet acceptance register (2026-12-19)

| Scope | Final disposition |
| --- | --- |
| R17.1 release assembly, exact-source qualification and immutable candidate publication | PASS — 76 exact-source tests (75 focused plus isolated Compose rehearsal); candidate publication run 50555073477 successful; registry references below. Independent release approval remains deferred. |
| R17.2 repository provisioning and secure mount preparation | PASS — 12/12 focused tests at `1222f2adac53c029eb15c36d8074849f12fc0522`, run 50548070435; merged PR #1731. Operational deployment remains deferred. |
| R17.3 dedicated database and candidate compatibility | PASS — 33/33 migration checksums, 63/63 ownership/permission checks, 2/2 repeat SQL reconciliation checks. Two final operational checks deferred. |
| R17.4–R17.6 isolated deployment/recovery, evidence reconciliation and pre-testnet closeout | COMPLETE for pre-testnet scope — isolated qualification retained, three additional original artifacts archived and independently verified. Live rollout/recovery/rollback and final operational acceptance deferred. |
| R17 pre-testnet phase | **CLOSED** — no additional pre-testnet qualification required under owner-authorized scope. |

Candidate image references (not independently approved releases):

- API: `ghcr.io/abvhiael/420bnb-r17-candidate-api@sha256:dbc4f4c9a7ac2bff6d3273eafa47c38209d5889ae76cf15a581e30ff75ba466f`
- Web: `ghcr.io/abvhiael/420bnb-r17-candidate-web@sha256:21817cd792356196dbb4e02fde3b1f0045b72befa0f6a858a216aa29f9d3f256`
- Ingress: `ghcr.io/abvhiael/420bnb-r17-candidate-ingress@sha256:c28da56a0e0be0e2bb1e8559153edb1a7e2e10108a7dfe297f7491e0fbe89e76`

[Final evidence receipt and original ZIPs](https://github.com/abvhiael/420-integrated-v0.1/tree/ed4d2c39474a56a948522120ef31f9d970bc2604/qualification/3087e092687a8691cb2060a969ceca6d1e0ac93c/r17-publication). Evidence is commit-addressed and retained beyond workflow artifact expiry; administrative branch immutability has not been verified. The isolated publication workflow remains on its commit-addressed release branch; it is not a production deployment workflow. Preserve all prior passing results, existing activation guards and the explicitly deferred testnet acceptance register. No new CI required solely for archival or this administrative closeout.
