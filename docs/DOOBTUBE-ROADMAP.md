# DoobTube — stable remediation roadmap

Status: **AUDIT BASELINE**
Date: 2026-10-06

This roadmap is dependency-ordered and must not be renumbered after adoption. Repository truth and later explicit architecture decisions override assumptions. DoobTube must not silently inherit or rename 420Media behavior.

## DOOBTUBE-0 — Canonical identity and architecture decision

Freeze the application identity **DoobTube** and adopt the canonical relationship to 420Media.

Required decisions:
- whether DoobTube is a consumer/front end of 420Media, a composition layer, an independent service, or an explicit replacement;
- whether it receives a new Registry/service identity;
- whether any Genesis consumer-service or frozen application-catalog change is required;
- whether any contracts are DoobTube-owned or all authority is delegated to existing protocols;
- authority, trust, data, privacy, moderation and custody boundaries.

**Status: COMPLETE (Level 1).** Canonical architecture: `docs/DOOBTUBE-ARCHITECTURE.md`. DoobTube is a replaceable user-facing application/client over `420/service/media/v1`; no second Media authority, Genesis catalog entry, consumer-service entry, frozen/reserved address or DoobTube-owned contract is created by this step.

**Exit:** adopted architecture document with no unresolved contradiction against 420Media, Genesis application decisions or consumer-service policy.

## DOOBTUBE-1 — Product scope and canonical user workflows

Define stable v1 requirements for:
- account/wallet and optional Identity behavior;
- channel/profile model if applicable;
- upload/publish/library/playback;
- feeds/discovery/search;
- livestreaming if in scope;
- subscriptions/following if in scope;
- comments/reactions/sharing if in scope;
- monetization if in scope;
- rights/provenance;
- privacy/visibility;
- reporting/moderation/appeals;
- deletion/retention/export;
- accessibility and responsive UX.

**Status: COMPLETE (Level 1).** Canonical V1 product definition: `docs/DOOBTUBE-PRODUCT-SCOPE.md`. The scope freezes anonymous public viewing, Wallet-gated creator/controller actions, optional Identity, creator/channel presentation without new authority, upload/library/playback, public discovery/Search, basic livestreaming, creator-update subscriptions, sharing, Rights/provenance, PRIVATE/UNLISTED/PUBLIC visibility, report/moderation/appeal, deletion/retention/export, and accessibility/responsive requirements. Comments/reactions and viewer monetization are explicit V1 non-goals.

**Exit:** requirement IDs, non-goals, state machines and acceptance criteria are frozen.

## DOOBTUBE-2 — Dependency and trust-boundary freeze

Map every required dependency to canonical 420Integrated interfaces, services, Registry identities and failure semantics.

Potential dependency categories include Registry, Wallet, Identity, Names, Rights, Storage, Search, Notifications, Pay, native 420/Token, Compute, Analytics, Verify, Arbitration, Governance, Treasury, Bridge, AI, Oracle Interface Layer and Indexer/Explorer.

Do not adopt a dependency merely because it exists elsewhere.

**Status: COMPLETE (Level 1).** Canonical dependency/trust definition: `docs/DOOBTUBE-DEPENDENCIES-TRUST.md`. Direct V1 dependencies are ProtocolRegistry, Wallet/SmartAccount authority, 420Media, optional 420Identity, 420Rights, 420Storage/Resource, 420Search and 420Notifications. 420Pay and Compute Market remain transitive through 420Media; unrelated ecosystem services are explicitly not adopted.

**Exit:** dependency graph, authority matrix, threat model and failure/degraded-mode model are committed.

## DOOBTUBE-3 — Data, storage, media-processing and lifecycle architecture

Define canonical objects and ownership for:
- media asset identity;
- upload preparation and canonical storage references;
- integrity/provenance;
- transcodes/thumbnails/posters/previews;
- playback manifests;
- lifecycle/delete/privacy;
- stream/session identity;
- processing jobs;
- rebuildable indexes/projections;
- persistence and recovery.

Explicitly decide whether existing 420Media/420Storage/420Compute surfaces are reused.

**Status: COMPLETE (Level 1).** Canonical data/lifecycle definition: `docs/DOOBTUBE-DATA-LIFECYCLE.md`. DoobTube reuses the qualified 420Media/420Storage/420 Compute Market lifecycle and freezes MediaAsset/Stream/Subscription ownership, complete Storage object identity, derivative/output semantics, playback locator authority, visibility/delete behavior, livestream recovery, rebuildable projection behavior, persistence classes, logical schemas, idempotency and recovery rules.

**Exit:** schemas, lifecycle/state machines and idempotency/recovery rules are frozen.

## DOOBTUBE-4 — Contracts and protocol adapters

Implement only the contracts/adapters proven necessary by DOOBTUBE-0 through -3.

Required where applicable:
- interfaces;
- access control/roles;
- initialization/deployment graph;
- signatures/domain separation/nonces/replay protection;
- accounting/settlement/refunds;
- pausing/emergency controls;
- Registry integration;
- events/errors;
- adversarial/fuzz/invariant/property tests.

**Status: COMPLETE (Level 1).** Canonical contract/adapter definition: `docs/DOOBTUBE-CONTRACTS-ADAPTERS.md`. DOOBTUBE-0 through -3 prove that V1 requires no DoobTube-owned Solidity contract, service ID, frozen address, deployment graph, custody or settlement authority. DOOBTUBE-4 therefore implements a contract-free executable adapter policy in `doobtube/integrations/ecosystem.py` with negative/boundary tests covering Registry, Media compatibility, Storage readiness, Search privacy/authority, Notifications consent/authority, direct Pay/Compute bypass and canonical-authority substitution.

**Exit:** exact contract scope compiles and passes app-specific qualification. If no DoobTube-owned contracts are required, document that decision and qualify the external protocol bindings instead.

## DOOBTUBE-5 — Backend/API/indexing/service control plane

Implement the canonical runtime:
- versioned API;
- authentication/authorization;
- idempotency;
- pagination/timestamps/stable errors;
- persistence/migrations;
- bounded retries;
- replay-safe jobs;
- reorg/finality handling;
- recovery/rebuild;
- secrets boundary;
- observability;
- health/readiness.

**Status: COMPLETE (Level 1).** Canonical backend/control-plane definition: `docs/DOOBTUBE-BACKEND-CONTROL-PLANE.md`. V1 now has a stdlib-only versioned `/v1` backend with Wallet/chain/capability admission, durable SQLite schema/migration, replay-safe idempotency, opaque pagination/RFC3339 timestamps/stable errors, bounded durable jobs, public-only reorg/finality-aware feed projection and deterministic rebuild, raw-secret rejection, protected metrics, and dependency-aware health/readiness.

**Exit:** clean build and requirement-mapped service/integration tests pass.

## DOOBTUBE-6 — Media processing, delivery and livestream integration

Implement upload, processing, verified playback delivery and livestreaming only where included in canonical scope.

Qualify:
- malformed/malicious media;
- parser/codec/process isolation;
- resource exhaustion;
- SSRF/egress boundaries;
- session/key leakage;
- operator/provider compromise;
- interrupted processing/retry;
- stale/invalid manifests;
- recovery after service restart.

**Status: COMPLETE (Level 1).** Canonical media integration definition: `docs/DOOBTUBE-MEDIA-INTEGRATION.md`. Upload admission is scanner-gated and resource-bounded; transport/playback/livestream egress is DNS-aware and fail-closed; manifest and playback revisions are exact; processing uses static bounded profiles with provider/result verification; schema v2 persists only opaque livestream recovery state; restart recovery revalidates canonical controller authority and bounded reconnects.

**Exit:** processing/delivery workflows satisfy DOOBTUBE-3 invariants with adversarial tests.

## DOOBTUBE-7 — User-facing web application

Implement the production-intended web client:
- canonical routes/workflows;
- Wallet connection and network validation;
- loading/empty/error/transaction states;
- retry/recovery;
- safe media rendering;
- accessibility basics;
- responsive behavior;
- DoobTube branding/assets;
- fail-closed environment configuration;
- no private-key custody.

**Status: COMPLETE (Level 1).** Canonical web definition: `docs/DOOBTUBE-WEB-APPLICATION.md`. The dependency-free static V1 client implements all frozen user surfaces, anonymous public browsing, Wallet/network mutation gating, explicit loading/empty/error/pending states, safe playback/upload handling, upload/live retry/revalidation, creator subscriptions, report/appeal, honest delete/export unavailability, accessibility/responsive behavior, DoobTube branding, fail-closed secret-free runtime configuration and deterministic static build/browser fixtures.

**Exit:** static build, frontend tests and browser-level integration against qualified service fixtures pass.

## DOOBTUBE-8 — Ecosystem integration milestone

Exercise all adopted cross-app dependencies together using exact interfaces and schemas.

Qualify:
- Registry discovery;
- Wallet/Identity authorization;
- Rights/provenance;
- Storage;
- Search/indexing;
- Notifications;
- Pay/settlement;
- Compute/media processing;
- moderation/arbitration where adopted;
- Analytics/Verify/Explorer visibility where adopted.

**Status: COMPLETE (Level 2).** Canonical milestone definition: `docs/DOOBTUBE-ECOSYSTEM-INTEGRATION.md`. A dedicated retained app-integration harness and CI workflow revalidate the accumulated Registry, Wallet/Smart Accounts, optional Identity, Media, Rights, Storage, Search, Notifications, Media-transitive Pay/Compute, app-scoped moderation, and explicit non-adoption of Arbitration/Analytics/Verify/Explorer together on one exact SHA.

**Exit:** Level 2 app-integration qualification on one exact implementation SHA.

## DOOBTUBE-9 — Security, abuse and moderation qualification

Perform application-specific threat review covering:
- broken access control;
- privilege escalation;
- signature/authorization replay;
- nonce/domain mistakes;
- reentrancy/external-call risk where applicable;
- accounting/custody/refund errors;
- front-running/MEV where applicable;
- stale/oracle/bridge risk where applicable;
- content-rights abuse;
- moderation abuse;
- spam/Sybil behavior;
- malicious uploads;
- rate/resource exhaustion;
- webhook replay;
- operator compromise;
- secrets/logging/privacy leakage.

**Status: COMPLETE (Level 1).** Canonical security definition: `docs/DOOBTUBE-SECURITY-ABUSE-MODERATION.md`. App-owned hardening now includes actor/operation abuse bounds, replay-safe limiter semantics, durable error redaction and secret-field checks; the step also retains Media session/moderation/webhook/scanner/rate protections, explicitly dispositions every original threat class, and records contract/custody/MEV/oracle/bridge classes as repository-grounded N/A rather than silently untested.

**Exit:** unresolved vulnerabilities are closed or explicitly accepted by the appropriate authority with rationale.

## DOOBTUBE-10 — Documentation, deployment and operator closeout

Complete:
- root/app README;
- architecture/component map;
- contract/interface/API/event/state-machine docs;
- roles/permissions;
- Registry identities;
- config/env reference;
- build/test/deploy instructions;
- migrations/upgrades;
- troubleshooting;
- user/developer/operator guides;
- security assumptions/threat model;
- known limitations;
- rollback/recovery;
- monitoring/SLOs;
- release manifest.

**Status: COMPLETE (Level 1).** Canonical documentation/operator definition: `doobtube/README.md`, `docs/DOOBTUBE-REFERENCE.md`, `docs/DOOBTUBE-USER-GUIDE.md`, `docs/DOOBTUBE-DEVELOPER-GUIDE.md`, and `docs/DOOBTUBE-OPERATOR-GUIDE.md`. DOOBTUBE-10 adds a loopback-only reproducible non-production launcher, explicit deployment profile, release manifest, migration/rollback/recovery guidance, monitoring/SLO targets, troubleshooting, role/Registry/API/state references, and clean build/test/deploy instructions without claiming testnet or production readiness.

**Exit:** a new developer/operator can reproduce build, tests and a non-production deployment from clean inputs.

## DOOBTUBE-11 — Repository Level 3 exact-head closeout

Reconcile against current `main`, remove stale/duplicate/orphaned artifacts and run all owning qualification workflows on the exact final SHA.

Evidence must include:
- exact SHA;
- clean build;
- unit/integration/adversarial tests;
- contract qualification if applicable;
- frontend/backend builds;
- static/security analysis;
- documentation verifier;
- no required uncommitted changes;
- divergence/PR state.

**Status: COMPLETE (Level 3).** Exact reconciled implementation SHA `c71bc027d284fc9bbb7a68f2ac0e068aecd10cd7` passed every required Level 3 owner: DoobTube baseline, DoobTube Level 2, Solidity Contracts, Genesis Address Authority, 420 Integrated Qualification, 420Docs Qualification, and 420 Genesis Contract Hardening. The branch was 0 commits behind qualification-base `main` (`c8e8b58d818611276f7a9bb2b8d2241004450d97`) and PR #553 was open, mergeable, and unmerged. Durable evidence: `docs/audit/DOOBTUBE-PHASE-CLOSEOUT.md`.

**Exit:** SATISFIED for repository scope. Code/build/test/documentation/integration/security are complete for the repository phase only; public-testnet and production/Genesis readiness remain DOOBTUBE-12/13.

## DOOBTUBE-12 — Production-equivalent public-testnet qualification

**Status: TRANSFERRED TO `docs/ROADMAP.md` TESTNET HANDOFF / BLOCKED ON LIVE TESTNET.**

Blocked until a deployable repository-qualified release and approved public testnet exist.

Retain evidence for:
- chain/network identity;
- exact deployed code/services;
- Registry records;
- TLS/health/readiness;
- real dependencies;
- end-to-end upload/playback/streaming/user workflows;
- restart/reorg/recovery;
- abuse/rate/resource controls;
- monitoring/backups/rollback;
- exact repository/deployment lineage.

**Exit:** TESTNET READY = YES on one exact release lineage.

## DOOBTUBE-13 — Genesis / production release

**Status: TRANSFERRED TO `docs/ROADMAP.md` TESTNET/RELEASE HANDOFF / BLOCKED ON DOOBTUBE-12.**

Resolve final Genesis catalog/service disposition and production deployment.

Require:
- exact production endpoints/config;
- Registry publication;
- deployer/admin handoff;
- secrets/key custody;
- SLO/monitoring/incident response;
- backup/recovery;
- independent security review or approved release exception;
- final exact-release reconciliation;
- separate readiness declarations.

**Exit:** only after all earlier required phases are complete may Genesis-ready or production-ready be considered.


## Post-repository handoff

Repository-side DOOBTUBE work is complete through **DOOBTUBE-11**.

The remaining live-environment phases have been transferred to the canonical testnet/release work roadmap in `docs/ROADMAP.md`:

- **DOOBTUBE-12 — production-equivalent public-testnet qualification**;
- **DOOBTUBE-13 — Genesis / production release**.

Those phases require real deployment/environment evidence and must not be completed from repository CI, loopback/local fixtures or synthetic manifests. This app-specific roadmap has no remaining repository-side implementation task before the testnet gate.

## Current pre-testnet remediation programme

See [DT-R01–DT-R20](doobtube/DOOBTUBE-REMEDIATION-ROADMAP.md), [acceptance](doobtube/DOOBTUBE-ACCEPTANCE-REGISTER.md) and [findings](doobtube/DOOBTUBE-FINDINGS-REGISTER.md). This supplements historical qualification; DOOBTUBE-12/13 remain live gates.


**Current disposition:** DT-R20 CLOSED at repository scope on 2026-12-30. DT-R01–DT-R20 complete. Frozen pre-testnet implementation `6ce10479d5b82c40535e5408a0cc1b7834687f8f`; integrated at `a7c7894e8ac7e4a02ea19647184d6fc6f1ef1195`. All 19 earlier acceptance records, 127 retained archives, 314 evidence files and 36 findings reconciled; 243 ABI records (15 interface pairs, 44 functions), 163 Python tests and frontend/Go/backend qualification passed after two test-only migration-fixture corrections. Both new ZIPs independently read back and SHA-256 verified. Final exact-source manifest: `qualification/doobtube-dt-r20/frozen-deployment-manifest.json`; acceptance: `docs/doobtube/DT-R20-ACCEPTANCE.json`; receipt: `qualification/doobtube-dt-r20-merge-receipt.json`. DOOBTUBE-12 remains blocked on approved live public testnet and real dependencies; six DT-R19-L01–L06 gates and all applicable live findings transferred, not waived. DOOBTUBE-13 remains separate. No additional spend, subscription change or live activation authorized.
