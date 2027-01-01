# 420BnB — testnet-dependent work roadmap

Status: DEFERRED TO OFFICIAL TESTNET / EXTERNAL GOVERNANCE. This is a handoff, **not** a declaration that BNB-2.1 passed, that issuers were approved, or that BnB may enable booking/payments.

Source: PR #600 BNB-2.1 authority gap reconciliation; canonical 420Identity ID-AUDIT-9 and official network manifests govern. Repository truth and current main override this handoff. All stages require approved operators, real deployment provenance and non-secret, independently reproducible exact-SHA evidence. Do not create fake issuer credentials, addresses, receipts, or governance approvals.

## T-BNB-IDENTITY-1 — Official network and Identity420 lifecycle (upstream dependency)

**Prerequisite:** official `developer-hub/manifests/testnet.json` published through network governance, deployed Identity420 with canonical frozen address `0x0000000000000000000000000000000000000436`, approved Genesis/chain ID, runtime code hash, GovernanceTimelock authority, wallet/indexer/search/explorer consistency.

**Run:** canonical `ID-AUDIT-9` production-equivalent acceptance, including profile/issuer/credential lifecycle, real approval/issuance/revocation/expiry transactions, chain reorg/dependency failure and independently checked immutable/config/storage hashes. Reference the upstream qualified SHA and original receipts; do not duplicate Foundry/global suite runs.

**Exit evidence:** valid official manifest, transaction hashes/receipts, code/storage witnesses, runtime hash and matching verifier PASS. BLOCKED while upstream ID-AUDIT-9 is incomplete.

## T-BNB-IDENTITY-2 — Trusted session verifier and production signing keys

**Prerequisite:** independently authenticated Wallet/420Identity session verifier with service-specific BnB audience/chain/network; governance/operator-approved issuer and security owners; a deployed KMS/HSM or equivalent key custody policy (no private keys in repository).

**Run:** pin trusted issuer provenance; exercise key ID rotation with overlap and retirement, revoked-session and inactive-subject denial on *every* protected mutation, compromised-signing-key shutdown/reissuance, provider outage/timeouts, wrong-chain/audience, expiration, clock skew, stale caches, independent recovery, fail-closed restarts and multi-instance consistency.

**Exit evidence:** non-secret issuer metadata, approval reference, verifier runtime/version identities, signed key lineage/public fingerprints, revocation/rotation/incident drill timestamps, request/response and audit-trace IDs, negative test results. No claimed live acceptance from synthetic JWTs.

## T-BNB-PROPERTY-1 — Independently approved host/property issuer

**Prerequisite:** governance approval explicitly naming the authorized legal/operational property verification service and responsible reviewing operators. 420Verify software-build verification is **not** property title/tenancy/licensing authority.

**Policy to approve:** jurisdiction-specific proof of lawful ownership or authorization to host; verified controller and property identifiers; right-to-let and licensing applicability; consent, minimization and retention; evidence freshness; independent reviewer separation of duties; anti-self-attestation; appeals/disputes; issuer suspension and compromised-key response; JTI/subject/property binding, expiry and revocation; audit and removal/escalation standards.

**Run:** verify actual external issuer provenance and revocation checks. Test forged/expired/cross-property claims, disputed or revoked license, changed controller, operator compromise and outage. Claims remain pending until independent verification; no approval by submitting a signed software attestation.

**Exit evidence:** governance decision reference, policy version, issuer identity/public signing-key lineage, reviewer/audit proof, redacted sample claim and valid/revoked history tied to specific properties. No BnB self-approval.

## T-BNB-INTEGRATION-1 — Production-equivalent cross-instance acceptance

**Prerequisite:** all three above gates qualified against the same testnet deployment and release SHA, production-equivalent PostgreSQL and HTTPS services.

**Run:** two or more BnB instances sharing PostgreSQL; actual provider-backed login/logout/revocation/recovery; concurrent session revocation vs property/hold operations, replay and IDOR, cross-tenant/manager capability expiry, property claim forgery/review/withdrawal, policy snapshots, expired credentials, key rotation, outage/restart/recovery, browser and HTTP API permission matrix. Record each request-to-auth-decision with sanitized trace evidence.

**Exit evidence:** reproducible test plan; service images/digests; exact SHA; chain/issuer identifiers; migration/checkpoint IDs; per-case PASS/FAIL and non-secret traces; operator and independent security signoff. Any failed condition keeps publication, settlements and protected actions fail-closed.

## Repository-side work that is NOT deferred

BNB-2.1 code and security acceptance must still implement: fail-closed signed proofs, local account/session/recovery authorization; caller-header spoof resistance; independently reviewed property capability enforcement; PostgreSQL adversarial replay/collision/cross-account tests; affected API route and browser permission matrix; bounded endpoint/issuer configuration, negative verifier tests, key rotation and revocation adapter contracts; CI on exact implementation SHA. These can be completed and recorded as *repository-side Level 1*, not as live external acceptance.

## Qualification and closure

- Preserve Level 1 targeted BnB CI and exact-SHA evidence for local work; no redundant global Foundry/Genesis/Docs qualification.
- Record the above as a separate **testnet handoff**; do not mark them complete merely because unit tests pass.
- BNB-2.1 overall remains **PARTIAL / LIVE-DEPENDENCIES-DEFERRED** until the external gates are witnessed. A later governance decision may define a narrower repository-only milestone, but cannot retroactively assert live acceptance.
- Do not merge or activate restricted functions based solely on this document. Reconcile with current main and apply the usual PR-specific merge approval and qualification rules.

## T-BNB-MEDIA-1 — Independent media moderation operational authorization (BNB-2.2 handoff)

**Deferred external prerequisite; not a completed certification.** App runtime currently verifies externally signed, purpose-scoped media reviewer decisions and replay fences, but cannot create organizational authorization or issue managed signing keys.

- Obtain written independent operator/governance authorization, reviewer identities and separation-of-duties, jurisdiction-specific moderation/rights/privacy policy, appeal and incident-response plan.
- Provision approved KMS/HSM custody, issuer and audience configuration, verifiable public key lineage, rotation/revocation and compromise response; never check credentials into Git.
- Perform end-to-end approved/rejected/revoked decisions using actual reviewers, with negative wrong-media, wrong-decision, forged/expired/replayed/compromised signing assertions and fail-closed provider outages.
- Record authorized independent signoff, exact release SHA, policy version, signed decision/audit identifiers, signer fingerprint and operator acceptance. Until verified, media remains pending and listings cannot self-publish.

Canonical acceptance checklist: `docs/bnb/BNB-2.2-EXTERNAL-ACCEPTANCE-PLAN.md`.

## T-BNB-ACCESSIBILITY-1 — Independent manual WCAG 2.2 AA acceptance (BNB-2.2 handoff)

**Deferred external human acceptance; not a completed accessibility signoff.** Automated Chromium/axe responsive checks already run in app-specific CI, but cannot substitute for actual screen-reader evaluation.

- Deploy the exact tested release to accessible staging/testnet and use qualified human testers for Windows Chrome/Edge with NVDA, macOS Safari with VoiceOver, iOS Safari with VoiceOver, and Android Chrome with TalkBack.
- Exercise signed-in and anonymous guest/host journeys, keyboard-only access, full reflow/zoom, reading order, focus retention/traps, headings/landmarks, form labels/error announcements, calendar conflicts, provider outages, accessible authentication and successful/rejected/pending submission states.
- Record dated human tester identity/affiliation, device/OS/browser/AT versions, checklist and results by criterion, defects/fix and retest SHA, independent signoff and evidence pointers.
- BNB-2.2 live operational release remains **BLOCKED** until human and reviewer evidence is independently verified. Do not mint CI signoff or mark automated axe checks as manual PASS.

The two external gates are *deferred, not waived*. Continue subsequent offline/repository-only roadmap work without activating restricted functions; run only targeted Level 1 checks until real integration/phase milestones.

## T-BNB-CALENDAR-1 — Independently authorized calendar feed acceptance (BNB-2.3)

**Repository-side adapter qualified** on `0b025f776d1c88ab38df959e2a5ef4a8f6a1a56b`, but no live provider authorization is implied. Approve actual calendar feed provider/issuer and property-unit ownership scope, secure independent managed signing credentials and revocation; exercise signed payload hash/issuer/audience/media-independent unit binding, source-ID and event-ID replay/duplicate handling, stale feed detection, outage/rotation/compromise, retention and appeals against deployment-equivalent BnB/PostgreSQL instances. Retain policy decision, operator approval, key lineage fingerprints, real non-secret source evidence, exact service image and per-case acceptance traces. Never configure fixtures or self-signed test keys as a production calendar authority. Until accepted, third-party feed state cannot grant booking/payment/property publication authority; stale signed observations fail closed.

## T-BNB-QUOTE-1 — Authoritative tax, merchant and payment quote acceptance (BNB-2.4)

**Deferred external acceptance, not waived.** BNB-2.4's repository-side price plans and integer itemized snapshots are explicitly nonbinding. Live financial execution requires independently adopted jurisdictional tax/fee rules and updates, current rate/revision issuer provenance, a verified host Pay merchant and activated payout controller, an approved settlement asset/chain, authoritative invoice and signed quote binding through 420Pay (and Pay-governed 420Swap where applicable), key rotation/revocation and consumer pricing disclosure.

**Run on production-equivalent testnet:** verify independent authority for applied tax jurisdiction and currency; canonical payer, merchant, asset, invoice, quote expiry, policy hash and beneficiary split; exact smallest-unit totals; consumer maximum/consent; stale/repriced quotes; wrong-chain/asset/recipient, replay, expired signatures, Pay outage, settlement delay, partial finality and refund paths. Real signing/approval is never replaced by a local SHA-256 snapshot digest. Booking and payment confirmation remain disabled until canonical 420Pay finality and upstream official-testnet gates pass.

**Evidence:** governance and tax-rule references, approved provider/merchant identities, issuer key fingerprint and rotation proof, deployment/release SHA, redacted signed quote and Pay invoice references, provider traces and independent security/operator acceptance.

## T-BNB-BOOKING-1 — Real booking acceptance, 420Pay finality and postpayment lifecycle (BNB-2.5)

**Separately gated operational acceptance, never locally self-approved.** The BNB-2.5 repository-side engine may admit quote-bound guest requests, host approval/decline, enabled instant-request eligibility, prepayment cancellation, timeout expiry and private pending-payment reservation records. This does **not** authorize guests/hosts/admins to confirm a paid reservation or issue refunds.

Before operational confirmation is possible, qualify official Identity and independently licensed property verification; real 420Pay merchant controller, canonical invoice and asset/chain authority; Wallet consent; proof-authenticated payment receipt finality and rollback/reorg handling; exact Pay quote/invoice/payer/host binding; reservation-to-hold commitment and immutable policy snapshots. After confirmation, separately qualify permitted modifications, cancellation policy, optional deposits, partial refund settlement, dispute/Arbitration outcomes, payout and post-stay evidence. Confirmed inventory must be preserved until authorized release and never resurrect expired holds on late payment. Where a real provider is unavailable, remain fail-closed with payment pending/expired and explicit recovery paths.

**Required release witnesses:** governance/operator approvals; authoritative issuer, contract, signing-key and merchant provenance; same chain/testnet/service release SHA; nonsecret signed Pay invoice, accepted amount/asset/recipient proof and canonical finalized receipts; wrong-chain, wrong-merchant, forgery, replay, key rotation, reorg, expired hold, lost connection and competing booking tests; independent security acceptance. Never substitute synthetic JWT, quote SHA hash, client receipt or screenshot for approved finality.

## T-BNB-PAY-2 — BNB-2.6 authorized 420Pay and 420Swap operational acceptance

BNB-2.6 implements a **fail-closed inbound canonical Pay adapter**, not a self-authorized payment processor. The API accepts an independently signed Pay-origin intent only for a live pending reservation and exact immutable quote, activated verified merchant and payout controller, supported chain/asset/amount, and an explicit Pay-governed native $420 or bound Swap conversion route. Quote, principal, merchant, payer, asset, chain, fee/total, nonce and expiry mismatches fail closed. A separately signed **FINALIZED/SETTLED** receipt assertion is tied to canonical invoice/payment ID, chain, asset, amount, merchant and receipt fingerprint, replay ledger and reservation inventory. Late/unmatched records route to recovery without resurrecting stock. Local signed test certificates are synthetic and prove only verifier behavior.

**Pending independent prerequisites:** externally authorized deployment and trust root for actual 420Pay PaymentRouter/InvoiceRegistry/PaymentRegistry/SettlementRouter and MerchantRegistry; approved chain and native $420 asset identifiers; approved 420Swap canonical quote engine and Pay-only settlement adapter; verified merchant activation and payout identity; verified chain finality policy, block/receipt attestation including reorg/reversal/recovery semantics; canonical asset conversion/FX source and time bounds; user Wallet consent and accepted transaction; signed proof issuer key custody, rotation and revocation; end-to-end settlement/fee/payout/refund conservation, independent security signoff, controlled production-equivalent testnet credentials.

**Release gate:** no mocked local signer, quote SHA digest, arbitrary webhook, receipt screenshot, or explorer observation establishes actual independently verified Pay finality. Financial execution and payment instructions must remain disabled until real upstream protocol acceptance and operational authorization. Retain testnet traces for wrong network, double-paid invoice, duplicate receipt, stale route, under-delivery, invalid payout controller, non-final transaction, post-finality reorg, late payment and refund/recovery.

## T-BNB-SETTLEMENT-3 — BNB-2.7 independent refund and host payout acceptance

**App-side Level 1 does not authorize movement of actual customer funds.** Independently deploy and approve canonical Pay SettlementRouter420, RefundManager420, merchant controller, developer compensation vault beneficiary, platform fee/recipient schedule and any Pay-bound 420Swap route. Verify governance-published economic split version and legal tax/refund terms before enabling a booking payout.

On a production-equivalent testnet, reconcile each signed **Pay-captured same-asset amount** against frozen host/platform/developer/retained allocations and refund liabilities. Demonstrate actual authorized partial refund requests and Pay-issued FINALIZED receipts, confirmed original-payer destination, pending payout reservation and finality, eligible checkout/dispute window, beneficiary rotation, failed payout/retry with a fresh canonical operation ID, provider outage, duplicate callback and crash-safe reconciliation, multi-instance concurrent refund-versus-payout race, approval revocation and reorg. Verify no aggregate overpayment/refund and no hidden BnB custody, while preserving future policy/legal liabilities.

Required evidence: exact deployment image/SHA and Registry/frozen address authority, canonical Pay invoice/payment/disbursement/refund IDs, chain/asset/payer/beneficiary approvals, signed key lineage/revocation, finality and recovery traces, immutable split-policy hash, independently approved developer compensation address and schedule, provider security assessment and applicable financial/regulatory authorization. Until separately accepted, the BnB integration is **read-only Pay economic mirroring**, not live disbursement/refund execution.

## T-BNB-TRAVEL-210 — Independent Location, jurisdiction and public map operational acceptance

**Status: DEFERRED TO REAL OPERATOR AUTHORIZATION / OFFICIAL TESTNET.** BNB-2.10 now contains repository-side issuer-verification adapters, location/place bindings, signed jurisdiction policy ingestion, revocation, conservative authorized public listing output, coarse map markers and a public 420Travel consumer. Those are software mechanisms, not approval of an actual property/place authority or legal policy source.

1. Approve an independent 420Location-backed property/place claims issuer with binding evidence, reviewer separation, valid place IDs, property-controller changes, precision policy, retention, revocation, key custody/rotation and issuer incident response. Configure the `BNB_LOCATION_AUTHORITY_ISSUER`, `BNB_LOCATION_AUTHORITY_AUDIENCE` and `BNB_LOCATION_AUTHORITY_PUBLIC_KEY_PEM` only after approval.
2. Approve a distinct jurisdiction-rule authority with lawful hosting eligibility by geographic scope, rule version, effective/expiry dates, appeal procedures, revocation, signed issuance, issuer key lineage and local legal review. Configure the `BNB_JURISDICTION_AUTHORITY_*` parameters separately. A country string, public-region label or cannabis-friendly tag is **not** approved policy evidence.
3. Authorize publicly displayed **coarse one-degree grid** BnB marker positions separately from precise 420Location places. Do not geocode private addresses or publish exact home coordinates. Review privacy leakage, low-density areas, association takeover, stale map marker, property withdrawal and cross-property controller transfers.
4. Deploy separately authenticated HTTPS `BNB_TRAVEL_PUBLIC_URL`, `TRAVEL_BNB_PUBLIC_URL` and `TRAVEL_BNB_WEB_URL` origins and test issuer rotation, expiry, revocation, invalid jurisdiction, time boundaries, 420Travel provider timeouts, stale listing/unpublish/suspend transitions, concurrent version changes, cross-instance PostgreSQL, browser handoff and manual screen-reader map/list experiences.
5. Independently witness signed real claim IDs, policy revisions, real public place projections, actual legal review and provider/operator signoffs. Retain nonsecret exact-SHA release evidence, deployment manifests, key fingerprints, redacted claim proof receipts, retraction traces, migration version and cross-service CI logs.

**Fail-closed release rule:** without authorized source configuration and valid current proofs, the Travel accommodation consumer must show no authorized listings or return unavailable. This gate does not activate Travel Genesis booking, 420Pay settlement, delivery transactions or downstream payment finality.

## T-BNB-TRAVEL-210A — BNB-2.10 residual *live-testnet-only* acceptance (explicit deferral)

**Deferred—not waived.** The following cannot be truthfully completed with an isolated developer database or synthetic tokens:

- Obtain governance/operator authorization for the external independent 420Location property/place issuer, review actual property-to-public-place/controller evidence, validate issuer separation, key custody, key rotation and revocation, publish authorized public-key fingerprints and redacted signatures. Bind only legally approved and current claims to actual property identifiers.
- Obtain jurisdiction-qualified independent legal/policy approval for each supported place/property jurisdiction; witness the rule's effective dates, revision, geographic coverage, restrictions, appeals, source lineage and revocation. Do not turn absent or expired approval into an `allowed` policy.
- Authorize any coarse map cell as safe to publish for the specific property; verify precision restrictions, sparse-area privacy, withdrawal, reassignment, and transfer. Public-region labels cannot supply exact property locations.
- Deploy approved independently authenticated HTTPS 420Location, 420Travel, 420BnB, policy issuer and multi-instance PostgreSQL; provision non-secret network identities and scoped signing key fingerprints outside the repository. Record deployment SHA/image digest, schema migration #018 and source-of-truth revisions.
- Execute production-equivalent two-instance cross-service scenarios with authentic approvals: issue→discover→revoke→remove, signed-policy allow→expire/prohibit→remove, property transfer/version change, stale cached map/list withdrawal, issuer replacement, credential compromise, outage and recovery, browser screen-reader acceptance, live handoff/booking freshness, observability and reviewer approval. Retain timestamps, sanitized per-case traces, redacted receipts and independent security signoff.

**Testnet exit rule:** Never mark this gate PASS without independent source approvals and witnessed deployment evidence. The repository-side `bnb210_external_acceptance.py` probes only evidence completeness and public HTTPS contracts; it explicitly reports `operator_approval_verified=false` and is not a legal certificate. Continue with other repository-side roadmap implementation while preserving fail-closed production visibility and disabled Travel financial paths. Do not rerun repository-wide Foundry or Docs outside the canonical phase boundaries.

## T-BNB-REPUTATION-211 — Real 420Reputation issuer and moderator acceptance

**External/testnet gate only — not evidence that BNB-2.11 repository work is complete.** 420BnB provides a signed, service-scoped read projection of verified completed-stay review status/rating and a signed receipt acknowledgement mechanism. A live 420Reputation service/operator, independently approved service issuer, public signing keys, revocation/key rotation and actual downstream ingestion proof are not established by BnB source code.

Require official 420Reputation consumer contract qualification and its authenticated production-equivalent deployment, approved reviewer issuer for guest reviews, host response moderation and abuse adjudication, reviewer appeals/withdrawals, moderation incident escalation, multi-instance replay controls, stale/withdrawn-rating propagation, negative-IDOR/privacy tests and an independent manual screen-reader review. Validate external receipts and authoritative scores without granting BnB unilateral reputation authority. Record exact deployed SHA, service IDs, non-secret fingerprints, actual receipt IDs, provider logs, run IDs and issuer/operator/security approval. Preserve fail-closed service-to-service access until then.

## T-BNB-COMPLIANCE-212 — Independent legal eligibility and guest assurance acceptance

**Deferred external requirement, not a repository-side completion certificate.** Independently approve real 420Compliance regulatory source/decision issuer and responsible licensing authorities, lawful geographic scope and accommodation categories, municipality/province licensing/registration, verified property controller, applicable minimum guest ages and identity requirements, effective/sunset revision, appeals, consent and lawful data retention. Secure issuer public-key custody, rotations, suspension/revocation and authoritative amendment provenance. Bind each claim to the canonical 420Location property-to-place, jurisdiction and current property version.

Production-equivalent testnet validation must witness real 420Compliance service/oracle decisions, independently verified license reference, verified-age and identity provider assertions without recording date of birth or ID documents in BnB, jurisdiction change and changed controller, prohibition or revoked license while Travel lists content, concurrent bookings and policy withdrawal, invalid/stale proof, identity/session revocation, privacy/abuse moderation, audit/redaction and multi-instance cache invalidation. Require operator/legal/security signoff and exact deployment SHA/manifests. Where policy is unverified or expired, listings and protected booking requests must fail closed. Compliance authority approval is not minted from a BnB-controlled JWT.

## T-BNB-SECURITY-213 — Production-equivalent security and economic fault acceptance

**Deferred external acceptance; no locally minted approval may substitute.** Perform independent black-box intrusion/security review against the final deployed BnB API/website and independently operated Identity, Pay, Location, Compliance and Reputation services. Exercise hostile request origins, content injection, cross-tenant IDOR, malicious host/guest role transfers, session revocation, delegated capability expiry, account recovery races, scraping/private-location inference, rate exhaustion, audit retention and appeal workflows with real issuer/key revocation.

On the actual official testnet, witness independent 420Pay payment finality and subsequent reorg/finality-revocation, late receipt after hold expiry, duplicate receipts and JTI, same payment reused across property/reservation, reserve/finalize/fail interleavings, partial and cumulative refund conservation, original-payer refunds, concurrent payouts, payout-controller takeover and failover, receipt and provider reconciliation, refunds and recovery ledgers. Assert no invented confirmation, double-booking, overdistribution, or client-created settlement finality. Record the actual deployed SHA, independent issuer provenance, operator/security acceptance, chain and receipt IDs, reviewer signoff, exact qualified source SHA and cross-instance logs. This external certification is not satisfied by CI fixtures or a signed JSON supplied by BnB itself.

## T-BNB-OPS-214 — Production-equivalent deployment, resilience and recovery

**Status: DEFERRED to independently administered official testnet.** Provision actual staging/testnet infrastructure and approve the image registry digest, managed PostgreSQL 16, migration operator, least-privilege roles, TLS/mTLS and external secret storage. Demonstrate at least two independently deployed BnB API instances sharing durable DB state; exercise PostgreSQL failover and connection exhaustion during holds, idempotency replay, approved moderation and payment recovery. The local Compose development topology and CI service-container tests are not evidence of this acceptance.

Witness encrypted off-host logical/base backups, retention, restricted restore credentials and isolated full restore, with verified schema ledger, application invariants, restore manifest, operator approvals and measured RTO/RPO. Exercise expansion-compatible rollback and a recovery cutover without claiming destructive migrations can be reversed by redeploying an older image. Verify real HTTPS ingress security, redacted tracing/metrics/logs, alert routing, on-call ownership and incident drills, including canceled/stale migration detection, crashed pods, late Pay events, issuer revocation and external provider outages. Record actual deployment exact SHA/image digest, instance identifiers, DB versions, run IDs, encrypted backup fingerprint, witnessed restore logs, operator and security signoff.

### BNB-R2 — Independent canonical deployment verification (T-BNB-OPS-214, T-BNB-IDENTITY-1, T-BNB-PAY-2)

**Owner decision (2026-12-13): defer independent on-chain verification to the official testnet work roadmap.** This is the external acceptance component of BNB-R2 and supplements T-BNB-IDENTITY-1, T-BNB-OPS-214 and T-BNB-PAY-2. Local signed-manifest and adversarial assertion tests do not establish deployed protocol identity.

Before activation, obtain the independently governance-approved official network manifest and release-signing trust root. Reconcile the BnB protocol-release inventory against that manifest, including chain ID, genesis hash, exact source release and ABI versions, all applicable Registry, Identity, Wallet, Pay, Swap and other authority-dependent components, their addresses, deployed runtime Keccak-256 hashes, service identities, approved asset inventory and authorization relationships. Independently query an approved RPC endpoint: verify genesis and chain ID, resolve a finalized checkpoint by height and canonical hash, read runtime code and Registry/service bindings at the same canonical block (EIP-1898 requireCanonical where supported), and reconcile runtime hashes, component versions, asset admission and authorized issuer/controller relationships. Reject absent, obsolete, substituted, revoked or mismatched components and mixed checkpoints. Verify finalized checkpoint identity again after reads and after restart; demonstrate wrong-genesis, wrong-runtime, obsolete ABI, unauthorized asset, revoked issuer and cross-deployment rejection using correctly signed assertions. Preserve the independent approval, manifest/signature digest, verified block identity, runtime and authorization evidence, deployed image/source SHA and actual receipt references. Only then record independent live acceptance; no locally minted approval or test fixture may substitute.

**Status: DEFERRED — independent official-testnet verification not executed.** Repository-side qualification remains separate.

## BNB-3.6 external Pay/Wallet acceptance — explicit Phase 3 deferral (2026-10-12)

**Owner decision: DEFER to this official testnet work roadmap.** Actual user Wallet consent and signing, official-testnet Pay fund movement including partial original-payer refunds and beneficiary payouts, finalized-reorg/finality-revocation recovery, and independent payment operator/legal/security acceptance remain **NOT WITNESSED / BLOCKED**. Preserve the four existing independent gates `T-BNB-QUOTE-1`, `T-BNB-BOOKING-1`, `T-BNB-PAY-2` and `T-BNB-SETTLEMENT-3`; no scope or acceptance criteria are waived.

The detailed independent-witness procedure, trace/receipt checklist, signoff matrix, release guard and privacy rules are in [BNB-EXTERNAL-PAY-WALLET-ACCEPTANCE-DOCKET.md](BNB-EXTERNAL-PAY-WALLET-ACCEPTANCE-DOCKET.md). Repository-side BNB-3.6 / M3-A Level 2 evidence is in [BNB-3.6-M3A-LEVEL2-QUALIFICATION.md](BNB-3.6-M3A-LEVEL2-QUALIFICATION.md), qualified implementation SHA `b01b47a7e72e6af78d34fd965e29a81f95673ad8`. This synthetic/app qualification is not a substitute for independent acceptance.

**Development continuation is authorized, not payment activation.** Keep `travel.bnb_booking=false`, custody/refund/payout unactivated, audit PR #620 draft and unmerged until its planned BNB-3.12 phase qualification/integration decision. Next canonical repository step is **BNB-3.7 — Guest experience**. Return to the blocked external gates only when official network and independently authorized Pay/Wallet operators, test payer, and reviewers exist.


## Phase 7 planning reconciliation — unfinished official-testnet and external acceptance work (2026-10-16)

**Owner direction: move unfinished 420BnB work that requires the operational official testnet or independent external acceptance into this existing testnet ledger, rather than block a pre-testnet Phase 7.** The earlier BNB-7.1–7.18 sequence was a **proposal in conversation, not an approved or committed canonical Phase 7 roadmap**; the numbers below are traceability references only, **not implementation step numbers assigned in the repository**. Nothing here renumbers completed work, declares previously deferred acceptance PASS, or authorizes live functionality. Maintain existing T-BNB owner IDs and their detailed exit criteria above. This register supplements them without duplicating those checklists.

| Previously proposed Phase 7 scope | Existing authoritative deferred gate(s) | Unfinished official-testnet / independent acceptance to retain here |
| --- | --- | --- |
| 7.2 Official network and deployment authority | T-BNB-IDENTITY-1; T-BNB-OPS-214 | Governance-approved official testnet manifest, chain/Genesis/Registry addresses, deployed immutable code hashes, independently approved runtime, release and deployment authority; preserve actual receipt/manifests |
| 7.3 Identity and Wallet | T-BNB-IDENTITY-1; T-BNB-IDENTITY-2; T-BNB-INTEGRATION-1 | Real issuer, approved signer/KMS custody and Wallet sessions, revocation/key rotation, wrong-network and cross-instance adversarial acceptance |
| 7.4 Property and host verification | T-BNB-PROPERTY-1; T-BNB-COMPLIANCE-212; T-BNB-INTEGRATION-1 | Independently authorized property/controller/hosting approvals, issuer and license revocation, live guest/host capability checks |
| 7.5 Calendar and availability | T-BNB-CALENDAR-1; T-BNB-BOOKING-1; T-BNB-INTEGRATION-1 | Independently approved calendar feeds, actual provider delivery, concurrent holds and external stale/revoked inventory acceptance |
| 7.6 Proposed M7-A integration | T-BNB-INTEGRATION-1; T-BNB-IDENTITY-1/2; T-BNB-PROPERTY-1; T-BNB-CALENDAR-1 | End-to-end multi-instance identity/property/calendar acceptance **only when upstream issuers are available**; a repository-side Level 2 milestone cannot be relabeled live acceptance |
| 7.7 Pricing and taxes | T-BNB-QUOTE-1; T-BNB-COMPLIANCE-212 | Independently adopted jurisdiction/tax authority, approved merchant, signed canonical Pay quote, asset/expiry and user disclosure |
| 7.8 Pay, Swap and Wallet | T-BNB-PAY-2; T-BNB-QUOTE-1; BNB-3.6 external Pay/Wallet acceptance docket | Actual approved Pay/Swap deployments, Wallet consent, merchant, chain/asset and finalized on-chain receipts and negative reorg evidence |
| 7.9 Reservation and economics | T-BNB-BOOKING-1; T-BNB-SETTLEMENT-3; T-BNB-SECURITY-213 | Real authorized booking confirmation after payment finality, refunds and host/developer payouts, liabilities, concurrency and conservation |
| 7.10 Search/Travel/Location | T-BNB-TRAVEL-210; T-BNB-TRAVEL-210A; T-BNB-COMPLIANCE-212 | Independent location/jurisdiction issuer approval, real Search/Travel consumer delivery, privacy-safe publication and signed withdrawal/revocation |
| 7.11 Proposed M7-B integration | T-BNB-QUOTE-1; T-BNB-PAY-2; T-BNB-BOOKING-1; T-BNB-SETTLEMENT-3; T-BNB-TRAVEL-210 | Full cross-service booking, settlement and discovery acceptance only after real provider approvals; do not counterfeit receipts |
| 7.12 Notifications/messaging | T-BNB-INTEGRATION-1; T-BNB-OPS-214 | Real independently deployed Notifications/message-provider delivery, privacy/consent controls, acknowledgments and operational failure recovery |
| 7.13 Trust, reputation and disputes | T-BNB-REPUTATION-211; T-BNB-MEDIA-1; T-BNB-SECURITY-213 | Independent moderation/reputation issuer and reviewers, verified stay, legal appeals, dispute evidence and authorized Arbitration handoffs |
| 7.14 Resilience and operations | T-BNB-OPS-214; T-BNB-SECURITY-213 | Production-equivalent real multi-instance, TLS, database failover, encrypted off-host backup/recovery, measured RTO/RPO, alert ownership |
| 7.15 Security/privacy/accessibility | T-BNB-SECURITY-213; T-BNB-ACCESSIBILITY-1; T-BNB-INTEGRATION-1 | Independent black-box attack review, provider key compromise, cross-tenant and data-retention acceptance, actual manual WCAG 2.2 AA screen-reader signoff |
| 7.16 Proposed M7-C integration | T-BNB-OPS-214; T-BNB-SECURITY-213; T-BNB-REPUTATION-211; T-BNB-ACCESSIBILITY-1 | Witnessed combined operations, moderation, messaging, abuse/recovery and human accessibility acceptance, dependent on real infrastructure |
| 7.17 Release-candidate activation | T-BNB-OPS-214; T-BNB-SECURITY-213; all dependent issuer, merchant and operator gates | Approved immutable final testnet image/chain/provider manifests and independently signed controlled-activation decision; no production activation by a CI-only certificate |
| 7.18 Proposed final closeout — external component | All applicable T-BNB gates above | A **separate live-testnet acceptance dossier and authorized go/no-go** after genuine external proofs exist. A repository-side Level 3 closeout cannot assert these unperformed external results |

**Not moved / still legitimate pre-testnet work:** proposed 7.1 merged-Phase-6 inheritance, source and test inventory, implementation of provider adapters, contract validation, secure fail-closed logic, documentation, isolation/integration fixtures, release assembly, local deployment rehearsal and targeted application/security checks. Such work may be organized under a separately approved pre-testnet Phase 7 roadmap. The above mapping transfers only the **unperformed real testnet/external acceptance** portion; it does not presume all software work in the proposed steps is complete. Do not create a circular prerequisite that blocks repository-side implementation on unavailable external authorities.

**Qualification and evidence policy:** Level 1 scoped tests for ordinary pre-testnet implementation, Level 2 at actual approved integration milestones and one Level 3 for the repository-side phase closeout. Independent testnet acceptance is separately witnessed, with actual issuer/operator approvals, deployed source/image SHA, network/chain, receipt and trace identifiers, and dated independent security/operational signoff. No global reruns solely for this documentation-only planning move. Preserve every existing successful run at its original exact SHA. Existing blocked/unwitnessed status remains blocked until specific external gates independently pass.

**Activation and security:** `booking_enabled=false`, `travel.bnb_booking=false`, `financial_execution=false` remain mandatory until independently authorized. Do not enable public listing, real bookings, financial settlement/refunds/payouts, or production deployment based on fixtures, synthetic issuers, simulated transactions or this mapping alone.

## BNB-R11 — Authoritative post-finality recovery (repository qualification)

Repository scope: bind revocation to the original Pay obligation and receipt, retain the confirmed inventory fence, suspend payout during reconciliation, accept replacement finality only with independent authority and fresh inventory checks, preserve immutable settlement history, and project durable guest and host recovery notices. The dedicated PostgreSQL scenario exercises signed revocation, replay, notification isolation, separate API process restarts and replacement finality; Chromium exercises withdrawn confirmation, historical receipt, suspended payout, host notice and restored confirmation. These are synthetic repository-side verifier and presentation tests, not official Pay or Notifications delivery witnesses.

Closure requires passing exact-source affected qualification and independently verified durable evidence, then merge. Until these are recorded, BNB-R11 remains qualification pending. Preserve T-BNB-PAY-2, T-BNB-SETTLEMENT-3, T-BNB-INTEGRATION-1 and T-BNB-OPS-214 external acceptance gates and existing fail-closed activation policy. No live payment, external notification delivery or production readiness is inferred.


## BNB-R13 — Settlement and funding reconciliation

Repository implementation separates immediate Pay distribution (SettlementRouter420) from independently funded deferred accommodation obligations. PaymentRegistry420 refund authorization and RefundManager420 funded delivery are distinct; InvoiceRegistry420 and MerchantRegistry420 invoice, merchant and active payout profile must be bound in Pay-signed evidence. BnB never holds funds. Activated routes require canonical settlement and funding/delivery attestations tied to the frozen quote, invoice, payment, genesis, fee policy and exact allocations. Authority revisions include the complete beneficiary allocation map. Historical replacement finality retains immutable quote integrity rather than requiring an unexpired new quote; current inventory, recovery and independent Pay authority checks remain mandatory. The frontend explicitly labels projections as accounting rather than verified available funds. Qualification pending; T-BNB-SETTLEMENT-3 and independent on-chain verification remain open. Attestations are not direct proof of contract execution.


### BNB-R14 — Discovery provenance
Repository candidate: manifest-bound nonce-signed Travel discovery, revisioned authenticated property pull for Search/Location/Travel, current authority checks and redacted withdrawals. Retain existing durable discovery journal and consumer fences. Independent official Registry/checkpoint and service deployment acceptance remains open; no on-chain verification claim or new transaction authority. Qualification pending.

### BNB-R15 — Encrypted communication and recovery

Deployment remains open. Repository acceptance is tracked in the [R15.9 communication register](BNB-R15-COMMUNICATION-BOUNDARY.md#r159--integrated-acceptance-register).

**R15.3 repository delivery qualification:** PR #1694, source `ea4b3cf`, authenticated communication run 49678820389 and Mail Audit run 49678820537 passed. Actual journal-to-canonical-handler message delivery is qualified locally, including TLS, signed terminal receipts, durable inboxes, interrupted acknowledgments, preference retry and duplicate suppression. Booking eligibility and finalized commitments were fixture-controlled in R15.3; actual local booking authority and conversation lifecycle terminal delivery subsequently passed R15.6 run 50160292278. The official provider and deployed service acceptance remain under T-BNB-R15-DELIVERY. Evidence is retained on `evidence/bnb-r15-3-ea4b3cf` and in the owner's verified ZIP archive. R15.3 delivery implementation is closed on merge without waiving these outstanding integration and testnet gates.


#### Mandatory BNB-R15 official-testnet release gates (owner direction, 2026-12-14)

The official testnet is not released. The following exclusively deployment-dependent acceptance is deferred, not waived:

- **T-BNB-R15-NETWORK:** independently approved official release manifest and trust root, RPC/genesis, finalized canonical checkpoint, deployed ProtocolRegistry and service/runtime bindings, Wallet factory and capability authority verification.
- **T-BNB-R15-WALLET:** actual deployed Wallet extension identity, guest and host consent/signing/execution, finalized transaction receipts, controller recovery and revoked authority rejection on the official network.
- **T-BNB-R15-DELIVERY:** provision approved deployed service identities and secret mounts; witness actual configured Notifications provider delivery, canonical Mail delivery and external SMTP only where separately configured and authorized; verify consent, retry, failure and authenticated outcomes.
- **T-BNB-R15-OPERATIONS:** witness deployed TLS, persistent stores, backup/restore, privacy-safe monitoring and restart recovery against the released infrastructure; retain independently verified release/source identity and evidence.

These gates remain OPEN and mandatory before live activation. Repository-controlled identity resolution, Wallet and Messenger implementation, local chain execution, local cross-service/browser acceptance, security qualification and durable evidence have been addressed by the retained repository qualification; official acceptance remains independent. No local fixture establishes live acceptance. No deployment credential or unavailable official manifest is a prerequisite for implementing those repository obligations.

**R15.4 repository qualification reconciliation:** PR #1699, source `5b5bd15`, run 49716250753 passed isolated PostgreSQL and four-store recovery plus actual TLS Mail and fixture Notifications provider restoration. Source `482e932`, run 49720924647 passed authenticated browser recovery, private ingress redaction and Search/Analytics admission. API telemetry redaction and container access-log suppression receive focused acceptance. Official deployed Indexer/observability payload exclusion, external provider recovery and post-snapshot authoritative reconciliation remain release gates; no production closure is asserted. See the R15.9 register for the subsequently qualified local boundaries and remaining external gates.

**R15.5 repository frontend qualification:** PR #1701; full application browser scenarios passed through Identity revocation in run 49900758333, source `fbeb19a`, with closure/sign-out subsequently passing focused run 49913074387. Runtime accessibility passed in run 49888560564. Preserve earlier qualification; official deployed Wallet/Identity/Messenger and provider acceptance remain external gates.

#### BNB-R15.6 repository qualification (closed, 2026-12-17)

[PR #1703](https://github.com/abvhiael/420-integrated-v0.1/pull/1703) merged as [94fe0ea](https://github.com/abvhiael/420-integrated-v0.1/commit/94fe0ead12f3065b20b285db71e653ec3cb165c6). [Unified run 50160292278](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50160292278) passed on [35590b9](https://github.com/abvhiael/420-integrated-v0.1/commit/35590b902684800ed0f38e7e66a1c2d51a2350e6). All 13 selected workflows passed. The [permanent archive](https://github.com/abvhiael/420-integrated-v0.1/tree/d0764cf9d4626073f4f1b075af8d0de132fc6744/qualification/35590b902684800ed0f38e7e66a1c2d51a2350e6) contains the original [artifact 17165517253](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50160292278/artifacts/17165517253), job logs, receipts, six prior R15 artifacts and checksums. All 25 files matched on readback. Artifact SHA-256 is `ac0add4ebabedccb974ab056fd13eacab2f56370c331607f8750820a29becd07`.

The [R15.9 register](BNB-R15-COMMUNICATION-BOUNDARY.md#r159--integrated-acceptance-register) records the six-service result. Eight interrupted acknowledgments reconciled. Consent withdrawal held four retries. Suspension blocked both pending channel attempts. After quarantine review, each participant had three readable Mail notices and three provider deliveries. The unrelated account received zero. Official testnet deployment remains a separate gate.

#### BNB-R15.8 repository qualification (closed locally, 2026-12-17)

The post-snapshot recovery implementation [PR #1710](https://github.com/abvhiael/420-integrated-v0.1/pull/1710) merged as `5abc082969a5bdc2c48ce896041531abb4bfe736`; [run 50180954693](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50180954693) passed three focused recovery tests. Integrated security [PR #1713](https://github.com/abvhiael/420-integrated-v0.1/pull/1713) merged as `3f71a87acc79b0afea593bb6dc269a3872b9ccd2`. [Run 50186255219](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50186255219) passed on exact source `b6d7572f8f7cc044b9534fdc8549f75a702c2313`; Runtime Slice 50186255272 passed. The integrated checkpoints cover actual Wallet blocking, signed moderation, retention and post-snapshot tombstones, current Identity revocation, unauthorized dispatch denial, plaintext canaries, responsive and keyboard accessibility checks. Three ingress privacy tests, Search and Analytics privacy packages and one Indexer privacy test passed. Original artifact 17178385307 was independently downloaded and its ZIP SHA-256 `7b6bae62e0bf1d5f7439b2eac87c377239f375123146f9ec283814bd7c0a560a` and all ten embedded checksums verified. The [R15.9 register](BNB-R15-COMMUNICATION-BOUNDARY.md#r159--integrated-acceptance-register) records the local results and external limits. Earlier qualification remains retained. Official deployed-service privacy and observability, provider and offsite recovery gates remain open.

#### BNB-R15.7 and BNB-R15.9 — Final repository closure

**Repository-level BNB-R15.7 and BNB-R15.9 acceptance: closed upon merge of PR #1718.** The [final evidence manifest](BNB-R15-FINAL-EVIDENCE.json) pins the inherited archive and supplemental archive at `8133f912625d2a4a05d5a0a89b9e62d0d7d830c9`. Exact-source qualification [run 50211945458](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50211945458), head `3ea1536768f1006ba9cb9326b1a77188d4b8d48d`, passed verification of 31 retained runs (29 successes and two reconciled historical failures), 71 artifacts, 33 logs, 159 embedded checksums, 25 scenario references and six tamper rejection tests. Its original binary artifact and job log are permanently retained at `a15ef4ecbfef237b16926e9c7450dbf9b17c5f2a:qualification/bnb-r15.9-final`; original ZIP SHA-256 `6452335d1dc4149e5d1d0de84364744611612dcdd6b5f3627c896b3513f92fc3`. All 25 register scenarios passed within their stated local boundaries; reference integrity is not a new functional execution. The inherited archive and qualification remain unchanged. PR #1708's manifest and verifier were incorporated through merged PR #1716; its obsolete documentation is superseded by this reconciliation. No live activation, official network, external provider, deployed observability or operational acceptance is asserted. T-BNB-R15-NETWORK, T-BNB-R15-WALLET, T-BNB-R15-DELIVERY and T-BNB-R15-OPERATIONS remain OPEN and mandatory.


## BNB-R16 — Operational cross-service deployment and acceptance (owner deferral, 2026-12-19)

**Owner decision: transfer the unfinished operational deployment and consolidated end-to-end acceptance to the official testnet work roadmap.** These obligations are deferred, not waived or certified. Reuse T-BNB-REPUTATION-211, T-BNB-INTEGRATION-1, T-BNB-IDENTITY-1, T-BNB-IDENTITY-2, T-BNB-SECURITY-213 and T-BNB-OPS-214; this entry supplements their existing requirements and does not introduce another pre-testnet phase.

- Deploy the actual BnB, Identity, Trust, Reputation and independent Arbitration services together with approved service identities, authenticated transport, persistent stores, issuer credentials and released network/Registry bindings. Finish any outstanding operational wiring, including authoritative Identity/Trust server counterparts, scoped Reputation proof issuance and review reconciliation, and independent Arbitration proof delivery. Existing client adapters and executable entrypoints do not establish deployed integration.
- Witness canonical Reputation ingestion from actual BnB endpoints, signed acknowledgment, downstream correction, authoritative Identity and Trust associations, and independent moderation. Exercise actual Wallet-authorized Arbitration case creation, reservation/property/participant binding, canonical ruling and appeal lifecycle, finalized outcome ingestion, replay and unauthorized/revoked authority rejection. Preserve independent 420Pay authority for all financial remedies; BnB must not execute payments or invent settlement finality.
- Qualify consolidated cross-service acceptance against the operational environment, including independent outages, process restarts, interrupted delivery, durable reconciliation, duplicate suppression and fail-closed revocation. Permanently archive exact-source and deployed-image provenance, actual authenticated traces, signed receipts, network/checkpoint references and independent acceptance results; verify their integrity before marking these deferred gates complete.

**Retained repository evidence:** PR #1725, head `0111bca36a1c297f0ec31e506815e3af38be8328`, had twelve successful workflows and three skipped workflows; Commerce security run [50447068322](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068322), focused Arbitration run [50447068227](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068227), R16 schema run [50447068274](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068274), and Reputation regression run [50447068232](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068232) are retained at their original source identity. Subsequent executable and transport changes must retain their own qualification results and must not be represented as having passed integrated operational acceptance. Repository evidence archival, merge and reconciliation of the development roadmap remain separate repository closeout obligations.

**Status: DEFERRED / NOT EXECUTED.** The owner permits development continuation without waiting for these deferred operational gates. No live activation, financial authority, production readiness or successful consolidated cross-service acceptance is asserted. Preserve fail-closed activation settings. Do not rerun unrelated suites merely because this documentation records the scope transfer.


### BNB-R16 — Formal pre-testnet phase closure (2026-12-19)

**CLOSED by owner direction, with outstanding operational integration and consolidated acceptance transferred to the testnet ledger above.** PR #1725 merged into `main` as `9675bd5884967c291d523bea189eb9bcc5a45cb6`. This is an administrative development-phase closure, not a certification of complete integration or production readiness. No testnet obligation is waived. Preserve earlier passing results at their exact source identities; subsequent changes are not retroactively covered. Original binary evidence archival and independent checksum verification have not been established by this closure record. The following permanent source-controlled register records the observed workflow outcomes; pending, failed and skipped results are explicitly not passes.

| Source SHA | Run | Workflow | Observed result |
| --- | --- | --- | --- |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068274](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068274) | 420BnB R16 Arbitration and schema qualification | success |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068271](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068271) | 420BnB Runtime Slice | success |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068187](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068187) | 420Arbitration ARB-PRE-07 consumer qualification | success |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068293](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068293) | GEN-SVC-1 Implementation | success |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068322](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068322) | Commerce security review readiness | success |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068295](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068295) | Commerce governed Pay refund qualification | skipped |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068320](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068320) | Commerce merchant builder fast qualification | skipped |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068288](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068288) | Commerce service fast qualification | skipped |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068227](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068227) | BnB R16 independent Arbitration authority | success |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068231](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068231) | Commerce R16 dependency repair | success |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068243](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068243) | 420BnB R15 authenticated communication | success |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068232](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068232) | 420BnB R16 focused review regression | success |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068237](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068237) | 420Arbitration ARB-PRE-10 whole-stack qualification | success |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068210](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068210) | Resource 8A8 capacity and manifest qualification | success |
| `0111bca36a1c297f0ec31e506815e3af38be8328` | [50447068311](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50447068311) | 420ResourceProtocol Audit Qualification | success |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044539](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044539) | Commerce merchant builder fast qualification | skipped |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044477](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044477) | Commerce service fast qualification | skipped |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044645](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044645) | Commerce governed Pay refund qualification | skipped |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044681](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044681) | 420BnB Runtime Slice | success |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044731](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044731) | BnB R16 independent Arbitration authority | success |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044564](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044564) | 420BnB R15 authenticated communication | failure |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044496](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044496) | 420BnB R16 Arbitration and schema qualification | success |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044661](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044661) | Commerce R16 dependency repair | success |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044542](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044542) | 420Arbitration ARB-PRE-10 whole-stack qualification | success |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044686](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044686) | 420Arbitration ARB-PRE-07 consumer qualification | success |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044571](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044571) | GEN-SVC-1 Implementation | success |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044642](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044642) | 420BnB R16 focused review regression | success |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044456](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044456) | Commerce security review readiness | success |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044655](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044655) | Resource 8A8 capacity and manifest qualification | success |
| `bef04ff71a50d846cc4ba5c22f180f58feb53893` | [50523044650](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50523044650) | 420ResourceProtocol Audit Qualification | in_progress |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969504](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969504) | GEN-SVC-1 Implementation | success |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969503](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969503) | 420Arbitration ARB-PRE-07 consumer qualification | success |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969533](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969533) | 420BnB R16 focused review regression | success |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969669](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969669) | 420Arbitration ARB-PRE-10 whole-stack qualification | success |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969552](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969552) | Resource 8A8 capacity and manifest qualification | in_progress |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969575](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969575) | 420ResourceProtocol Audit Qualification | pending |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969471](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969471) | Commerce service fast qualification | skipped |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969493](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969493) | Commerce governed Pay refund qualification | skipped |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969501](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969501) | Commerce security review readiness | success |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969598](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969598) | Commerce R16 dependency repair | success |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969488](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969488) | BnB R16 independent Arbitration authority | success |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969490](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969490) | Commerce merchant builder fast qualification | skipped |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969635](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969635) | 420BnB R15 authenticated communication | in_progress |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969538](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969538) | 420BnB R16 Arbitration and schema qualification | success |
| `4390f0bee1615868e9f16eca679481ef751e09ee` | [50528969581](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50528969581) | 420BnB Runtime Slice | success |

No redundant qualification is requested by this administrative closure. Maintain existing fail-closed activation controls and the mandatory deferred acceptance criteria above.

<a id="bnb-r17--qualification-and-operational-release-reconciliation-2026-12-19"></a>

## BNB-R17 — qualification and operational release reconciliation (2026-12-19)

**Status: PRE-TESTNET R17 CLOSED (2026-12-19).** Repository qualification, candidate publication and evidence reconciliation complete. Independent release approval and operational deployment acceptance remain mandatory deferred testnet work by explicit owner authorization; no official release or live acceptance is claimed. [Implementation PR #1729](https://github.com/abvhiael/420-integrated-v0.1/pull/1729) was merged, followed by documentation PR #1730. The qualified pre-network release candidate is pinned to `3087e092687a8691cb2060a969ceca6d1e0ac93c` ([source](https://github.com/abvhiael/420-integrated-v0.1/commit/3087e092687a8691cb2060a969ceca6d1e0ac93c)); this is not an approved official release.

The 76 passing checks comprise **75 focused tests at inherited source `45b0a174b09a6aba4ab56b0cc9bb203cf4306e93`** ([run 50533763229](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50533763229)) and **one isolated Compose rehearsal at `bb5e834`** ([run 50536484653](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50536484653)). The earlier run failed during rehearsal collection after the focused tests passed; the later source fixes only the rehearsal import path. [Full Runtime Slice run 50533762531](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50533762531) succeeded at `45b0a174`, with 1,199 runtime tests passed and one skipped, plus 19 classifier and eight migration/deployment tests passed. These historical receipts are retained with their original identities.

The subsequent [R17 deployment run 50540860814](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50540860814) passed 75 focused checks plus one Compose rehearsal on the exact pinned candidate, with zero failures, errors or skips. Its downloaded artifact 17330858093 SHA-256 `cd569e67ca7cdf7e9f029a56c7df753417cba5e21999533af8960f9499b9db23` matches GitHub metadata; all seven embedded checksum entries were independently verified. The receipt records `scope=isolated_ci_only`, `official_testnet_accepted=false` and `cross_release_rollback_accepted=false`. [Runtime Slice 50540860774](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50540860774) also passed at this exact source. The original ZIP is now permanently retained in the [verified R17 closeout archive](https://github.com/abvhiael/420-integrated-v0.1/tree/ed4d2c39474a56a948522120ef31f9d970bc2604/qualification/3087e092687a8691cb2060a969ceca6d1e0ac93c/r17-publication).

The [commit-addressed original evidence archive](https://github.com/abvhiael/420-integrated-v0.1/tree/66a57be087d698f2dabfc5e6f2318083fcdffff7/qualification/bb5e83478866968e1829b83c60a5cdfbd7debffd) retains four original artifact ZIPs, three job logs, original run receipts, metadata, independent integrity results and SHA256SUMS. All four ZIP digests match GitHub's artifact digests; all nine embedded checksum entries verify. All 15 archived files were downloaded from commit `66a57be087d698f2dabfc5e6f2318083fcdffff7` and their hashes and archive manifest independently verified. The evidence branch reported `protected=false`; branch deletion/force-push restrictions and authorized-writer controls must be confirmed before claiming administrative immutability.

The rehearsal qualifies isolated TLS, both API replica failovers/restarts, PostgreSQL restart with committed-state persistence, all 33 migration entries and tampered-ledger rejection/recovery. Its receipt explicitly records `official_testnet_accepted=false` and `cross_release_rollback_accepted=false`. Temporary `localhost:5000` API/web images, `.invalid` origins, fixture issuer keys and synthetic network/checkpoint hashes cannot become official release inputs by relabeling them.

Pre-testnet R17 acceptance: [candidate publication run 50555073477](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50555073477) **PASS** on isolated workflow commit `6ad3084309718d3d3813b7f208ab498ad692cf52`. The API, web and ingress images were published to GHCR and pulled by immutable digest with configuration identity verification. The publication receipt, exact-source R17 qualification and R17.2 preparation qualification are permanently retained in the repository's [commit-addressed evidence archive](https://github.com/abvhiael/420-integrated-v0.1/tree/ed4d2c39474a56a948522120ef31f9d970bc2604/qualification/3087e092687a8691cb2060a969ceca6d1e0ac93c/r17-publication) (three original ZIPs, 24 embedded checksum entries verified, all three ZIP SHA-256 hashes independently verified after repository readback). The 33-entry publication migration inventory digest matches the previously qualified Neon ledger. The original rehearsal binaries and rebuilt registry candidates are distinct: publication and source qualification do not establish independent approval or live binary acceptance; those exact-digest acceptance requirements remain deferred to testnet. No repeated qualification of unchanged implementation or database-side controls.

**Owner-authorized testnet work — outstanding, not waived or passed (2026-12-19):**

- **R17.1 — independent release approval:** obtain official testnet network/protocol and issuer-keyset bindings, independent approval root and signed approval references; approve the durable registry and exact immutable image digests. The required official manifest was absent and candidate network metadata is not authority.
- **R17.2 — operational deployment:** establish the approved API/web/Travel HTTPS origins, issuer identities/audiences, key fingerprints, secret-manager references, read-only credential mounts and operational deployment target.
- **R17.3 — final database acceptance:** verify the existing Neon database against the independently approved immutable release, and witness actual deployment-host PostgreSQL connectivity using approved credentials, `sslmode=verify-full` and required SCRAM channel binding. Include the packaged production database validation and migration idempotency witness in these two checks, not as new standalone pre-testnet requirements. Retain the 33/33 migration, 63/63 permission and 2/2 repeat SQL reconciliation results.
- **R17.4–R17.6 — live operational acceptance:** witness HTTPS/readiness, replica restart/failover, persistent-state recovery, rollback between two independently approved immutable releases, operational evidence archival and final live acceptance. Existing same-release isolated rehearsal is retained but is not live cross-release rollback proof.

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
