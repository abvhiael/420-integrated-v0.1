# PB-R01 — Canonical baseline and implementation inventory

Baseline `a0e1b7db8cec53590c49a3d45f3ecd89b5e82f93` (main, 2026-12-31 local / 2027-01-01 UTC). Historical PB-16 implementation `1f7cb6e93cf9338af748fc27e94ae485a183e9ce`. This is a source/records reconciliation, not runtime or deployed security qualification.

## Source inventory (complete PuffBuddies subtree)

| Directory | Files | Current tree | PB-16 tree relationship |
| --- | ---: | --- | --- |
| api | 3 | `c03f2ac7882532897ce5b643c870fdb813bc49c3` | identical |
| domain | 27 | `78a54794a6782d2052175cfefa0c1c380ff3da37` | identical |
| integrations | 2 | `f3cd9e10df89a98e345b74508e603d08ef2a468f` | identical |
| mobile | 24 | `7a4196917e53d2420ce3a3b496680ce15fb77f69` | identical |
| persistence | 5 | `d0f667ca05319ba50784d97ff5bf569fc21e915c` | identical |
| storage | 2 | `d7f9398e54807517c83058eeec93bb9d0019cbbf` | identical |
| tests | 44 | `04b397acfa0092bc1e1125f55975969763649b73` | identical |
| web | 12 | `f9d597321d16eaa48c6de152e3e598f4019cfc85` | changed from `f837ade47b3a01ff014f855e41bacdf727de830a` |

Total tracked blobs: 119. All recursive directory responses were non-truncated. Inventory scope is `puffbuddies/`; shared providers/contracts are owned by PB-R02/R03.

### api

- `puffbuddies/api/__init__.py`
- `puffbuddies/api/hardening.py`
- `puffbuddies/api/wsgi.py`

### domain

- `puffbuddies/domain/__init__.py`
- `puffbuddies/domain/age_verification.py`
- `puffbuddies/domain/audit_evidence.py`
- `puffbuddies/domain/authorization.py`
- `puffbuddies/domain/boundaries.py`
- `puffbuddies/domain/discovery.py`
- `puffbuddies/domain/discovery_matching_eligibility.py`
- `puffbuddies/domain/eligibility_authorization.py`
- `puffbuddies/domain/eligibility_persistence.py`
- `puffbuddies/domain/eligibility_privacy.py`
- `puffbuddies/domain/eligibility_proofs.py`
- `puffbuddies/domain/eligibility_revocation.py`
- `puffbuddies/domain/eligibility_state.py`
- `puffbuddies/domain/identity.py`
- `puffbuddies/domain/invalidation.py`
- `puffbuddies/domain/matching.py`
- `puffbuddies/domain/messaging_eligibility.py`
- `puffbuddies/domain/messenger_integration.py`
- `puffbuddies/domain/notifications_integration.py`
- `puffbuddies/domain/premium_entitlements.py`
- `puffbuddies/domain/privacy.py`
- `puffbuddies/domain/profiles.py`
- `puffbuddies/domain/repositories.py`
- `puffbuddies/domain/safety.py`
- `puffbuddies/domain/state_machines.py`
- `puffbuddies/domain/types.py`
- `puffbuddies/domain/verification_reputation.py`

### integrations

- `puffbuddies/integrations/__init__.py`
- `puffbuddies/integrations/ecosystem.py`

### mobile

- `puffbuddies/mobile/android/app/build.gradle.kts`
- `puffbuddies/mobile/android/app/src/main/AndroidManifest.xml`
- `puffbuddies/mobile/android/app/src/main/java/org/fourtwenty/puffbuddies/MainActivity.kt`
- `puffbuddies/mobile/android/app/src/main/java/org/fourtwenty/puffbuddies/PuffBuddiesAuthorityPolicy.kt`
- `puffbuddies/mobile/android/app/src/main/java/org/fourtwenty/puffbuddies/PuffBuddiesSecureSessionStore.kt`
- `puffbuddies/mobile/android/build.gradle.kts`
- `puffbuddies/mobile/android/settings.gradle.kts`
- `puffbuddies/mobile/core/api-client.js`
- `puffbuddies/mobile/core/app-shell.js`
- `puffbuddies/mobile/core/platform-adapters.js`
- `puffbuddies/mobile/core/screen-model.js`
- `puffbuddies/mobile/core/state.js`
- `puffbuddies/mobile/ios/PuffBuddies/AuthorityPolicy.swift`
- `puffbuddies/mobile/ios/PuffBuddies/Info.plist`
- `puffbuddies/mobile/ios/PuffBuddies/NativeBridge.swift`
- `puffbuddies/mobile/ios/PuffBuddies/PuffBuddies.entitlements`
- `puffbuddies/mobile/ios/PuffBuddies/PuffBuddiesApp.swift`
- `puffbuddies/mobile/ios/PuffBuddies/SecureSessionStore.swift`
- `puffbuddies/mobile/ios/project.yml`
- `puffbuddies/mobile/package.json`
- `puffbuddies/mobile/runtime-config.json`
- `puffbuddies/mobile/scripts/build.mjs`
- `puffbuddies/mobile/scripts/check.mjs`
- `puffbuddies/mobile/test/mobile.test.js`

### persistence

- `puffbuddies/persistence/__init__.py`
- `puffbuddies/persistence/migrations.py`
- `puffbuddies/persistence/recovery.py`
- `puffbuddies/persistence/revocation.py`
- `puffbuddies/persistence/schema.py`

### storage

- `puffbuddies/storage/__init__.py`
- `puffbuddies/storage/memory.py`

### tests

- `puffbuddies/tests/test_pb_10_integration.py`
- `puffbuddies/tests/test_pb_10_premium_entitlements.py`
- `puffbuddies/tests/test_pb_13_cross_app_integration.py`
- `puffbuddies/tests/test_pb_13_integration.py`
- `puffbuddies/tests/test_pb_14_backend_api_hardening.py`
- `puffbuddies/tests/test_pb_16_security_privacy_audit.py`
- `puffbuddies/tests/test_pb_1_10_privacy.py`
- `puffbuddies/tests/test_pb_1_11_adversarial_state_machine.py`
- `puffbuddies/tests/test_pb_1_12_persistence_recovery.py`
- `puffbuddies/tests/test_pb_1_13_integration.py`
- `puffbuddies/tests/test_pb_1_1_domain.py`
- `puffbuddies/tests/test_pb_1_2_state_machines.py`
- `puffbuddies/tests/test_pb_1_3_persistence_schema.py`
- `puffbuddies/tests/test_pb_1_4_repository_layer.py`
- `puffbuddies/tests/test_pb_1_5_authorization.py`
- `puffbuddies/tests/test_pb_1_6_audit_evidence.py`
- `puffbuddies/tests/test_pb_1_7_migrations.py`
- `puffbuddies/tests/test_pb_1_8_deletion_revocation.py`
- `puffbuddies/tests/test_pb_1_9_invalidation.py`
- `puffbuddies/tests/test_pb_2_10_eligibility_privacy.py`
- `puffbuddies/tests/test_pb_2_11_adversarial_identity_eligibility.py`
- `puffbuddies/tests/test_pb_2_12_failure_recovery.py`
- `puffbuddies/tests/test_pb_2_13_integration.py`
- `puffbuddies/tests/test_pb_2_1_identity_boundaries.py`
- `puffbuddies/tests/test_pb_2_2_adult_eligibility_state.py`
- `puffbuddies/tests/test_pb_2_3_age_verification_interface.py`
- `puffbuddies/tests/test_pb_2_4_privacy_preserving_eligibility_proofs.py`
- `puffbuddies/tests/test_pb_2_5_eligibility_persistence_lifecycle.py`
- `puffbuddies/tests/test_pb_2_6_revocation_expiry_handling.py`
- `puffbuddies/tests/test_pb_2_7_authorization_integration.py`
- `puffbuddies/tests/test_pb_2_8_discovery_matching_eligibility.py`
- `puffbuddies/tests/test_pb_2_9_messaging_eligibility.py`
- `puffbuddies/tests/test_pb_3_profiles.py`
- `puffbuddies/tests/test_pb_4_discovery.py`
- `puffbuddies/tests/test_pb_5_integration.py`
- `puffbuddies/tests/test_pb_5_likes_matching.py`
- `puffbuddies/tests/test_pb_6_integration.py`
- `puffbuddies/tests/test_pb_6_messenger_integration.py`
- `puffbuddies/tests/test_pb_7_integration.py`
- `puffbuddies/tests/test_pb_7_notifications_integration.py`
- `puffbuddies/tests/test_pb_8_integration.py`
- `puffbuddies/tests/test_pb_8_safety_moderation.py`
- `puffbuddies/tests/test_pb_9_integration.py`
- `puffbuddies/tests/test_pb_9_verification_reputation.py`

### web

- `puffbuddies/web/api-client.js`
- `puffbuddies/web/app.js`
- `puffbuddies/web/index.html`
- `puffbuddies/web/package.json`
- `puffbuddies/web/puffbuddies-favicon.png`
- `puffbuddies/web/puffbuddies-logo.webp`
- `puffbuddies/web/runtime-config.json`
- `puffbuddies/web/scripts/build.mjs`
- `puffbuddies/web/scripts/check.mjs`
- `puffbuddies/web/state.js`
- `puffbuddies/web/styles.css`
- `puffbuddies/web/test/web.test.js`

## Executable and interface classification

- API: `api/hardening.py` declares routes and injected session, gateway, replay, rate-limit and audit interfaces; `api/wsgi.py` creates an injected WSGI application. No standalone composition root or deployment manifest is present within this subtree. PB-R04 must reconcile any shared runtime before implementing missing bindings.
- Domain: pure application-owned identity/eligibility, profiles, discovery, matching, safety, verification, entitlements, integration intentions and state lifecycle. Preserve established semantics. Actual provider composition not proven.
- Persistence: logical schema, migrations, recovery and revocation modules; `storage/memory.py` explicitly non-durable. No physical database adapter in subtree.
- Integration: `integrations/ecosystem.py` defines 13 capability-limited dependencies (Wallet, Identity, Names, Messenger, Notifications, Pay, ProtocolRegistry, AppStore, Analytics, Indexer, Explorer, Search, Verify). Canonical dependency authority is not live wiring. PB-R02/R03 reconcile shared interfaces and actual adapters.
- Web: Node >=22 package, static build, `app.js`, `api-client.js`, state, HTML/CSS and retained tests; runtime is explicitly repository-only. Manual session entry. Basic cards and forms, not complete consumer journeys.
- Mobile: shared JavaScript policy and state/API/screen modules; SwiftUI placeholder destinations and Android static labels. Build script creates a hash manifest, not a native binary. Native SDK/device/signing not proven.
- Tests: 44 Python test modules plus web/mobile Node tests; historical coverage retained; no new execution in PB-R01.
- No dedicated contract introduced by PB-13/16; preserve private relationship and membership authority; reconcile actual contract dependencies in PB-R02.

## Original milestone reconciliation

Historical completion is retained, not reinterpreted as current deployability. Source and evidence references: [original roadmap](PUFFBUDDIES-ROADMAP.md), [PB-15](PB-15-QUALIFICATION.md), [PB-16](PB-16-QUALIFICATION.md), [live roadmap](PUFFBUDDIES-TESTNET-ROADMAP.md).

| Phase | Historical scope | Current disposition |
| --- | --- | --- |
| PB-0 | Canonical foundation | Recorded COMPLETE; architecture retained |
| PB-1 | Domain and private persistence | Recorded COMPLETE; domain retained; durable adapter outstanding |
| PB-2 | Identity and eligibility | Recorded COMPLETE; eligibility policy retained; live composition outstanding |
| PB-3 | Profiles | Recorded COMPLETE; domain retained; UX/media outstanding |
| PB-4 | Discovery | Recorded COMPLETE; domain retained; operational UX outstanding |
| PB-5 | Likes and matching | Recorded COMPLETE; domain retained; two-account path outstanding |
| PB-6 | Messenger | Recorded COMPLETE; intent/authorization retained; delivery outstanding |
| PB-7 | Notifications | Recorded COMPLETE; integration boundary retained; actual delivery outstanding |
| PB-8 | Safety and moderation | Recorded COMPLETE; domain retained; contextual and operator flows outstanding |
| PB-9 | Verification and reputation | Recorded COMPLETE; bounded indicators retained; operational integration outstanding |
| PB-10 | Payments and entitlements | Recorded COMPLETE; entitlement semantics retained; approved settlement interaction outstanding |
| PB-11 | Web client | Recorded COMPLETE; changed web assets/build; functional UX outstanding |
| PB-12 | Mobile clients | Recorded COMPLETE; source manifest and shells retained; native apps outstanding |
| PB-13 | Cross-app integration | Recorded COMPLETE; capability definitions retained; provider reconciliation outstanding |
| PB-14 | API hardening | Recorded COMPLETE; transport retained; executable composition outstanding |
| PB-15 | Accumulated qualification | Recorded COMPLETE; historical Level 2 only |
| PB-16 | Security/privacy audit | Recorded COMPLETE; historical audit only |

## Historical evidence and merged source

- PB-15 Level 2 record: SHA `99eb4dc392d35c6eff6cf16e6b438a88e7d09010`, run 37554143011/job 112576325517. PR #552 not individually merged; do not infer that its changes were absent from main solely from this state.
- PB-16 record: SHA `1f7cb6e93cf9338af748fc27e94ae485a183e9ce`, run 37557088934/job 112585695138; PR [#554](https://github.com/abvhiael/420-integrated-v0.1/pull/554) merged 2026-10-07 at `ff4440bfd7b69c0712ee3dd7c4b417cb049ae76d`. Seven source directory tree hashes match historical PB-16 exactly. Web tree changed: index.html, styles.css, scripts tree, added favicon and logo; app.js, API client, state, runtime config, package and test tree unchanged. Historical web build evidence cannot certify changed presentation/build. Shared dependency drift not inferred from matching app trees.
- Both historical job API requests returned HTTP 404; retain committed records as historical evidence, not independently verified live job results. No new CI or tests launched by this baseline. PB-R19 owns current integrated qualification; PB-R20 reconciles centrally owned applicable Level-3 evidence. Historical PB-16 security correction retained by matching API tree; no current security certification asserted.

## User-facing inventory

| Canonical MVP | Current web surface | Operational acceptance owner |
| --- | --- | --- |
| PB-MVP-001 Eligibility entry | Token input/check buttons; no normal sign-in journey | PB-R06/R14 |
| PB-MVP-002 Profile creation/edit | Form and save/load; load does not populate editor; preferences incomplete | PB-R07/R14 |
| PB-MVP-003 Media | Upload handoff; no complete photo management/private store proven | PB-R07 |
| PB-MVP-004 Discovery | Refresh/basic name and summary cards; practical filters missing from reviewed UI | PB-R08/R14 |
| PB-MVP-005 Like/pass | Buttons and API calls | PB-R09 |
| PB-MVP-006 Mutual matching | Refresh current matches; real two-user flow not proven | PB-R09 |
| PB-MVP-007 Messaging | Handoff to Messenger; real conversation not proven | PB-R10 |
| PB-MVP-008 Notifications | Refresh/list; delivery/preferences not proven | PB-R11 |
| PB-MVP-009 Unmatch | Match button and safety form | PB-R09/R12 |
| PB-MVP-010 Block | Manual profile ID form | PB-R12/R14 |
| PB-MVP-011 Report | Manual profile ID and note form; operator workflow not proven | PB-R12/R14 |
| PB-MVP-012 Account/profile controls | Visibility and session controls; incomplete ordinary settings journey | PB-R06/R14 |
| PB-MVP-013 Deactivate/reactivate | Lifecycle form | PB-R12 |
| PB-MVP-014 Delete | Request/status form; durable deletion not proven | PB-R05/R12 |
| PB-MVP-015 Baseline safety and messaging | Canonical free/non-premium constraint; verify operationally | PB-R09/R10/R12/R13 |
| PB-9 Verification | Indicator refresh | PB-R12 |
| PB-10 Premium | Feature availability refresh; checkout not proven | PB-R13 |
| PB-12 Android/iOS | Static labels/placeholder destinations; shared logic exists | PB-R15/R16 |

## Preflight and qualification limits

ResourceProtocol Audit and Resource 8A8 trigger paths inspected: these documentation paths do not match. PB-0/PB-16 and Docs workflows have broad documentation filters; do not trigger runtime qualification for this baseline-only change. Integrated qualification is dispatch-only. Main branch API reported unprotected; listed ruleset disabled; branch-protection details inaccessible (403). Use a documentation-only commit with CI skip directive, no test/workflow/config changes; any enforced required gate remains authoritative. Verify stored documents and diff; do not claim a runtime pass. No provider credentials, spend, or live deployment requested.

## Baseline documentation qualification receipt

Candidate `43ca8300f1bb09f744c9cf7a564bc6f6b31fbfc2`, PR [#1964](https://github.com/abvhiael/420-integrated-v0.1/pull/1964). Independent GitHub readback verified 119 source paths, seven PB-R01 acceptance entries, fifteen deficiencies, twenty roadmap entries, twenty acceptance entries and both canonical handoff references. Compare confirmed exactly five documentation files; no executable, test, workflow or configuration changes. Push and PR workflow-run queries returned no runs and combined commit status returned no statuses. Documentation integrity checks PASS; runtime suites not applicable to this documentation-only change. This receipt does not certify runtime qualification. Closure is effective upon independently verified integration of PR #1964 into main; subsequent PB-R02 owns contract and protocol reconciliation.
