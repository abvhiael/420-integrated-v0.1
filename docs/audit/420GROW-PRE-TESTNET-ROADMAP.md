# 420Grow pre-testnet remediation programme

Baseline `915e829f3932f8e0a1c342cef2f2fb1eee4fbd6f` (initial inventory `df33444f6755b32fc1f38735eba42f1a20a0f787`; disjoint main reconciliation verified). GROW-R01, GROW-R02 and GROW-R03 are authorized; subsequent milestones are proposed. This programme preserves GROW-01–10, GROW-V2-01–16 and consumer-only authority. GROW-V2-16 remains blocked; this document is not release approval.

| Step | Scope | State |
| --- | --- | --- |
| GROW-R01 | Canonical inventory and exact-source reconciliation | CLOSED |
| GROW-R02 | Protocol contracts and authority isolation | CLOSED |
| GROW-R03 | Identity, authentication and session security | IN PROGRESS |
| GROW-R04 | Database architecture, migrations and isolation | PROPOSED |
| GROW-R05 | Tenant, membership and facility administration | PROPOSED |
| GROW-R06 | Plant lifecycle, genetics and cultivation records | PROPOSED |
| GROW-R07 | Environmental telemetry and equipment observation | PROPOSED |
| GROW-R08 | Harvest, inventory, traceability and analytics | PROPOSED |
| GROW-R09 | Dashboard completeness, accessibility and scaling | PROPOSED |
| GROW-R10 | 420Location, Registry and public discovery | PROPOSED |
| GROW-R11 | 420AI, 420Compute and private media | PROPOSED |
| GROW-R12 | 420Notifications and durable event delivery | PROPOSED |
| GROW-R13 | Ecosystem-wide interaction and privacy qualification | PROPOSED |
| GROW-R14 | Security hardening and supply-chain qualification | PROPOSED |
| GROW-R15 | Reliability, concurrency and recovery | PROPOSED |
| GROW-R16 | Testnet deployment and infrastructure qualification | PROPOSED |
| GROW-R17 | Unified exact-source pre-testnet qualification | PROPOSED |
| GROW-R18 | Final freeze and formal remediation closeout | PROPOSED |

## Acceptance policy

Use exact-source, dependency-aware qualification, preserve applicable historical evidence, archive original receipts in the dedicated qualification-evidence branch and independently verify digests. Do not dispatch unrelated ResourceProtocol, Resource 8A8 or other app suites. No skipped gate is a pass. No merge before mandatory protections are verified. R01 must close only after complete dependency/reverse closure and evidence disposition, not by a roadmap update alone. See [inventory](420GROW-DEPENDENCY-INVENTORY.json) and [acceptance register](420GROW-ACCEPTANCE-REGISTER.json).

## GROW-R01 qualification result — December 26, 2026

GROW-R01-Q01–Q06 qualification executed against baseline `915e829f3932f8e0a1c342cef2f2fb1eee4fbd6f` using exact candidate `ad53ed493e5d5d59277df166822eaebeb26ea1ee`. [Run 51983811933](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51983811933) completed successfully; 2,256 of 2,260 tracked Go files parsed, four testdata probes explicitly excluded, 286 production package identities, 244 test package identities, four modules. All Grow files accounted for; zero manual production import graph discrepancies. Reverse closure contains no external imports of Grow-owned packages; shared reverse consumers are recorded in the exact AST evidence. Canonical inventory and register correspondence and Grow CI scope classifier passed. Historical six recorded passes retained without independent original receipts or current-source credit.

[Exact AST and scope evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/d2390defe1449027a768a26887b6fa72be4554e7/qualification/ad53ed493e5d5d59277df166822eaebeb26ea1ee/grow-r01-exact) (11 manifest entries independently verified) and [original run receipts and job logs](https://github.com/abvhiael/420-integrated-v0.1/tree/ae5b09d442d5f1e459b3b6bdc977a37e2f75a3b3/qualification/ad53ed493e5d5d59277df166822eaebeb26ea1ee/grow-r01-receipts) (six manifest entries independently verified) are permanently retained in the dedicated evidence branch. The qualified source remains immutable. At the initial qualification checkpoint, R01 was integration-pending; the final verified integration and closure are recorded below. No unrelated application or global qualification was run.

## GROW-R01 formal closeout — December 26, 2026

**CLOSED — qualified, integrated and verified.** [PR #1826](https://github.com/abvhiael/420-integrated-v0.1/pull/1826) merged at `ea0dc269fe662bdc985bc84cc7ff6828bbdae0e2`; its merge tree exactly matches PR head `cc28d26b849ed9e805512fafc1b472788a7a6a9d` and preserves integration base `2141cdf4ed1ed1b41d6df0e39880603f085baa49`. The historical AST baseline and exact qualified source remain unchanged. The 335 concurrent main paths since that baseline contained no Go or Grow dependency change; CA-03 and HSM-UX01 were retained, including both newer Resource scheduler controls.

Seven actual exact-head PR workflows completed successfully. Five scope-only gates validated the 20-path integration diff and unchanged executable bodies of 83 existing jobs; the two Grow scope jobs passed and the application suites were skipped. In total, 85 jobs were skipped, not passed. No application, ResourceProtocol, Resource 8A8, database, browser or contract suite was executed for integration. The PR results supersede the preliminary branch preflights; no qualification credit is attributed to incomplete preflights. Branch API confirmed main unprotected, no required status checks and no active ruleset; exact merge requirements were verified. Five unrelated non-required Cloudflare preview checks failed and were not rerun; no deployment or preview success is asserted.

[Permanent exact PR receipts and job logs](https://github.com/abvhiael/420-integrated-v0.1/tree/62a858a99f04c886016a2f9ee2131b9d58d3fdfa/qualification/cc28d26b849ed9e805512fafc1b472788a7a6a9d/grow-r01-pr-closeout) — 12/12 manifest entries independently verified, in addition to 17/17 original AST and qualification entries. Total 29/29. The qualified source is preserved, the milestone is formally closed, and GROW-R02 is the next proposed milestone. No additional milestone is authorized by this closeout. GROW-V2-16 and live testnet/production acceptance remain blocked; release disposition NO_GO.

## GROW-R02 qualification result — December 26, 2026

**PASS — integration pending.** Exact candidate `eae5c3b7ed414789886a8f8e056efbe9cc076cf3` passed [run 51996675276](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51996675276): 76 Go tests/subtests across seven packages, one real PostgreSQL private HTTP/SQL integration test (13 migrations), 16 browser-interface tests; zero failures or skips in these test counts. Consumer-only architecture retained: 22 Genesis apps, 14 consumer services, 44 canonical service IDs, 29 fixed namespace assignments, 18 pinned authority artifacts, 15 Grow production packages, zero Grow-owned contracts and zero unauthorized production dependencies. The initial verifier-only failure (Go cgo pseudo-import C) was corrected; both historical guards from the initial run passed and are retained with verified unchanged inputs.

[Exact qualification evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/2ff11be745dc4c52ad3d09d162f02aeb1f1be0d3/qualification/eae5c3b7ed414789886a8f8e056efbe9cc076cf3/grow-r02-authority) (14/14), [original receipts](https://github.com/abvhiael/420-integrated-v0.1/tree/66d062632dea0f6ba140842e9c3d4e70e30c33f5/qualification/eae5c3b7ed414789886a8f8e056efbe9cc076cf3/grow-r02-receipts) (6/6), [first-attempt evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/a5e26f32f2fe2b9c1daa9bf4c18256a5b09bc5de/qualification/0583d92c381641668e721cdf72b7e4c1102e44a3/grow-r02-first-attempt) (5/5): 25/25 manifest entries independently verified. Main reconciliation to `2c6a3287412458ae10e22c0a0665337200e5943d` compared complete trees: 303 concurrent changed paths, zero overlap and zero changes to Grow, canonical authority or relevant dependency paths. Qualified candidate retained. PR scheduler isolation and merge remain outstanding. No live adapter or deployment qualification is claimed; release remains NO_GO.

## GROW-R02 formal closeout — December 26, 2026

**CLOSED — qualified, integrated and verified.** [PR #1830](https://github.com/abvhiael/420-integrated-v0.1/pull/1830) merged at `9875477c1005494b0a577339da7ca207fcb17f26`. Its merge tree exactly matches qualified integration head `eeab7ce03f688c1a85f2ca620ca9ae507d21de1d`, with base `f7a3d41b73eba8208a3676057f4cb36005930916`. All seven changed Go files were verified against the canonical gofmt output of the previously qualified source `eae5c3b7ed414789886a8f8e056efbe9cc076cf3`. The 76 Go tests/subtests, one PostgreSQL integration test, and 16 browser-interface tests remain qualified without reexecution. The additional 37 PT-12 paths were reconciled without changing Grow's qualified inputs or overwriting concurrent work.

All eight exact-source PR scope jobs passed. The 25-path diff and all 94 pre-existing job bodies were independently verified; 94 broader jobs were skipped, including ResourceProtocol, Resource 8A8, AUTH-13, Grow full qualification, repository documentation, Indexer and Explorer workloads. Two earlier scope-only formatting attempts failed, were corrected, and are retained as historical evidence rather than passes. GitHub confirmed `main` unprotected, no enforced status checks, no active ruleset, and the PR mergeable. Five unrelated, non-required Cloudflare Workers preview checks remained in progress at merge; no live publication or preview success is claimed.

[Permanent exact PR receipts, job logs and formatter corrections](https://github.com/abvhiael/420-integrated-v0.1/tree/8ecc2a9f324591d3edad44bca3cc8912a19899b0/qualification/eeab7ce03f688c1a85f2ca620ca9ae507d21de1d/grow-r02-pr-closeout) — 16/16 SHA-256 entries independently verified, in addition to the 25/25 original qualification evidence entries (41/41 total). GROW-R02 is formally closed. Consumer-only authority remains unchanged. GROW-R03 is next but not initiated; GROW-V2-16 and overall live/testnet acceptance remain blocked, with release disposition NO_GO.
