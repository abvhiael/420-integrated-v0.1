# High Street Market — pre-testnet remediation roadmap

Baseline `98ac0609a7e8a5968e36235c03f5b8481fcfd45f`. Preserve COM-1–COM-7 historical repository acceptance and COM-8/COM-9 numbering. Genesis application remains release-disabled. HSM-R01 closes upon verified merge with formal historical-only evidence disposition; no current release qualification asserted. Next: operational HSM-T01 only after explicit operator authorization; COM-9 external acceptance remains separate.

## HSM-R01 — Baseline and historical evidence reconciliation

**Status:** CLOSED ON VERIFIED MERGE — historical evidence limitation formally dispositioned.

Inventory exact tree and historical blob comparison; reconcile merged PR and evidence gaps; validate machine-readable register and roadmaps.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R02 — Canonical contract and dependency authorities

**Status:** CLOSED ON VERIFIED MERGE — qualified baseline and shared consumer correction; permanent evidence independently verified.

Pin consumed ABI/version, Registry graph, Wallet, Pay, Market, Arbitration, Indexer and SDK; identify transitive drift; preserve frozen V1 and Genesis release gates.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R03 — Market policy, listing and inventory

**Status:** CLOSED ON VERIFIED MERGE — direct contract qualification, ABI compatibility, scoped hardening and permanent evidence. The Pay cancellation/settlement race was subsequently remediated and qualified in HSM-R04 for new guarded orders; no live migration is asserted.

Direct contract revocation/expiry checks, revision and quantity safety, reserve/release/consume conservation, concurrent purchase and abandoned reservation recovery.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R04 — Payment and Market settlement

**Status:** CLOSED ON VERIFIED MERGE — canonical guarded checkout, payment/cancellation/refund race and recovery qualification; shared unsigned V4 local rehearsal verified. Live deployment remains disabled.

Qualify local EVM native payment, exact invoice/asset/parties, actual balances, cancellation and reporter races, delayed/duplicate/revoked reporting and recoverable reconciliation.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R05 — Refunds and cancellation recovery

**Status:** CLOSED ON VERIFIED MERGE — qualified implementation c14b7c3710b60c6f2b28584e9156bb4f6bc08314. Permanent evidence: qualification/hsm-r05/. HSM-R10 analytics subsequently qualified locally; see R10/R15.

Integrate current merchant and governance funded transfers, request lifecycle, escrow unwind, tips, partial/full delivery, terminal orders, replay and concurrent accounting.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R06 — Arbitration and remedies

**Status:** CLOSED ON VERIFIED MERGE — qualified implementation 38c746ac5ff393df03b4be52eb980157dbb335be. Permanent evidence: qualification/hsm-r06/. Actual contract execution passed; original result parser defect corrected and evidence validated without recompilation.

Buyer/seller dispute, current origin binding, evidence, appeal/finality, separate governed remedy, replay and outage qualification.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R07 — Merchant onboarding and storefront

**Status:** CLOSED ON VERIFIED MERGE — qualified implementation 38bfac30e53707ee34808cd80fae1c2d27ee99f7. Permanent evidence: qualification/hsm-r07/. Controller and payout authority, tenant isolation and canonical publication qualified. Original ABI handoff failure corrected; 142 contract executions retained, 2 ABI, 61 corrective backend, 6 SDK, 28 frontend and 22 Chromium checks passed. Local unsigned V4 resident materialization passed; no live deployment.

Controller/payout rotation, least privilege, tenant isolation, product/variant/media publication, canonical stock and credential provenance.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R08 — Customer lifecycle

**Status:** CLOSED ON VERIFIED MERGE — qualified implementation 6632e82bd7467e6d825078dd0b63a19fd3af0e0d. Permanent evidence: qualification/hsm-r08/. 60 backend, 6 SDK, 1 compiled ABI, 23 frontend and 4 new Chromium scenarios passed; retained buyer dispute Chromium regression passed. No live-chain settlement claimed.

Anonymous browsing; persistent authenticated order/cart recovery; reviewed native checkout; buyer cancellation/completion/dispute, delivery and receipt UX.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R09 — Merchant operations and fulfilment

**Status:** CLOSED ON VERIFIED MERGE — qualified implementation b37feb0993ba65520370c40841ee1dc8619c2a1e. Permanent evidence: qualification/hsm-r09/. 62 backend, 6 SDK, 1 compiled ABI, 14 Wallet/payment and 3 new Chromium scenarios passed; retained merchant refund Chromium regression passed. No live-chain settlement claimed.

Invoice issue, settlement reporter orchestration, fulfilment commitments, encrypted delivery, order pagination, cancellation and refund UI; end-to-end buyer/seller journey.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R10 — Indexer, search and analytics

**Status:** CLOSED ON VERIFIED MERGE — qualified implementation 302a18713da7c94042a7382e28e45055e9bfb46e. Permanent evidence: qualification/hsm-r10/. Original 109 automated tests and security scan passed; corrective Chromium scenarios and R09 regression passed. No live external service or settlement claim.

Current envelopes and ABI, canonical rebuild and reorg halt, bounded paging/notification ingestion, asset/tip-aware reporting and unknown amounts, degraded external service state.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R11 — Shared services and conditional compliance

**Status:** CLOSED ON VERIFIED MERGE — qualified implementation d472bd2dff2845e207ee65886c4656b01847941d. Permanent evidence: qualification/hsm-r11/. 101 targeted tests and browser scenarios passed, secret scan clear; original ABI failure retained. No live provider or settlement claim.

Local adapters for approved Identity/Verify/Names, Notifications/Search/Analytics, compliance admission; optional Swap/Bridge/Rights/Token/Resource remain gated; no real regulated products.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R12 — Persistence, privacy and recovery

**Status:** CLOSED ON VERIFIED MERGE — qualified implementation 1a83e3f5bac5f327f82d17c692d787bc5b5b445c. Permanent evidence: qualification/hsm-r12/. Six targeted tests passed, including migration versions 0–10. Local single-writer SQLite only; no live cloud backup or exactly-once external delivery claim.

All migrations, single-writer SQLite, restart/rollback, backup restore, key rotation, retention, redaction, idempotent outbox; multi-instance only if explicitly approved and qualified.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R13 — Security and supply chain

**Status:** CLOSED ON VERIFIED MERGE — qualified implementation c66ac46753fbd95a0624be79784f1d8f8b0f17e2. Permanent evidence: qualification/hsm-r13/. 52 adversarial tests and 37 Wallet/security tests passed; secret false positive reviewed and moderate-or-higher dependency audit clear. Original failed attempts retained. No external security signoff claimed.

COM-T01–T16 plus new findings; auth/replay/IDOR, media, privacy, financial forgery, dependencies and secrets, bounded adversarial capacity.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R14 — Deployment packaging

**Status:** CLOSED ON VERIFIED MERGE — qualified implementation 1df55604fff130827d075d9ab3cce3d5caebd026. Permanent evidence: qualification/hsm-r14/. Final deterministic backend and Pages packages, five local operational tests and four lockfile checks passed. Original qualification retained. Live provider activation is not claimed.

Reproducible Node24/SDK/Indexer build; Cloudflare Pages and backend packaging, proxy/listener/health, persistent storage, separated manifests, monitoring and rollback; locally exercise.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R15 — Unified pre-testnet qualification

**Status:** CLOSED ON VERIFIED MERGE — qualified implementation 51c2b6a69523179495f4d602facc576b04caf59b. Permanent evidence: qualification/hsm-r15/. HSM-AUD-015: 30 retained and 18 verified replacement assertions. Local qualification only; R16 freeze remains open.

Exact candidate local contract/service/SDK/Indexer/EVM/browser/security/capacity/recovery/deployment scope; reuse independently applicable evidence; run only necessary replacement coverage. HSM-AUD-015 requires assertion-level verification or narrowly scoped replacement for unavailable original artifacts.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

## HSM-R16 — Final evidence and freeze

**Status:** PRE-TESTNET REMEDIATION CLOSED ON VERIFIED MERGE — frozen qualified source 51c2b6a69523179495f4d602facc576b04caf59b. Permanent freeze evidence: qualification/hsm-r16/. All 15 preceding milestones verified; 76 ZIPs and 509 prior checksums independently checked. Operational HSM-T01–T15 and COM-9 remain gated.

Permanent archive and independent checksum/readback, exact SHA and accepted deferrals, merge when eligible and authorized; close pre-testnet only.

Acceptance: evidence-backed implementation, affected qualification only, exact SHA, independently verified archive, register reconciliation and authorized merge/closure. No unrelated application or ResourceProtocol reruns.

Operational-only acceptance: [High Street testnet roadmap](HIGH-STREET-TESTNET-ROADMAP.md). Findings: [acceptance register](HSM-ACCEPTANCE.json). Inventory: [baseline](HSM-R01-INVENTORY.json).
