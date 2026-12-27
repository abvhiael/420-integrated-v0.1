# GROW-R01 — canonical inventory and exact-source reconciliation

**State: IN PROGRESS.** Inspected main `df33444f6755b32fc1f38735eba42f1a20a0f787`, tree `2115524939e9ac0c63334b3be9f9be4b0e3571bd`; previous V2-15 candidate `d949475124c6fa07f11ec47ac8b5604e99cbab56`. Complete recursive Git trees: 26669 current / 7939 historical entries, neither truncated. Grow has 97 tracked files (95 historical), 89 identical; 8 changed/added, no deletions. All 13 ordered SQL migrations and all Grow Go files are unchanged. The eight changed/added paths are:

- `grow/web/420id-client.mjs` — ADDED
- `grow/web/README.md` — CHANGED
- `grow/web/brand-logo.svg` — ADDED
- `grow/web/favicon.svg` — CHANGED
- `grow/web/index.html` — CHANGED
- `grow/web/scripts/build.mjs` — CHANGED
- `grow/web/styles.css` — CHANGED
- `grow/web/workspace.html` — CHANGED

The shared and integration inventory includes 112 tracked files. Shared Go manifests changed (current module Go 1.23, lib/pq v1.12.0, blst v0.3.16); the Location HTTP/deployment sources and new presence reader changed; public SDK and model/uikit source are included in the comparison. New 420ID browser handoff is not private Grow authorization. Historical V2-15 six mandatory workflows are recorded as passed in the canonical ledger; direct lookup of each original run returned HTTP 404. Preserve historical outcomes without certifying unavailable original receipts or current-source PASS. No current tests were dispatched.

Production non-standard-library imports were inspected across all 33 Grow production Go files and the imported shared packages, with reverse edges computed within that graph. The indexed import query returned 28 Grow-local matches and no external Go import matches; this is not an exhaustive AST-validated reverse inventory. Local checkout is unavailable (GitHub DNS resolution fails in the execution container). Exact repository tree metadata and the source inspection are retained in the inventory. Complete repository-level AST reverse scanning and independent historical evidence recovery/disposition remain open.

## CI and repository operation

Existing Grow path triggers include audit documents; V2 push omits plants, telemetry, equipment and cultivation paths; original Grow lacks explicit exact-SHA verification. ResourceProtocol and Resource 8A8 path filters include scripts/workflows, but exclude docs/audit. This inventory-only commit contains no executable changes or workflow changes; no application qualification is appropriate. Branch-protection GET returned HTTP 403; no PR, merge or deployment is represented as authorized/qualified. Do not treat a non-triggering preservation commit as a substitute for mandatory checks. Further CI correction must preserve required protections and be classified before triggering.

## Finding register

| Finding | Priority | Scope | Remediation |
| --- | --- | --- | --- |
| GROW-AUD-001 | P0 | Exact source divergence | R01/R17 |
| GROW-AUD-002 | P0 | Native TLS ingress incompatibility | R03/R16 |
| GROW-AUD-003 | P0 | 420ID/private identity reconciliation | R03/R13 |
| GROW-AUD-004 | P1 | Certificate-bound session enforcement discrepancy | R03/R14 |
| GROW-AUD-005 | P0 | Live database role/isolation/recovery | R04/R16 |
| GROW-AUD-006 | P1 | Tenant administration/provisioning | R05 |
| GROW-AUD-007 | P1 | Public directory live source/scaling | R10 |
| GROW-AUD-008 | P1 | Service/API/UI coverage | R05/R06/R09 |
| GROW-AUD-009 | P1 | Sensor and equipment observation integration | R07 |
| GROW-AUD-010 | P1 | Harvest and inventory reconciliation | R08 |
| GROW-AUD-011 | P1 | AI provider integration | R11 |
| GROW-AUD-012 | P1 | Notification delivery adapter | R12 |
| GROW-AUD-013 | P1 | Notification lease completion time | R12 |
| GROW-AUD-014 | P2 | Pagination and capacity | R09/R15 |
| GROW-AUD-015 | P1 | CI exact-source and path triggers | R01/R17 |
| GROW-AUD-016 | P1 | Current supply-chain and vulnerability scan | R14 |
| GROW-AUD-017 | P0 | Live operational acceptance | R15/R16/R18 |
| GROW-AUD-018 | P1 | Historical evidence retention and lineage | R01/R18 |

See [machine-readable inventory](420GROW-DEPENDENCY-INVENTORY.json), [register](420GROW-ACCEPTANCE-REGISTER.json) and [roadmap](420GROW-PRE-TESTNET-ROADMAP.md). This does not alter historical qualification or enable live release.

## Follow-up source verification and preservation

Indexed reverse-import queries for seven shared Go packages identified Travel/Doobr, public-feed, Location, Event, Search, Compliance and SmokeSignals test consumers. Every returned Go path was reconciled against the exact baseline Git tree and is retained with its blob ID in the inventory. This demonstrates why shared changes cannot be treated as Grow-only, but does not replace a complete AST scan.

Implemented a standard-library-only exact-Git-tree Go AST inventory verifier at `scripts/grow-inventory/main.go` with a regression test. Local `GO111MODULE=off go test -v .` passed `TestExactTreeAndClosures` using a real synthetic Git repository, including nested modules, production/test reverse edges, ignored testdata, and working-tree independence. The GitHub blobs exactly match the locally tested Git blob IDs. Full repository invocation remains unexecuted because the local execution environment cannot resolve GitHub and the connector has no checkout or workflow-dispatch operation. Run the verifier against the pinned baseline without dispatching application suites; evaluate its whole-repository graph and retain exact source evidence before closing R01.

Historical evidence recovery also inspected the complete untruncated `qualification-evidence` tree (20,878 entries) at `28bd6e9cb8331bb587da21809501f49fb7cfe690` and the current main tree. No Grow or candidate-named archive path was found in the checked archive namespaces; the policy-standard exact-candidate directory returned HTTP 404. Original receipts remain unavailable from these checked sources. The historical ledger is not overwritten.

The first inventory-only preservation commit `1f72a510b120349d7dcf75d4154a9f80214599a2` produced zero GitHub Actions runs and five skipped Cloudflare checks, not completed builds. The scanner and fixture are the only new executable source in the follow-up; unrelated application tests are not relevant. Do not open or merge a PR until mandatory protections and trigger-safe exact scope are established.

## Concurrent main reconciliation

Main advanced to `915e829f3932f8e0a1c342cef2f2fb1eee4fbd6f` (21 commits). Full untruncated tree comparison returned 83 changed/added blob paths and 0 removals. All 97 Grow and 112 shared/integration blob IDs remained identical; no overlap with the eight R01 paths. Nine changed Canasta Go files had no non-standard-library github.com import. Current baseline tree: `848747da7c7ad8aae696fb914cba558470e63030`. Preserve newer Canasta/Potopoly files; do not repeat unrelated qualifications. The local AST fixture source and test blob IDs are unchanged. The partial evidence archive is [commit e39e914c801b5796b3b947195133154cec7e716e](https://github.com/abvhiael/420-integrated-v0.1/tree/e39e914c801b5796b3b947195133154cec7e716e/qualification/4027380555b06d8d3212514247cc3b871a444e4f/grow-r01-partial); both manifest checksums independently verified after repository readback. Full AST scan remains outstanding.

## Q03 and Q05 corrective implementation

All six historical recorded PASS outcomes are formally retained as historical only. Original run receipts and candidate-specific archive were unavailable from the checked sources; no independent verification or current qualification credit is claimed. The existing historical release gates remain unchanged; no historical global suite is rerun.

Grow workflows now have symmetric push and PR paths, explicit exact-source checkout, narrow canonical-document paths, a fail-closed diff classifier and a static documentation-only lane. The V2 previously omitted plant, telemetry, equipment and cultivation paths are restored. The public workflow includes directly affected shared Location, SDK and Event paths and Go manifests. Original application test commands and manual full qualification are retained. The new scope/record reconciler at `scripts/grow-inventory/qualify.py` checks path parity, exact baseline file IDs, finding and milestone correspondence, and independently recomputes AST dependency closures when supplied the AST report. These changes require focused CI qualification; no application-wide qualification is authorized by this administrative change. The ResourceProtocol and Resource 8A8 PR-only broad trigger risk remains an integration restriction; do not open a PR until safely resolved.

## GROW-R01 qualification result — December 26, 2026

GROW-R01-Q01–Q06 qualification executed against baseline `915e829f3932f8e0a1c342cef2f2fb1eee4fbd6f` using exact candidate `ad53ed493e5d5d59277df166822eaebeb26ea1ee`. [Run 51983811933](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51983811933) completed successfully; 2,256 of 2,260 tracked Go files parsed, four testdata probes explicitly excluded, 286 production package identities, 244 test package identities, four modules. All Grow files accounted for; zero manual production import graph discrepancies. Reverse closure contains no external imports of Grow-owned packages; shared reverse consumers are recorded in the exact AST evidence. Canonical inventory and register correspondence and Grow CI scope classifier passed. Historical six recorded passes retained without independent original receipts or current-source credit.

[Exact AST and scope evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/d2390defe1449027a768a26887b6fa72be4554e7/qualification/ad53ed493e5d5d59277df166822eaebeb26ea1ee/grow-r01-exact) (11 manifest entries independently verified) and [original run receipts and job logs](https://github.com/abvhiael/420-integrated-v0.1/tree/ae5b09d442d5f1e459b3b6bdc977a37e2f75a3b3/qualification/ad53ed493e5d5d59277df166822eaebeb26ea1ee/grow-r01-receipts) (six manifest entries independently verified) are permanently retained in the dedicated evidence branch. The qualified source remains immutable. At the initial qualification checkpoint, R01 was integration-pending; the final verified integration and closure are recorded below. No unrelated application or global qualification was run.

## GROW-R01 formal closeout — December 26, 2026

**CLOSED — qualified, integrated and verified.** [PR #1826](https://github.com/abvhiael/420-integrated-v0.1/pull/1826) merged at `ea0dc269fe662bdc985bc84cc7ff6828bbdae0e2`; its merge tree exactly matches PR head `cc28d26b849ed9e805512fafc1b472788a7a6a9d` and preserves integration base `2141cdf4ed1ed1b41d6df0e39880603f085baa49`. The historical AST baseline and exact qualified source remain unchanged. The 335 concurrent main paths since that baseline contained no Go or Grow dependency change; CA-03 and HSM-UX01 were retained, including both newer Resource scheduler controls.

Seven actual exact-head PR workflows completed successfully. Five scope-only gates validated the 20-path integration diff and unchanged executable bodies of 83 existing jobs; the two Grow scope jobs passed and the application suites were skipped. In total, 85 jobs were skipped, not passed. No application, ResourceProtocol, Resource 8A8, database, browser or contract suite was executed for integration. The PR results supersede the preliminary branch preflights; no qualification credit is attributed to incomplete preflights. Branch API confirmed main unprotected, no required status checks and no active ruleset; exact merge requirements were verified. Five unrelated non-required Cloudflare preview checks failed and were not rerun; no deployment or preview success is asserted.

[Permanent exact PR receipts and job logs](https://github.com/abvhiael/420-integrated-v0.1/tree/62a858a99f04c886016a2f9ee2131b9d58d3fdfa/qualification/cc28d26b849ed9e805512fafc1b472788a7a6a9d/grow-r01-pr-closeout) — 12/12 manifest entries independently verified, in addition to 17/17 original AST and qualification entries. Total 29/29. The qualified source is preserved, the milestone is formally closed, and GROW-R02 is the next proposed milestone. No additional milestone is authorized by this closeout. GROW-V2-16 and live testnet/production acceptance remain blocked; release disposition NO_GO.

## GROW-R02 formal closeout — December 26, 2026

**CLOSED — qualified, integrated and verified.** [PR #1830](https://github.com/abvhiael/420-integrated-v0.1/pull/1830) merged at `9875477c1005494b0a577339da7ca207fcb17f26`. Its merge tree exactly matches qualified integration head `eeab7ce03f688c1a85f2ca620ca9ae507d21de1d`, with base `f7a3d41b73eba8208a3676057f4cb36005930916`. All seven changed Go files were verified against the canonical gofmt output of the previously qualified source `eae5c3b7ed414789886a8f8e056efbe9cc076cf3`. The 76 Go tests/subtests, one PostgreSQL integration test, and 16 browser-interface tests remain qualified without reexecution. The additional 37 PT-12 paths were reconciled without changing Grow's qualified inputs or overwriting concurrent work.

All eight exact-source PR scope jobs passed. The 25-path diff and all 94 pre-existing job bodies were independently verified; 94 broader jobs were skipped, including ResourceProtocol, Resource 8A8, AUTH-13, Grow full qualification, repository documentation, Indexer and Explorer workloads. Two earlier scope-only formatting attempts failed, were corrected, and are retained as historical evidence rather than passes. GitHub confirmed `main` unprotected, no enforced status checks, no active ruleset, and the PR mergeable. Five unrelated, non-required Cloudflare Workers preview checks remained in progress at merge; no live publication or preview success is claimed.

[Permanent exact PR receipts, job logs and formatter corrections](https://github.com/abvhiael/420-integrated-v0.1/tree/8ecc2a9f324591d3edad44bca3cc8912a19899b0/qualification/eeab7ce03f688c1a85f2ca620ca9ae507d21de1d/grow-r02-pr-closeout) — 16/16 SHA-256 entries independently verified, in addition to the 25/25 original qualification evidence entries (41/41 total). GROW-R02 is formally closed. Consumer-only authority remains unchanged. GROW-R03 is next but not initiated; GROW-V2-16 and overall live/testnet acceptance remain blocked, with release disposition NO_GO.

GROW-R04 formally closed through [PR #1834](https://github.com/abvhiael/420-integrated-v0.1/pull/1834) at `02de0d7dbf498ef98360d2a662446d3fda590afb`. The exact local PostgreSQL migration, role/isolation and restore qualification passed with 44 independently verified evidence entries including integration receipts. Live database provisioning and recovery remain GROW-R16 requirements; GROW-AUD-005 remains OPEN and GROW-V2-16 remains blocked. See [pre-testnet remediation programme](420GROW-PRE-TESTNET-ROADMAP.md).


### GROW-R05 local administration closeout — December 26, 2026

GROW-R05 is qualified, merged and formally CLOSED through [PR #1835](https://github.com/abvhiael/420-integrated-v0.1/pull/1835), merge `7954b15f46a0f7091c7024b550a06fe2de669b6b`; 52 independently verified manifest entries and eight passing scope checks. See [canonical acceptance register](420GROW-ACCEPTANCE-REGISTER.json), [pre-testnet roadmap](420GROW-PRE-TESTNET-ROADMAP.md) and [administration implementation and qualification](420GROW-R05-ADMINISTRATION.md). GROW-AUD-006 local implementation is closed; remaining coverage and live acceptance gates are unchanged. Release NO_GO.

GROW-AUD-009 local sensor/equipment observation integration closed by [GROW-R07](420GROW-R07-OBSERVATION.md), PR #1840. Separate [physical hardware acceptance](420GROW-R07-REAL-HARDWARE-ACCEPTANCE.md) remains NOT EXECUTED; no actuation is permitted.

GROW-AUD-010 local reconciliation closed by [GROW-R08](420GROW-R08-INVENTORY.md), PR #1843. Live production reconciliation not executed; R16 acceptance remains required.

GROW-AUD-008 local service/API/UI coverage CLOSED by [GROW-R09](420GROW-R09-DASHBOARD.md), PR #1845, after R05 and R06. GROW-AUD-014 remains OPEN: R09 pagination and representative commercial-scale qualification completed; R15 reliability, concurrency, recovery and remaining capacity acceptance outstanding. No live production-scale claim.

GROW-AUD-007 local pagination, Registry-reference provenance, canonical visibility, removal, malformed response and outage behavior qualified and merged in [GROW-R10](420GROW-R10-DISCOVERY.md), PR #1847. The live-source component remains OPEN under R16; no live deployment or source claim.


GROW-AUD-011: [GROW-R11](420GROW-R11-PROVIDER-BOUNDARIES.md) local qualification passed and PR #1850 merged; GROW-R11 closed. Canonical live AI/Compute and private Media/Storage activation remain unprovisioned and fail closed. The finding remains OPEN for live authorization/privacy acceptance; no release authorization.

GROW-AUD-012 and GROW-AUD-013: [GROW-R12](420GROW-R12-NOTIFICATION-DELIVERY.md) local qualification passed at `d9b207b84cdb870a2dd219bb377b70aa27bda228` (run 52064227095). All 38 original and corrective manifest entries independently verified. Durable lease fencing, consent, crash recovery, bounded retries and authenticated receipts qualified against real PostgreSQL and controlled TLS owner/provider fixtures; no false delivery acknowledgement. External owner/consent authority/provider live activation and durable idempotency acceptance remain DEFERRED_FAIL_CLOSED; no live delivery or release authorization. Exact-source PR integration completed. Release NO_GO. The adapter finding remains OPEN for live acceptance; the lease-completion finding is CLOSED.


## GROW-R12 formal closure

[PR #1855](https://github.com/abvhiael/420-integrated-v0.1/pull/1855) merged at `db075b90341186ce7d1a96211f52b430a9edcd99` on 2026-12-27. GROW-R12 CLOSED for qualified local implementation; exact PR head `3cbf36bd9604bac372027708d10a374d6e1db8ed`; 39/39 PR paths match the merge inventory, all 158 concurrent main paths preserved. Ten exact-source PR scope checks passed; all 143 existing jobs skipped; no successful application suites repeated. All 38 qualification manifest entries and one [permanent PR receipt manifest entry](https://github.com/abvhiael/420-integrated-v0.1/tree/d7acf18d00dae74aa6a40aa0f4904f291aab2141/qualification/3cbf36bd9604bac372027708d10a374d6e1db8ed/grow-r12-pr-closeout) independently verified (39/39), covering all ten PR scope receipts. GROW-AUD-013 CLOSED; GROW-AUD-012 locally remediated and OPEN for live canonical owner, independent consent authority, provider delivery/idempotency acceptance. External activation remains DEFERRED_FAIL_CLOSED. GROW-R13 next proposed; R16 live acceptance outstanding; V2-16 blocked; release NO_GO.


## GROW-R13 qualification results

[GROW-R13](420GROW-R13-ECOSYSTEM-PRIVACY.md) local qualification passed: 31 passing results, zero functional failures, 14 versioned ecosystem boundaries, public/private AST dependency isolation, retained authority receipts, private runtime vet/build. Original [run 52143653317](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52143653317) at `86972416ed551a0744de4abde623d32a5088fb20` passed all functional qualification; one alignment-space defect corrected in `grow/ecosystem/privacy_r13_test.go`. Formatting-only [run 52145949209](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52145949209) at `404929b53edeac41d880d70d39c292255b4c4dc1` passed; no successful application suites repeated. [Original archive](https://github.com/abvhiael/420-integrated-v0.1/tree/0b0162d093246b2b624c43a893ced7e72e0bd313/qualification/86972416ed551a0744de4abde623d32a5088fb20/grow-r13-ecosystem) (14 entries) and [corrective archive](https://github.com/abvhiael/420-integrated-v0.1/tree/73428f2d81d8d6dc400419a8152f852f3c06ed4a/qualification/404929b53edeac41d880d70d39c292255b4c4dc1/grow-r13-ecosystem) (8 entries) independently verified, 22/22. Exact-source PR integration completed. Live external activation remains DEFERRED_FAIL_CLOSED; optional Compliance and Commerce remain denied; R16 live acceptance outstanding, V2-16 blocked, release NO_GO.


## GROW-R13 formal closure

[PR #1858](https://github.com/abvhiael/420-integrated-v0.1/pull/1858) merged at `951997c260c553e1e09c34e45a0ab5fd0f918554` on 2026-12-27. GROW-R13 CLOSED for qualified local implementation; exact PR head `ca36c8c07c19fc1f4f0bc146bb6980ab83f7b39b`; 22/22 PR paths match the merge inventory. All 136 concurrent paths at PR qualification and one additional disjoint Potopoly workflow change were preserved. Eight exact-source PR scope checks passed; all 139 existing jobs skipped; no successful application suites repeated. All 22 original/corrective qualification entries and one [permanent PR receipt manifest entry](https://github.com/abvhiael/420-integrated-v0.1/tree/699690452ac2af11b7704882e950a24413ee4232/qualification/ca36c8c07c19fc1f4f0bc146bb6980ab83f7b39b/grow-r13-pr-closeout) independently verified (23/23), covering all eight PR scope receipts. Fourteen versioned ecosystem interaction boundaries locally qualified; optional Compliance and Commerce remain denied, external provider activation remains DEFERRED_FAIL_CLOSED. GROW-R14 next proposed; R16 live acceptance outstanding; V2-16 blocked; release NO_GO.


## GROW-R14 qualification results

[GROW-R14](420GROW-R14-SECURITY-SUPPLY-CHAIN.md) local security and supply-chain qualification passed: 56 passing results, zero functional failures, PostgreSQL literal input and export isolation, strict JSON field admission, consistent all-field spreadsheet safety, static analysis, Go reachable-vulnerability scan (21 roots; Go 1.26.12; lib/pq v1.12.0), zero npm advisories at every severity, zero detected secrets, 14 identical clean-build artifact digests, CycloneDX 1.5 SBOM (17 components). [Original run 52153309966](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52153309966), source `e918b2a1931c8353ec26494be1f209b96c8e8068`: all substantive checks passed; single test alignment error. [Formatting-only run 52155210278](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52155210278), source `1b652762a823ab21cadee5c5125a03ec7044b9f9`: passed without repeating successful suites. Original [archive](https://github.com/abvhiael/420-integrated-v0.1/tree/65c5f808b3c894c0ac7671725bad74f396c7e23f/qualification/e918b2a1931c8353ec26494be1f209b96c8e8068/grow-r14-security) (38 entries), corrective [archive](https://github.com/abvhiael/420-integrated-v0.1/tree/d705f925055e21e34e4e7d2f466e9ff9ce1c7f7d/qualification/1b652762a823ab21cadee5c5125a03ec7044b9f9/grow-r14-security) (8 entries): 46/46 independently verified. Exact-source integration completed. GROW-AUD-004 and GROW-AUD-016 CLOSED for their scoped local findings; no known critical/high findings from scoped checks. Live infrastructure, separate provider activation and operational acceptance remain gated; release NO_GO.


## GROW-R14 formal closure

[PR #1860](https://github.com/abvhiael/420-integrated-v0.1/pull/1860) merged at `387bb7fdf2d78380dc1a08c331df581d2638bdf6` on 2026-12-27. GROW-R14 CLOSED for qualified local security and supply-chain remediation; exact PR head `4d4df4427b644113bbc252e2cf5af479df450ec0`; 31/31 PR paths match merge inventory; no concurrent main changes. Eight exact-source PR scope checks passed; 139 existing jobs skipped; no successful application tests, scans or builds repeated during correction or integration. All 46 original/corrective qualification entries and one [permanent PR receipt manifest entry](https://github.com/abvhiael/420-integrated-v0.1/tree/e65ee9f8b560259a00ed7733b39fdc502dcb785c/qualification/4d4df4427b644113bbc252e2cf5af479df450ec0/grow-r14-pr-closeout) independently verified (47/47), covering eight PR scope receipts. GROW-AUD-004 and GROW-AUD-016 CLOSED for their scoped local findings; live native ingress and operational acceptance remain R16 obligations. Zero detected Go/npm vulnerabilities or secret leaks in the qualified scope; 14 matching artifact checksums and 17-component CycloneDX SBOM retained. GROW-R15 next proposed; R16 live acceptance outstanding; V2-16 blocked; release NO_GO.
