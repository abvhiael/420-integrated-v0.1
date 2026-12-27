# 420Grow — deferred testnet and release qualification roadmap

**Disposition (2026-10-08): DEFERRED / NOT QUALIFIED.** PR #567 is authorized for repository integration with expressly accepted unfinished gates; this is **not** a Level-3 PASS, security attestation, public testnet acceptance, or production go-live authorization. Implemented candidate: `f920b9f459c12ec7a2fc6badd918d76e5f8e1208`. Keep canonical 420Grow GROW-01–GROW-10 identities unchanged, consumer-only boundaries intact, and no Grow Genesis service/contract/catalog admission.

## Deferred qualification ownership

1. **GROW-L3-SOL — canonical Solidity Level-3 recovery (BLOCKED):** recover `contracts-foundry.yml` full `FOUNDRY_PROFILE=ci` inventory, comprehensive tests and Decision #10 at the exact implementation candidate or properly reconciled release lineage. Run 37825348329 attempts 1 and 2 FAILED: jobs 113476666106 and 113490259647 terminated at runner shutdown/exit 143 while compiling 1,043 files, before tests. Investigate GitHub/Azure runner termination/resource telemetry, preserve cause uncertainty; no falsified PASS, no duplication of Solidity inventory in Genesis. Three other exact-SHA gates already PASS and must not be needlessly rerun: Genesis 37825473703/job 113477097858; integrated 37825535806/jobs 113477308978/113477309254/113477309257/113477309282; Docs 37825623919/job 113477615529.
2. **GROW-10-A — approved live location source (BLOCKED):** bind to an operator-approved public GEN-SVC-2 / 420Location source, valid public FARM/BUSINESS data and allowed visibility/provenance; retain consumer-only data flow and prove missing/private/disallowed source data fails closed.
3. **GROW-10-B — immutable testnet deployment (BLOCKED):** record actual release SHA/artifact digests, hosting, HTTPS endpoints, deployed frontend and optional service, configuration and upstream provenance; do not invent chain identifiers, contracts or wallet functionality.
4. **GROW-10-C — public browser/security/privacy acceptance (BLOCKED):** exercise TLS, CSP, CORS, origin/referrer and cache policy, privacy/coarse-coordinate controls, anonymous access, pagination, malicious upstream responses, outage/timeout handling, keyboard/accessibility and manual device/browser checks against real deployed endpoints.
5. **GROW-10-D — operations and rollback (BLOCKED):** establish owner, live health/alerting, logs without private location leakage, failure/restart/degraded-mode evidence, rollback execution, incident/runbook review and handoff.
6. **GROW-10-E — final testnet go/no-go (BLOCKED):** reconcile actual deployment lineage, collected negative/adversarial evidence and operator acceptance; separately complete any deferred comprehensive Level-3 requirement before claiming phase-qualified or release-ready. Preserve exact run/job IDs, outcomes and evidence.

## Evidence and restrictions

- [PR #567](https://github.com/abvhiael/420-integrated-v0.1/pull/567), [initial Solidity run](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/37825348329), [runner investigation](https://github.com/abvhiael/420-integrated-v0.1/pull/567#issuecomment-6068827125).
- App-scoped Grow candidate [run 37802378736](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/37802378736) PASS; GEN-SVC-2 build workflows have passing *repository* evidence but do not prove live release.
- Release declarations: app-scoped implementation qualified; **Solidity Level 3 NOT PASS; full Level 3 INCOMPLETE; TESTNET NOT QUALIFIED; PRODUCTION NOT QUALIFIED**. Merging repository work with these known exceptions is a project scheduling decision, not waiver of later qualification.

## Current reconciliation

See [GROW-R01–R18 programme](420GROW-PRE-TESTNET-ROADMAP.md). Later V2-15 records a historical reconciled Level 3 pass, not a retroactive pass for the failed original GROW-L3-SOL runs. Current-source evidence and live acceptance remain open.

GROW-R01 exact inventory qualification passed at `ad53ed493e5d5d59277df166822eaebeb26ea1ee`. Historical evidence disposition and immutable archive references are recorded in the [pre-testnet remediation programme](420GROW-PRE-TESTNET-ROADMAP.md); live acceptance remains blocked.

GROW-R01 formally closed through [PR #1826](https://github.com/abvhiael/420-integrated-v0.1/pull/1826) at merge `ea0dc269fe662bdc985bc84cc7ff6828bbdae0e2`. Current-source inventory and integration scope are qualified; the separate live and comprehensive release acceptance gates above remain blocked.

GROW-R02 formally closed through [PR #1830](https://github.com/abvhiael/420-integrated-v0.1/pull/1830) at `9875477c1005494b0a577339da7ca207fcb17f26`. Authority isolation is qualified; the separate live acceptance and release gates remain blocked. See [pre-testnet remediation programme](420GROW-PRE-TESTNET-ROADMAP.md).

GROW-R04 formally closed through [PR #1834](https://github.com/abvhiael/420-integrated-v0.1/pull/1834) at `02de0d7dbf498ef98360d2a662446d3fda590afb`. The exact local PostgreSQL migration, role/isolation and restore qualification passed with 44 independently verified evidence entries including integration receipts. Live database provisioning and recovery remain GROW-R16 requirements; GROW-AUD-005 remains OPEN and GROW-V2-16 remains blocked. See [pre-testnet remediation programme](420GROW-PRE-TESTNET-ROADMAP.md).


### GROW-R05 local administration closeout — December 26, 2026

GROW-R05 is qualified, merged and formally CLOSED through [PR #1835](https://github.com/abvhiael/420-integrated-v0.1/pull/1835), merge `7954b15f46a0f7091c7024b550a06fe2de669b6b`; 52 independently verified manifest entries and eight passing scope checks. See [canonical acceptance register](420GROW-ACCEPTANCE-REGISTER.json), [pre-testnet roadmap](420GROW-PRE-TESTNET-ROADMAP.md) and [administration implementation and qualification](420GROW-R05-ADMINISTRATION.md). GROW-AUD-006 local implementation is closed; remaining coverage and live acceptance gates are unchanged. Release NO_GO.

## R07 external hardware acceptance

The [local GROW-R07 qualification](420GROW-R07-OBSERVATION.md) is CLOSED. The [separate real-hardware acceptance register](420GROW-R07-REAL-HARDWARE-ACCEPTANCE.md) records eight NOT EXECUTED criteria requiring commissioned physical devices, traceable calibration and a verified private deployment. Physical actuation remains prohibited. This is not a testnet GO.

## R08 inventory reconciliation

[Local GROW-R08](420GROW-R08-INVENTORY.md) is CLOSED. Real provider/production data migration and reconciliation remain dependent on R16 acceptance. Forecasts cannot create stock. No release GO is implied.

[Local GROW-R09](420GROW-R09-DASHBOARD.md) is CLOSED. Commercial fixture and three viewport qualification do not certify production capacity, external delivery, live providers or deployment. R15 and R16 retain their respective reliability/capacity and live acceptance gates. Release NO_GO.

[Local GROW-R10](420GROW-R10-DISCOVERY.md) CLOSED. The additive public source route requires configured live approved 420Location publisher endpoint or same-origin public proxy, TLS, deployment, and live policy/source acceptance under R16. Local fixture qualification is not live publication or verification; GROW-AUD-007 remains open solely for this external acceptance. Release NO_GO.


## R11 provider and private-media activation

[GROW-R11](420GROW-R11-PROVIDER-BOUNDARIES.md) local qualification passed and integration merged (PR #1850); GROW-R11 closed. Future external activation requires canonical approved request, encrypted input/result receipt, Compute assignment and settlement proof; authorized Media/Storage ingress, metadata re-encoding and stripping, scoped private access, retention/deletion and fresh affirmative consent. No provider/Storage traffic, image upload or autonomous operation is authorized. R16 and applicable activation acceptance remain outstanding; release NO_GO.

[GROW-R12](420GROW-R12-NOTIFICATION-DELIVERY.md) local qualification passed at `d9b207b84cdb870a2dd219bb377b70aa27bda228` (run 52064227095). All 38 original and corrective manifest entries independently verified. Durable lease fencing, consent, crash recovery, bounded retries and authenticated receipts qualified against real PostgreSQL and controlled TLS owner/provider fixtures; no false delivery acknowledgement. External owner/consent authority/provider live activation and durable idempotency acceptance remain DEFERRED_FAIL_CLOSED; no live delivery or release authorization. Exact-source PR integration completed. Release NO_GO. Activation requires provisioned tenant-scoped worker database role and TLS database connection, authenticated canonical owner and independent authorization, verified signed delivery receipts, provider durable idempotency and operational monitoring. R16 remains outstanding.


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
