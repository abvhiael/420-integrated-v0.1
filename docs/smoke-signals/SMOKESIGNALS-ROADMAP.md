# SmokeSignals implementation roadmap

Standalone post-Genesis microblogging application; no Genesis changes. Proposed domain smokesignals.420integrated.org, unapproved. Wallet-free ordinary participation; native 420 rewards via shared Rewards and Cannaseur. SS-01 through SS-18 repository readiness; SS-19/20 external deployment gates only. Each phase requires substantive implementation, focused qualification, exact-head evidence, independent permanent archival and authorized merge/formal closure. No scope expansion or redundant CI. Preserve existing protections. See architecture and economics.

## SS-01 — Foundation and artwork

Artwork manifest, allowlist, design components, namespace, CI and authority boundaries.

Exit: implemented and qualified; acceptance reconciled and original evidence permanently retained and verified. **Status: CLOSED upon authorized merge (SS-01 repository scope, 2026-12-21).** Qualified implementation `1fb523dc1a97a241cb639c29fa799492c4f50c13`; [verified evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/10ae84fc196aa27c95ceaf2056db2e8f33de5920/qualification/1fb523dc1a97a241cb639c29fa799492c4f50c13). SS-02 remains the full responsive application interface phase.

## SS-02 — Responsive application interface

Responsive desktop, tablet, mobile, routes, accessibility, states and Chromium qualification.

Exit: implemented and qualified; acceptance reconciled and original evidence permanently retained and verified. **Status: CLOSED upon authorized merge (SS-02 repository scope, 2026-12-21).** Qualified implementation `51c2c373c8c9b7303fe22ab6e229b699ee6ae5bc`; [verified evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/26c6129c9472b3c299c951cf8a390194aa4698c9/qualification/51c2c373c8c9b7303fe22ab6e229b699ee6ae5bc). SS-03 remains the 420ID authentication and profiles phase.

## SS-03 — 420ID authentication and profiles

Actual 420ID, email/passkey, session revocation, guest visibility, unique handles, avatars, optional wallet binding and lifecycle.

Exit: implemented and qualified; acceptance reconciled and original evidence permanently retained and independently verified. **Status: CLOSED upon authorized merge (SS-03 repository scope, 2026-12-21).** Qualified implementation `cd6c99d37ddaded53cad11ab26a3ae0d032d9649`; [original backend evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/1b67046ee1ec9d8f74949adee7b5a0f592a7f7b5/qualification/95a4fb63ebbc5105fd0587e54caabfa3d50bc7fc); [final SSO/browser evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/1285fb48ca4a98347390fa8e34ea09a096a71041/qualification/cd6c99d37ddaded53cad11ab26a3ae0d032d9649). SS-04 is the next phase.

## SS-04 — Signal publishing and content management

Text (proposed 2,000 characters), threads, replies, drafts, edit/delete, scheduling, audience, stable URLs, server timestamps, PostgreSQL, replay and journals.

Exit: implemented and qualified; acceptance reconciled and original evidence permanently retained and verified. **Status: CLOSED upon authorized merge (SS-04 repository scope, 2026-12-21).** Qualified implementation `5da920b000f1f0100f5001830015d8d446dcedfc`; [verified evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/9b0a3e9b4fa223f5467a15493bd77819aad47244/qualification/5da920b000f1f0100f5001830015d8d446dcedfc). SS-05 is next.

## SS-05 — Social graph and engagement

Follows, requests, likes, reposts, quotes, bookmarks, pins, blocks, mute, counters and concurrency.

Exit: implemented and qualified; acceptance reconciled and original evidence permanently retained and independently verified. **Status: CLOSED upon authorized merge (SS-05 repository scope, 2026-12-21).** Qualified implementation `1b11e03a931fd64193c9d6185160039c24594d67`; [verified evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/bdd03d44b1ba86e2a2a726cc107326f6e94b2e93/qualification/1b11e03a931fd64193c9d6185160039c24594d67). SS-06 is next.

## SS-06 — Feed engine, discovery and trending

Latest, Following, Discover, profile/topic feeds, search, trending, recommendations, pagination, real-time, visibility and abuse controls.

Exit: implemented and qualified; acceptance reconciled and original evidence permanently retained and independently verified. **Status: CLOSED upon authorized merge (SS-06 repository scope, 2026-12-21).** Qualified implementation `9c6c727678c66a991f65ce89415b8fae67842554`; [verified evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/8160e360f7d3b6919e7e0e35831eb076ef9079db/qualification/9c6c727678c66a991f65ce89415b8fae67842554). SS-07 is next.

## SS-07 — Media, polls and long-form publishing

420Media, images/GIF/video, articles, polls, alt text, sensitive media, upload recovery, validation, privacy and deletion. User-authorized limit: 420 Unicode code points per smoke; retain existing published content.

Exit: implement and qualify the listed scope, reconcile the acceptance register and retain evidence. **Status: CLOSED upon authorized merge (pre-testnet repository scope, 2026-12-22).**  restricted-acceptance implementation, 19 historical backend passes and full six-viewport Chromium qualification complete; [verified browser evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/20798ea2cbd31576beba0f90ab5c1ccf03ce20ec/qualification/144f5d91f12a638191c9bc755496e2f4a6c86a3d/browser-evidence). Canonical provider and Media adapter partial qualification recovered; supplemental evidence archived and independently verified ([archive](https://github.com/abvhiael/420-integrated-v0.1/tree/45451fead5fb2f1a28088dea0f197405ec50291d/qualification/9c16f7a23e73693ff0c5b3a39218d29c27449991/canonical-adapter-evidence)); scoped actor binding, verified canonical retrieval and retirement adapter implemented and focused qualification archived ([evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/8ce704808698b3b703700921a4437e394a69e1b8/qualification/d56a9aa03933292912ab785d8aa1494a77c0cc20/canonical-lifecycle-evidence)); durable authenticated canonical HTTP video lifecycle and positive local end-to-end acceptance PASS ([verified archive](https://github.com/abvhiael/420-integrated-v0.1/tree/da3bdb5591780f5398caf2c124f9c28423e63bee/qualification/fcc6ac5029673abf76e9c151e6110a79f59bb638/canonical-http-evidence)); the three external operational gates are explicitly transferred by owner authorization to SS-19 in the [testnet roadmap](SMOKESIGNALS-TESTNET-ROADMAP.md#ss-19--deferred-ss-07-operational-media-acceptance). Live lifecycle acceptance is required there, not waived. No deployment or canonical financial activation. See SS-07 acceptance register for exact source and evidence. SS-08 is next.

## SS-08 — Messaging and notifications

420Messenger encrypted transport/device lifecycle/receipts; 420Notifications preferences, delivery, dedup, deep links and privacy.

Exit: implemented and locally qualified; original evidence permanently archived and independently verified; acceptance reconciled. **Status: CLOSED upon authorized merge (pre-testnet repository scope, 2026-12-22).** [Final Messenger evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/2f9d9664849753ed44d31bcaadebb2f46f63d1ab/qualification/e71ee5932c1562abeb5f8f28b4a2711c090a1047/final-messenger-evidence); [notification source](https://github.com/abvhiael/420-integrated-v0.1/tree/5fa45489d6ceaeb7b8407f53e27b7581e268f977/qualification/e0214701fcac623399c218a4ab39476f229dbe65/notification-source-evidence); [notification delivery](https://github.com/abvhiael/420-integrated-v0.1/tree/8092e48f558407f707b6491c734ad488dce20cf9/qualification/a5a3f9cd5ce38160fd940d9a06d9550a4ce7ee56/notification-delivery-evidence); [Messenger checkpoint](https://github.com/abvhiael/420-integrated-v0.1/tree/55a38510156299a95499e10e0eeb224e5c502e05/qualification/8d4a8db711cf0e4ed75b849d4b34e8b335382a13/messenger-partial-evidence); [publication allowlist verification](https://github.com/abvhiael/420-integrated-v0.1/tree/1725ada182cc0a5cd7ea890571ee37c1b79774d4/qualification/4ffa2040e073b6462e5a216cb54fdbb2ad60235e/publication-allowlist-verification). SS-19 retains mandatory operational credentials, provider activation and live service acceptance. See acceptance register and SS-08-COMMUNICATIONS.md. SS-09 is next.

## SS-09 — Attention Economy and reward architecture

Audit BG-18 and Attention contracts; define app/type registration, eligibility, scorers, caps, funding, fees, consent, uniqueness and economic invariants.

**Status: CLOSED upon authorized merge (pre-testnet economic specification, 2026-12-22).** All 17 specification requirements defined; 18 economic invariants catalogued; 60/60 reference-policy cases passed, independently re-executed from immutable committed source; 44 audit source pins verified; 11 archive records independently read back. [Economic specification](SMOKESIGNALS-ECONOMICS.md), [permanent evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/6976078d6a0f67b9bc1dbea7dd7e955c360cd783/qualification/5a0398a0306f37683cea97d3b17b03aeb5d17e4b/ss09-economic-specification-evidence), implementation `5a0398a0306f37683cea97d3b17b03aeb5d17e4b`. Numerical testnet reference amounts and proposed production ceilings remain inactive and do not authorize registration, funding, reward accrual or settlement. Owner/governance approval of actual economic values and operational funding remains a financial activation prerequisite, not a claim of current approval. SS-10 implements creator authority and global duplicate prevention; SS-11 implements sponsored-attention verification. No contract, Genesis or live financial changes.

## SS-10 — Creator rewards implementation

App-specific verifier/adapter, canonical beneficiaries, approved scoring, funded campaigns, accrual/claims/notifications, replay, caps and isolation.

Exit: implement and qualify the listed scope, reconcile the acceptance register and retain evidence. **Status: CLOSED upon authorized merge (pre-testnet repository scope, 2026-12-22).** 53/53 initial canonical cases, 6/6 targeted correction cases, initial application integration and final corrected actual EVM projection/notification integration passed. Original artifacts archived and independently verified. See [SS-10 creator rewards implementation](SS-10-CREATOR-REWARDS.md). No financial activation; operational dependencies remain mandatory SS-19 gates.

## SS-11 — Cannaseur advertising and sponsored signals

Opt-in sponsored signals, disclosures, consent, eligible audience, static creative integrity, bound verifier, proof, funded claim, privacy, frequency and refunds.

Exit: implement and qualify the listed scope, reconcile the acceptance register and retain evidence. **Status: CLOSED upon authorized merge (pre-testnet repository scope, 2026-12-22).** Initial canonical 3/3, application 2/2, Wallet 3/3 and affected least-privilege/build passed. Final actual authenticated canonical settlement passed and published Chromium passed 2/2 viewports. [Permanent final evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/9d066e5d254a88bdf2759a169b20215039b64648/qualification/2815dc0a7fb204c665277f503d579aa03d05a5a6/ss11-final-evidence) independently verified (two original ZIPs, eight member checksums, 11 archive files). See [SS-11 runbook](SS-11-SPONSORED-ATTENTION.md). No financial activation.

## SS-12 — Creator Studio and commercial monetization

Creator dashboards, privacy-safe analytics, scheduling, 420Pay tips/subscriptions/premium content, cancellations, refunds and access controls.

Exit: implement and qualify the listed scope, reconcile the acceptance register and retain evidence. **Status: CLOSED upon authorized merge (2026-12-22).** All 17 repository acceptance requirements reconciled; five focused qualification jobs passed including actual canonical sponsored campaign invitation; evidence permanently archived and independently verified. See [SS-12 acceptance register](SMOKESIGNALS-ACCEPTANCE-REGISTER.md#ss-12--closed-upon-authorized-merge-creator-studio-and-commercial-monetization-2026-12-22) and [evidence manifest](ss12-evidence/manifest.json). Live commercial activation remains subject to SS-19/SS-20. No deployment or spending authorized. Next: SS-13.

## SS-13 — Communities and ecosystem social integration

Public/restricted communities, membership, scoped moderation, events and authorized ecosystem shares without duplicate rewards.

**Status: CLOSED upon authorized merge (2026-12-22).** Three focused qualification workflows passed, original evidence retained and independently verified. Actual source handlers and direct authenticated BongGoggles achievement sharing qualified with disposable infrastructure. See [acceptance register](SMOKESIGNALS-ACCEPTANCE-REGISTER.md#ss-13--closed-upon-authorized-merge-communities-and-ecosystem-social-integration-2026-12-22), [runbook](SS-13-COMMUNITIES.md), and [final archive](https://github.com/abvhiael/420-integrated-v0.1/tree/dd522aa2e67b3cc0b2de4a9b453affcaa3d19a5d/qualification/2458c7517eff6b2d147f5b7d11bab089b463b4c5/ss13-direct-achievement). Existing SS-15/SS-19/SS-20 operational binding and launch gates remain; no live activation claimed. Next: SS-14.

## SS-14 — Moderation, trust, safety and privacy

Reports, cases, appeals, emergency hides, spam, harassment, age/advertising policies, retention, audit, privacy and separation of duties.

Exit: implement and qualify the listed scope, reconcile the acceptance register and retain evidence. **Status: CLOSED — merged into `main`; repository implementation and focused qualification complete; all eight original artifacts independently verified and retained; acceptance register reconciled.** Operational activation remains subject to SS-19/SS-20, including independently approved identity/Trust/Reputation source bindings, verified adult-assertion issuer, jurisdiction-specific advertising approval, moderator assignments and production telemetry. See [moderation policy](SS-14-MODERATION.md).

## SS-15 — Ecosystem integrations and 420AppStore

**Status: CLOSED upon authorized merge (2026-12-22 America/Regina).** Repository-level integration and focused qualification complete. Five earlier passing jobs retained; registration and projection isolation passed; corrected executable build passed. Seven original artifacts and the retained projection job log independently verified. See [acceptance register](SMOKESIGNALS-ACCEPTANCE-REGISTER.md), [runbook](SS-15-ECOSYSTEM.md) and [evidence archive](https://github.com/abvhiael/420-integrated-v0.1/commit/f35dfd6392fad19c4849e6bdebfba727010c7453). Live governance, service bindings, catalogue publication and activation remain mandatory SS-19/SS-20 gates. Next: SS-16.

## SS-16 — Android and iOS applications

Native packaging, secure sessions, media permissions, sharing, deep links, push, recovery, Android emulator and iOS simulator.

Implementation and release preparation: [SS-16 native mobile runbook](SS-16-NATIVE-MOBILE.md). Exit: qualify the listed scope, reconcile the acceptance register and retain evidence. Status: **CLOSED on authorized merge (2026-12-23 America/Regina) — Android and iOS native compilation, unsigned packaging, emulator/simulator, backend integration, web recovery/publication and dedicated Notifications regression passed. Five original artifacts, two decoded job logs and 22 internal checksums permanently retained and independently verified.** Final iOS [51376308663](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51376308663) PASS; [permanent verified evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/c66905af3a2e4f40b5fdc436b329310026e98c4e/qualification/ss16-native-mobile). Main reconciled without disturbing unrelated changes. No live deployment or provider activation. Operational signing, physical-device, provider delivery and distribution gates remain SS-19/SS-20. Next: SS-17.

## SS-17 — Security, economic integrity and adversarial qualification

Auth, injections, concurrency, replay, economic invariants, anti-farming, consent, isolation, vulnerabilities and fail-closed behavior.

Exit: implement and qualify the listed scope, reconcile the acceptance register and retain evidence. **Status: CLOSED on authorized merge (2026-12-23) — all selected repository security and economic qualification passed; eight original ZIPs and 32 internal checksums permanently retained and independently verified.** [permanent verified archive](https://github.com/abvhiael/420-integrated-v0.1/tree/63e05ef6e6075d09b6452aa9f13cd4e4eb660cd1/qualification/ss17-security). See [security runbook](SS-17-SECURITY.md) and [acceptance register](SMOKESIGNALS-ACCEPTANCE-REGISTER.md).

## SS-18 — Performance, persistence and pre-testnet closeout

Bounded performance, persistence, migrations, backup/restore, restart, browser acceptance, packaging/rollback, archive, reconcile and freeze.

**Status: CLOSED on authorized merge (2026-12-23) — all repository qualification, final evidence verification and immutable pre-testnet release freeze complete.** Recovery-only run [51411962688](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51411962688) PASS: actual cold restart, backup/restore fingerprint, interrupted publication, media resume, notification journal/delivery and rebuilt indexes. Final package rehearsal [51412947603](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51412947603) PASS: verified TLS, interrupted migration rollback, additive upgrade, four real service processes, rollback, forward recovery, durable publication and graceful candidate shutdown. Original exact packages retained, not rebuilt. Archive-only [51419287874](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51419287874) PASS: ten original ZIPs and 77 member SHA-256 checksums, both nested release packages and all declared files, independent remote Git byte readback. [permanent verified evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/24d8b7899246c09e455cfac08eb9563230f0be1d/qualification/ss18-pretestnet). [frozen release record](SS-18-RELEASE-FREEZE.json). SS-19/20 operational requirements remain mandatory.

## SS-19 — Testnet deployment and operational qualification

Actual deployed testnet DB/backend/frontend, registry/contract/service identity, authenticated flows, funded testnet rewards, Pay, reorg and evidence.

Exit: implement and qualify the listed scope, reconcile the acceptance register and retain evidence. Status: pending.

## SS-20 — Post-Genesis production launch

Post-Genesis approved production deployment, registration, legal/privacy/advertising gates, funded activation, native releases, monitoring/rollback and evidence.

Exit: implement and qualify the listed scope, reconcile the acceptance register and retain evidence. Status: pending.
