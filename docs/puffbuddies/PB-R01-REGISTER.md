# PB-R01 — Deficiency and acceptance register

Baseline `a0e1b7db8cec53590c49a3d45f3ecd89b5e82f93`. All deficiencies OPEN pending applicable remediation/evidence. Confirmed source gaps are distinct from unverified operational obligations; lack of evidence is not a proven exploit or failing test. Severity is release-planning priority, not a vulnerability rating.

| ID | Priority | Classification | Deficiency | Source evidence (under puffbuddies unless noted) | Owner |
| --- | --- | --- | --- | --- | --- |
| D01 | Critical | Resolved upon PB-R05 verified integration | Production-shaped PostgreSQL adapter, physical schema, versioned migrations and qualified restart recovery | storage/postgres.py; persistence/postgres/; PB-R05-POSTGRES-PERSISTENCE.md | PB-R05 |
| D02 | Critical | Resolved upon PB-R04 verified integration | Independent executable TLS service, concrete domain gateway, native configured provider composition, worker and readiness | runtime.py; api/gateway.py; PB-R04-EXECUTABLE-BACKEND.md | PB-R04 |
| D03 | Critical | Repository browser authentication resolved upon PB-R06 verified integration; deployment remains open | Normal wallet sign-in, secure cookies, account binding and renewal qualified; live device/issuer/runtime configuration remains unverified | PB-R06-AUTHENTICATION.md; web/wallet-login.js; api/browser_auth.py | PB-R14/R17 |
| D04 | High | Confirmed | Native iOS placeholder destinations | mobile/ios/PuffBuddies/PuffBuddiesApp.swift | PB-R16 |
| D05 | High | Reconciled locally | Native Android screens and supported API-backed journey implemented and qualified; external Wallet/device/deployment gates explicit. | PB-R15-ANDROID.md | PB-R15 complete |
| D06 | High | Partially reconciled | Android installable debug APK built and independently checksum-verified; iOS compiled candidate remains PB-R16. | PB-R15-ANDROID.md; mobile/scripts/build.mjs | PB-R16 |
| D07 | High | Repository safety controls and consumer web interaction qualified | Contextual safety, conversation teardown, report and block, accessible browser journeys passed. Live operational qualification remains separate. | PB-R12-SAFETY.md; PB-R14-WEB.md | PB-R17 |
| D08 | High | Profile and authorized preview reconciled by PB-R07; discovery preferences, ranking, coarse proximity, pagination and presentation qualified upon PB-R08 integration | Responsive integrated web UX qualified by PB-R14; actual production area catalogue/hosting remains open | PB-R07-PROFILES-MEDIA.md; PB-R08-DISCOVERY.md; PB-R14-WEB.md; web/app.js | PB-R17 |
| D09 | High | Unverified current compatibility | Historical dependency interfaces; current contract/provider binding not established | integrations/ecosystem.py; PB-13 specification | PB-R02/R03 |
| D10 | High | Local repository media storage and authorized delivery lifecycle qualified upon PB-R07 integration | Recovery-fenced private PostgreSQL object storage, access and deletion pass; production provisioning and operational validation remain open | PB-R07-PROFILES-MEDIA.md; storage/private_objects.py | PB-R17/R18 |
| D11 | High | Messenger and notification repository operational integration qualified | Local owner TLS, canonical EVM, PostgreSQL, foreground delivery and privacy/revocation passed; moderator case workflow qualified in PB-R12. Production enrollment and deployment remain open | PB-R10-MESSENGER.md; PB-R11-NOTIFICATIONS.md; PB-R12-SAFETY.md | PB-R17 |
| D12 | Medium | Repository deficiency reconciled; integrated and verified | Approved fixed USD bundles, Oracle conversion, actual Wallet and PostgreSQL, independent TLS merchant owner, canonical local Pay settlement/refund, interrupted recovery and consent policy PASS; deployment-only gates deferred to PB-17 | PB-R13-PREMIUM.md | PB-R13 / PB-17 |
| D13 | High | Confirmed evidence gap | Web tree differs from PB-16; historical job retrieval 404; no current browser/device evidence | Git tree comparison; PB-15/16 records | PB-R19 |
| D14 | High | Open qualification obligation | Final current-main Level-3 closeout and deployment gates deferred | PB-16 qualification; live roadmap | PB-R17/R18/R20 |
| D15 | High | Repository deletion, recovery and case retention qualified | Live provider deletion and operational restore remain open | PB-R05-POSTGRES-PERSISTENCE.md; PB-R12-SAFETY.md | PB-R17/R18 |

## PB-R01 acceptance

| Gate | Evidence | Status |
| --- | --- | --- |
| PB-R01.01 Inventory | PB-R01-BASELINE.md complete non-truncated subtree inventory and component classifications | Recorded |
| PB-R01.02 Historical milestones | PB-0–PB-16 dispositions in baseline; original records preserved | Recorded |
| PB-R01.03 Deficiencies | D01–D15 with scope, evidence and owner | Recorded |
| PB-R01.04 Evidence reconciliation | Exact source tree comparison, PR states, historical records and retrieval limitation | Recorded |
| PB-R01.05 User-facing inventory | PB-MVP-001–015 and promoted surfaces mapped | Recorded |
| PB-R01.06 Registers | This register and milestone gates below | Recorded |
| PB-R01.07 Roadmap | PB-R01–20 scope and exit gates, live roadmap handoff | Recorded |

## Milestone acceptance register

| Gate | Required acceptance evidence | State |
| --- | --- | --- |
| PB-R01 | All seven PB-R01 deliverables present and validated; no new runtime qualification asserted. | Documentation qualification PASS; COMPLETE upon verified integration of PR #1964 |
| PB-R02 | Current interface and authority compatibility recorded; no invented PuffBuddies contract/address/service ID. | 43 focused tests and service verifier PASS; COMPLETE upon verified integration; see PB-R02-PROTOCOL-AUTHORITY.md |
| PB-R03 | All required adapters executable and qualified with provider-backed composition where available; unavailable live gates identified. | Consumer qualification PASS (34 executions, 33 distinct tests); actual upstream TLS owner qualification PASS (7 Go tests and executable build); COMPLETE upon verified integration; see PB-R03-UPSTREAM-OWNERS.md |
| PB-R04 | Backend starts and invokes real domain handlers through configured dependencies; no mock-only production path. | 20 focused tests, source compilation, independent HTTPS service and web schema checks PASS; COMPLETE upon verified integration; see PB-R04-EXECUTABLE-BACKEND.md |
| PB-R05 | Canonical state persists across restart with transactional invariants and migration/recovery qualification. | 13 distinct tests PASS across initial and corrective PostgreSQL 16 runs; COMPLETE upon verified integration; see PB-R05-POSTGRES-PERSISTENCE.md |
| PB-R06 | Eligible adult can enter normally without copying a token; expiry/revocation and fail-closed decisions verified. | 35 repository tests PASS; COMPLETE upon verified integration; see PB-R06-AUTHENTICATION.md |
| PB-R07 | User can create, view, edit and manage authorized photos and preferences; privacy and lifecycle preserved. | 28 repository tests PASS; COMPLETE upon verified integration; see PB-R07-PROFILES-MEDIA.md |
| PB-R08 | Authorized compatible profiles returned and presented; privacy-preserving geography and exclusions verified. | 45 repository tests PASS; COMPLETE upon verified integration; see PB-R08-DISCOVERY.md |
| PB-R09 | Two independent accounts can match only through reciprocal consent and terminate access. | 53 repository tests PASS across retained and corrective qualification; COMPLETE upon verified integration; see PB-R09-CONSENT.md |
| PB-R10 | Matched accounts can communicate through canonical Messenger; revocation and dependency failure honoured. | 40 repository tests PASS across retained and corrective qualification; COMPLETE upon verified integration; see PB-R10-MESSENGER.md |
| PB-R11 | Applicable events deliver current privacy-minimized notifications and respect preferences/revocation. | 55 distinct repository tests and native compilation PASS; COMPLETE upon verified integration; see PB-R11-NOTIFICATIONS.md |
| PB-R12 | Users can invoke safety and account exit; authorized moderators process cases with accountable access. | PASS and complete on verified integration. See PB-R12-SAFETY.md |
| PB-R13 | Approved settlement maps to entitlement only; safety and consent never purchasable; disabled offers explicit. | PASS — COMPLETE (pre-testnet); 34 passing/retained tests including actual canonical local Pay and independent merchant owner; live merchant/Oracle/deployment/settlement gates explicitly deferred to PB-17. See PB-R13-PREMIUM.md. |
| PB-R14 | Complete usable web-first core journey across desktop/tablet/mobile browsers. | COMPLETE — verified main integration `38ee54a289ab4d503867ad483a85f3e8d2c17c14`; nine browser journeys PASS; [evidence](PB-R14-WEB.md). |
| PB-R15 | Installable Android candidate and supported flows qualified where toolchain exists; external gates explicit. | COMPLETE — verified main integration `850c3c4c94684635299b3d907add91304aa47740`; actual owner auth, SDK APK and final Android 15 emulator PASS; [evidence](PB-R15-ANDROID.md). |
| PB-R16 | Compiled iOS candidate and supported flows qualified where toolchain exists; external gates explicit. | OPEN |
| PB-R17 | All achievable deployment preparation complete; genuine live-only obligations explicitly owned by PB-17. | OPEN |
| PB-R18 | No unresolved critical/high repository security/privacy defect in intended release scope. | OPEN |
| PB-R19 | Applicable pre-testnet gates pass with exact-candidate durable evidence; no stale or skipped passes. | OPEN |
| PB-R20 | Reconciled deployable candidate merged and independently verified; explicit live gates remain, no implementation gaps silently deferred. | OPEN |

Each later closure records candidate SHA, affected tests, actual outcomes, retained evidence applicability, outstanding external gates and integration receipt. Preserve this baseline as historical evidence; update status only after evidence. PB-R01 does not authorize additional scope, product features, spending or deployment. No runtime code changes required for the assigned inventory/reconciliation milestone.

PB-R02 disposition: repository consumer/source compatibility slice of D09 reconciled; D09 remains OPEN for PB-R03 provider composition and current shared Pay artifact evidence, plus applicable live gates. No new PuffBuddies contract or service ID.

PB-R03 disposition: qualified executable consumer slice retained; D09 remains OPEN for actual owner bindings, canonical provider-process composition, current shared Pay artifact correspondence and applicable live gates. No owner approval or deployment was inferred from a fixture result.

PB-R03 upstream disposition: repository owner-source gaps resolved and actual local provider composition qualified. D09 source/consumer/provider compatibility slice reconciled; current shared Pay compiled artifact correspondence and actual deployment/network/issuer provisioning remain release gates. The private verifier scheme is implemented, not a claim of real-world issuer approval. See PB-R03-UPSTREAM-OWNERS.md. Advance to PB-R04 after verified integration.

PB-R04 disposition: D02 executable application composition resolved upon verified integration. SQLite local transactional backend qualifies startup and restart; D01 and PB-R05 PostgreSQL physical persistence, migration, durable production revocation/deletion and recovery remain OPEN. PB-R06/07/08/10/11/12/13 retain actual enrollment, richer profiles/proximity, operational owner handoffs and lifecycle/paid-feature work. PB-R17/19 retain live deployment/integrated qualification. Advance to PB-R05.

PB-R05 disposition: D01 repository persistence deficiency resolved upon verified integration. D15 local durable revocation, deletion, restart and exact-current/stale database restoration slice qualified; production fence provisioning, external owner deletion and operational backup/restore remain established PB-R12/R17/R18 requirements. Advance to PB-R06.

PB-R06 disposition: D03 manual browser token entry and repository sign-in/onboarding path resolved upon verified integration. Actual issuer enrollment, approved jurisdiction deployment, physical passkey-device compatibility and live runtime bindings remain explicit release gates. Advance to PB-R07 — Profiles, preferences and private media.

PB-R07 disposition: D08 profile load/edit and authorized preview resolved; discovery and responsive presentation remain PB-R08/R14. D10 private object storage and authorized media lifecycle locally qualified; production storage provisioning and operational backup/hosting remain PB-R17/R18. Advance to PB-R08 — Discovery, proximity and privacy.

PB-R08 disposition: D08 discovery repository implementation and qualification complete upon verified integration; responsive release UX and actual production area catalogue/hosting remain established deployment requirements. Advance to PB-R09 — Likes, passes, matching and consent.

PB-R09 disposition: reciprocal consent, duplicate/concurrent actions, stale epoch rejection, unilateral unmatch, block precedence and PuffBuddies-side messaging authorization locally qualified. Contextual block/report controls corrected and qualified. D11 actual Messenger delivery/remote revocation remain PB-R10, and D07 broader safety workflow remains PB-R12/R14. Advance to PB-R10 — 420Messenger operational integration.

PB-R10 disposition: locally qualified actual Messenger TLS owner, canonical EVM message commitments/receipts and PostgreSQL application consent, encrypted attachments, recovery, revocation and outage denial. Production account-directory enrollment, approved release pins, actual deployment and integrated packaged-Wallet/browser qualification remain explicit deployment requirements. D11 notifications/moderation remain PB-R11/R12. Advance to PB-R11 — Notifications and event delivery.

PB-R11 disposition: canonical recipient-scoped in-app delivery, match and actual confirmed message events, account/eligibility and safety case transitions, preferences, read/navigation, deduplication, stale suppression and native compilation qualified. Live owner enrollment, explicit database migration, native background push provider credentials and real device/store distribution remain deployment gates. Moderator operational workflow remains PB-R12. Advance to PB-R12 — Safety, moderation, verification and account lifecycle.

PB-R12 disposition — PostgreSQL and Chromium safety workflows passed. Advance to PB-R13 — 420Pay and premium entitlement integration.

PB-R13 disposition — approved monthly subscriptions, independent merchant invoice owner and actual local canonical Pay settlement/refund qualification PASS. Formally closed after verified integration; advance to PB-R14 — Web application qualification. Live requirements remain PB-17.

PB-R14 disposition — responsive consumer web shell and all fifteen submilestones implemented; Chromium, Firefox and WebKit desktop/tablet/mobile fixture-backed browser journeys PASS (nine), original 26 tests retained plus one new Wallet transport regression, and verified main integration. Live deployment remains in later gates. Advance to PB-R15 — Android application reconciliation.

PB-R15 disposition — CLOSED_PRE_TESTNET after verified main integration. Actual local TLS Wallet/Identity native auth PASS; Android SDK 35 debug APK PASS; final API 35 emulator consumer journey PASS (1 test, 0 failures/errors/skips). Automatic native Wallet approval/return, physical-device interoperability, production signing, verified live domain association and distribution remain explicit external gates; attachment and membership checkout paths remain web-supported as documented. Advance to PB-R16 — iOS application reconciliation.
