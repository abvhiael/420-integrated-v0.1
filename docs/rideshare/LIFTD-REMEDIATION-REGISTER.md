# LIFTd readiness remediation and acceptance register (R01–R15)

Baseline: `0412d86d7a20ff06457bc0535c6244e5e7e45b91` on 2026-12-20. This supplemental register preserves canonical L01–L03, PT, MBL, LT and TN identifiers and all security/financial authority. No release, production or official-testnet PASS is implied.

| ID | Work package | Priority | Dependencies | Status | Exit condition |
|---|---|---|---|---|---|
| LIFTD-R01 | Canonical baseline and qualification reconciliation | P0 | — | CLOSED — owner-approved historical evidence exception LIFTD-R01-E01 | Baseline inventory, historical reconciliation, PR dispositions, retained certificate integrity and affected owner classification complete; original archives NOT VERIFIED under E01 |
| LIFTD-R02 | Operational backend composition | P0 | R01 | CLOSED — repository implementation, 21/21 focused tests and image packaging PASS; accepted 2026-12-20 | Runnable protected HTTP composition; real PostgreSQL and owner adapter boundaries |
| LIFTD-R03 | Contract and SDK compatibility | P0 | R01 | CLOSED — 50/50 focused tests; accepted 2026-12-20 | ABI, canonical addresses/capability semantics, Wallet/Pay/vault compatibility |
| LIFTD-R04 | Identity, Wallet and Registry | P0 | R02,R03 | CLOSED — 173/173 distinct focused tests; accepted 2026-12-20 | Actual owner consumer contracts, revocation and binding |
| LIFTD-R05 | Location and eligibility | P0 | R02,R04 | CLOSED — 84/84 focused tests; accepted 2026-12-20 | Private routing, signed transport proofs and outage behavior |
| LIFTD-R06 | Dispatch and trip lifecycle | P0 | R04,R05 | CLOSED — 147/147 distinct focused tests; accepted 2026-12-20 | Lease/expiry, authoritative pickup safety decision, concurrent transitions |
| LIFTD-R07 | Pay, Treasury and settlement | P0 | R03,R04,R06 | CLOSED — 85/85 distinct focused tests; accepted 2026-12-20 | Authorized payment/refund/payout/compensation interfaces and conservation |
| LIFTD-R08 | Driver onboarding and vault | P0 | R02,R04 | QUALIFIED — 27/27 distinct focused tests; merge pending | Private receipt/upload and reviewer separation |
| LIFTD-R09 | Communications and Travel | P1 | R04,R06 | OPEN | Messenger, Notifications and Travel owner integration |
| LIFTD-R10 | Reputation and Arbitration | P1 | R04,R06,R07 | OPEN | Canonical review ingestion/correction, disputes/rulings and Pay boundaries |
| LIFTD-R11 | Safety and fraud controls | P0 | R06,R07,R08 | OPEN | SAFE gate assembly, holds and recovery |
| LIFTD-R12 | Privacy and security | P0 | R02,R08–R11 | OPEN | PT-06 risks, retention scheduling, redaction, adversarial changes |
| LIFTD-R13 | Android and iOS completion | P0 mobile | R04–R09 | OPEN — preserve MBL-6 recorded L1 and iOS L2; Android L2 failed | Operational native assembly, affected hardening, same-candidate qualification and retained device gates |
| LIFTD-R14 | Deployment readiness | P0 | R02–R13 | OPEN | Immutable deployable package, managed credentials, migration and recovery rehearsal |
| LIFTD-R15 | Consolidated pre-testnet acceptance | P0 | R01–R14 | OPEN | Affected integrated acceptance, verified evidence archive and frozen candidate |

## Acceptance rules

Record per package: exact executable SHA, input/diff manifest, applicable owner and test scope, observed run/job status, original qualified SHA for retained evidence, artifact path and SHA-256, independently verified digest/result, reviewer and date, blockers and external acceptance mapping. Evidence unavailable is NOT VERIFIED, never PASS. A package cannot close with an unresolved applicable defect or unverified required evidence, except for the specifically owner-approved historical archive custody exception LIFTD-R01-E01 for R01 alone. It is not a general waiver. Documentation-only changes do not invalidate unchanged executable evidence.

## External gates

LT-01–LT-08, TN-0–TN-6, LIFTd-TN-ID/ELIG/VAULT/MSG/A11Y, privacy-retention, SAFE-INCIDENT/SUPPORT/ESCALATION/OPERATOR/DRILL and TN-MBL-1–4 remain NOT ACCEPTED. Actual official testnet authority credentials, live finality, deployed providers, independently witnessed operations, physical devices and signed acceptance remain on [the testnet roadmap](LIFTD-TESTNET-ROADMAP.md) and [external register](LIFTD-TESTNET-WORK-ROADMAP.md). Commercial transport licensing and insurance are separate; no public rides or real payments.

## R01 record

- [Baseline inventory](LIFTD-R01-BASELINE-INVENTORY.json) records the complete 253-file application tree, 16 migrations, 12 artwork assets, all 710 workflow identities, LIFTd documents and identified direct shared dependencies.
- [Qualification reconciliation](LIFTD-R01-QUALIFICATION-RECONCILIATION.md) records historical evidence, PR status, current-main differences and artifact access blockers.
- **R01 CLOSED (2026-12-20):** baseline inventory, historical qualification and roadmap reconciliation, superseded PR dispositions, retained certificate integrity and affected owner classification accepted. Original archive bytes and checksums remain NOT VERIFIED under the owner-approved [R01-E01 exception](LIFTD-R01-ORIGINAL-ARTIFACT-RECOVERY.json). See [certificate integrity](LIFTD-R01-CERTIFICATE-INTEGRITY.json), [shared dependency comparison](LIFTD-R01-SHARED-DEPENDENCY-EQUIVALENCE.json), and [interface-level reconciliation](LIFTD-R01-INTERFACE-RECONCILIATION.json). Actual compatibility and integration requirements remain exclusively with the already assigned R02–R15 packages; no new R01 qualification or historical rerun is required.

## R02 record

- [Operational composition](LIFTD-R02-OPERATIONAL-COMPOSITION.md) and [qualification manifest](qualification/r02/MANIFEST.json): actual 18-service composition, canonical signed authority wiring, one restricted PostgreSQL pool and protected loopback ingress; 21/21 focused tests PASS at the exact backend SHA; separate image-only qualification PASS at the final implementation SHA. Original ZIPs and all contained checksum entries independently verified and preserved as binary Git blobs. No backend rerun after packaging-only changes. **R02 CLOSED (2026-12-20):** local repository acceptance satisfied; owner authorized merge and closure. Qualified executable inputs preserved. Official testnet authorities, actual external TLS deployment and independent provider acceptance remain NOT ACCEPTED and within existing subsequent packages.

## R03 record

- [Compatibility implementation](LIFTD-R03-CANONICAL-COMPATIBILITY.md), [pinned owner inventory](LIFTD-R03-CONTRACT-INVENTORY.json), and [qualification manifest](qualification/r03/MANIFEST.json): 16/16 consumer and 34/34 canonical-owner tests passed at the exact candidate; 30 owner/interface boundaries, 649 compiled ABI entries, 57 canonical identifiers and 91-file exact Solidity closure. Both original CI archives independently verified against their published hashes and all six contained checksums. No shared authority implementation, SDK source, or Genesis address change. Actual owner execution and live admission remain within the existing R04/R07 and testnet scopes. **R03 CLOSED (2026-12-20):** repository technical acceptance satisfied; owner authorized merge and formal closure. Qualified source and test inputs preserved.

## R04 record

- [Authority implementation](LIFTD-R04-IDENTITY-WALLET-REGISTRY.md) and [qualification manifest](qualification/r04/MANIFEST.json): repository owner adapters, independent session grants, actual scoped Registry/Wallet local chain admission and durable authorization; 173 distinct passing tests. Five original evidence archives independently verified against their published hashes and all 20 contained checksums. **R04 CLOSED (2026-12-20):** owner authorized merge and formal closure; repository technical acceptance satisfied. Permanent evidence transfer run [50685407430](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50685407430) succeeded; all five retained ZIP blob identifiers and sizes match the verified manifest. Qualified source retained unchanged. External deployment and independent authority admission remain ungranted under existing operational acceptance gates.

## R05 record

- [Location and eligibility implementation](LIFTD-R05-LOCATION-ELIGIBILITY.md) and [qualification manifest](qualification/r05/MANIFEST.json): actual canonical Location gateway, signed private lookup, route provenance/revision, bounded passenger count, independent transport proof verification, in-app driver handoff, pinned municipal and exclusion enforcement. All 84 targeted tests passed; three original CI archives and ten internal checksums independently verified and retained. **R05 CLOSED (2026-12-20):** owner authorized merge and formal closure. Repository technical qualification accepted; all three original archived ZIP blob identifiers and sizes match the independently verified manifest. No qualified implementation or test inputs changed. Official independently approved geography, live private provider endpoints and independent transport issuer admission remain unverified under existing operational gates; no dispatch, passenger or payment admission is enabled.

## R06 record

- [Dispatch and trip lifecycle implementation](LIFTD-R06-DISPATCH-LIFECYCLE.md) and [qualification manifest](qualification/r06/MANIFEST.json): operational dispatch expiry worker, durable availability and lease recovery, server-enforced pickup confirmation under retained L02.8 policy, authorization rechecks, concurrent assignment/cancellation, emergency recovery and original-trip rejection without rematching. 147/147 distinct focused tests PASS (78 consumer/control, 69 actual PostgreSQL). Six directly affected passing tests superseded by final controls qualification; remaining applicable evidence preserved. Three original CI archives and all 12 internal checksums independently verified; exact binary Git blobs retained. **R06 CLOSED (2026-12-20):** owner authorized merge and formal closure; repository technical acceptance satisfied. Qualified executable and test inputs preserved. Existing external admission and full native platform gates unchanged.

## R07 record

- [Fare, Pay, Treasury and settlement implementation](LIFTD-R07-FARE-PAY-TREASURY-SETTLEMENT.md) and [qualification manifest](qualification/r07/MANIFEST.json): independent fare/prepare authority, canonical invoice/conversion verification, noncustodial Wallet handoff, finalized receipt and funded refund/payout/Treasury evidence, driver compensation and exact development contribution, durable financial conservation. 85/85 distinct focused tests PASS: 36 consumer, 35 PostgreSQL, 14 actual canonical contract tests. Two initial fixture failures corrected and narrowly requalified; 83 passing results retained. Four original ZIPs and 14 enclosed checksums independently verified. **R07 CLOSED (2026-12-20):** owner authorized merge and formal closure; repository technical acceptance satisfied. The final merge preserves all 24 qualified executable/test inputs byte-for-byte and retains the original four archived ZIPs. All four archive byte counts, SHA-256 digests and Git blob identities were independently rechecked against the published CI digests and retained manifest; the archive's previously verified 14 internal checksums remain intact. External provider deployment, live owner execution and operational admission remain NOT ACCEPTED under the existing testnet gates.

## R08 record
- [Driver onboarding and private evidence](LIFTD-R08-PRIVATE-EVIDENCE.md) and [qualification manifest](qualification/r08/MANIFEST.json): R08 repository technical qualification passed on 2026-12-20 with 27/27 distinct focused tests: 19 consumer/client, three actual PostgreSQL persistence, and five actual independent encrypted vault-owner tests. Twelve initially passing consumer tests were requalified at the final implementation SHA; ten unaffected prior tests were retained. Both original CI ZIPs and all six enclosed checksums were independently verified and permanently archived. Merge and formal closure remain pending; external vault deployment and independent transport admission are NOT ACCEPTED. Authenticated direct upload, encrypted owner receipts, exact driver/account/vehicle/document binding, independent reviewer access and remediation, expiry/revocation, isolation, and outage/restart recovery are implemented and qualified in repository scope.
