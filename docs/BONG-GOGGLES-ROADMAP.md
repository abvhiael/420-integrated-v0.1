# Bong Goggles — delivery and launch roadmap

**Historical status baseline:** 2026-09-19 BG-19 implementation snapshot. **Current reconciliation (2026-11-21):** [BG-15 PR #321](https://github.com/abvhiael/420-integrated-v0.1/pull/321) merged 2026-09-17 and [BG-19 PR #350](https://github.com/abvhiael/420-integrated-v0.1/pull/350) merged 2026-09-20; the older PR-open, branch and live-readiness statements below are historical and do not certify current deployment. **Intended public host:** `https://bonggoggles.420integrated.org`. **Canonical current games source inventory:** [BC-0.1](games/classics/BC-0-1-REPOSITORY-INVENTORY.md). BG-20 launch approval requires its own evidence.

## BG-CLASSICS — 25-game implementation program (BC-0 through BC-25)

**Canonical execution contract:** [BONG-GOGGLES-CLASSICS-ROADMAP.md](BONG-GOGGLES-CLASSICS-ROADMAP.md) (adopted 2026-11-21). This is an additive implementation workstream and does not reclassify BG-15 legacy ruleset registration or BG-19 game UI shells as complete playable games.

**Fixed order:** BC-0 common games platform; BC-1 Cribbage; BC-2 Labyrinth Cribbage; BC-3 Chess; BC-4 Scrabble/legally usable word-game identity; BC-5 Checkers; BC-6 Backgammon; BC-7 Dominoes; BC-8 Crazy Eights; BC-9 Euchre; BC-10 Rollin’ Stoned/five-dice scoring with complete 1/2/3/6-row scorecards; BC-11 Go Fish; BC-12 Hearts; BC-13 Go; BC-14 traditional four-player Mahjong; BC-15 Spades; BC-16 500; BC-17 Canasta; Canadian Classics BC-18 Tarabish, BC-19 45s, BC-20 120s, BC-21 Deux Cents, BC-22 Hola, BC-23 Rook, BC-24 Nines, BC-25 Kaiser.

**BC-11 Go Fish:** GF-6 restricted multiplayer implementation is in [PR #1698](https://github.com/abvhiael/420-integrated-v0.1/pull/1698); [architecture and acceptance record](games/classics/GF-6-QUALIFICATION.md). Four-player Chromium requalification remains pending; no production activation is authorized.

**BC-0.1 inventory:** [Repository reconciliation and reusable-component inventory](games/classics/BC-0-1-REPOSITORY-INVENTORY.md), source snapshot `1cd6ceb5fe5f6bc47ae7662ab2d4b14a776f0eb0`. Main's BG-15/BG-19 PRs are merged; open [CCC-6 PR #1313](https://github.com/abvhiael/420-integrated-v0.1/pull/1313) is not on `main` at this snapshot. BC-0.2–BC-0.12 remain unfinished.

**BC-0.2 code qualification (2026-11-21):** [Unified Games menu evidence](games/classics/BC-0-2-QUALIFICATION.md) and [Web Verification #44953039287](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44953039287) PASS at `822dcbd40048c49e07bd2bfff79e305ed4b750ea`. `/games` is now a public 25-title catalogue with separately guarded wallet sessions and preserved `/classics`. CCC-6 [PR #1313](https://github.com/abvhiael/420-integrated-v0.1/pull/1313) was merged into main before BC-0.2 and its save/resume code was retained. BC-0.3–BC-0.12 and live browser deployment remain open; no Classics engine is marked playable.

**BC-0.3 source qualification (2026-11-21):** [Shared game UI evidence](games/classics/BC-0-3-QUALIFICATION.md) and [Bong Goggles Web Verification #44955770348](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44955770348) PASS at `38732671ecf1adf22c50d605657a6dbf85476e15`. All catalogue titles have linked introduction, rules, play, setup, table, result, history and rematch screens; Resume and unqualified actions remain disabled. Future trusted rules/session/bot controllers are not fabricated. BC-0.4–BC-0.12 remain open; BC-0 is not complete.

**BC-0.4 account-identity qualification (2026-11-21):** [Wallet-free 420ID profile evidence](games/classics/BC-0-4-QUALIFICATION.md) and [Web Verification #44964060589](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44964060589) PASS at `ae010bdba302dab52313102fb9e875fb9511a9e7` (386+4 tests, builds and asset guards); [live production-header check #44964060528](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44964060528) PASS. Sign In, current verified account, logout and session rechecks work across Games without 420Wallet. The actual 420ID broker and account game policy stay authoritative; BC-0.5–BC-0.12 and new 25-game engines remain open.

**BC-0.5 rooms and seating qualification (2026-11-21):** [Qualification evidence](games/classics/BC-0-5-QUALIFICATION.md). Exact source `42a47b7898990162e82c154a8366384269b55b53`: [Go PostgreSQL/race #44967583098](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44967583098) PASS and [Web #44967583182](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44967583182) PASS (400 web tests, 4 HTTP tests, both builds, scoped assets and secret scan). The default-disabled 420ID room authority supports private/public lobbies, mutual-friend invites, acceptance/declines, fixed seats/teams and human/computer mixed seat configuration. All 25 game engines remain unimplemented. Live Account Social returned HTTP 502 in nine probes on [smoke #44967121073](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44967121073); production room activation and real-user two-account browser acceptance remain open. BC-0.6 is next, not started.

**BC-0.6 authoritative account-session backend (2026-11-21/22):** [Source-exact qualification and deployment limits](games/classics/BC-0-6-QUALIFICATION.md). New Postgres-backed session/state/event/command journals, 420ID permissions, idempotent and sequence-checked server actions, DB deadlines, participant-only recovery, 50-event replay and reauthenticated SSE have been qualified by [Go PostgreSQL/race #44971482231](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44971482231) PASS at `3e61993bc3ec8c24154a43c93223ce175986586c` (Go race/vet/build plus 51 targeted web tests). The early BC-0.6 web source passed [#44970858419](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44970858419) (401+4, both builds/assets). A later concurrent upload of three huge CCC WebP underlays invalidated the frozen CCC-ART-2 hashes and size budgets; the current full web qualification is not green, and the new art was not overwritten or the gate weakened. Production session service defaults off and has no registered rules; the test-only deterministic adapter is not a playable Classic. Live 420ID Account Social also returned 502. BC-0.7 rules/AI contracts is next; BC-0 remains IN PROGRESS.

**BC-0.7 deterministic game-rules framework qualification (2026-11-22 UTC):** [Full exact-source evidence](games/classics/BC-0-7-QUALIFICATION.md). Source `ebc3fc9c668eb7ac2bf99f851656c3df21b2486f`, [focused PostgreSQL/race and Go vet/build #44974518918](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44974518918) PASS with 51/51 targeted web tests. The session service now supports immutable version/specification hashes, strict deterministic state/action codecs, server-owned legal/score/round/terminal transitions, seeded/replayable randomness, bounded AI policy contracts, append-only private move/seed evidence, and fail-closed recovery verification. BC-0.7 is a qualified *framework*, not 25 qualified game engines. Production resolver remains nil and live Account Social was last observed at HTTP 502; unrelated CCC atlas uploads still invalidate original whole-web asset provenance. BC-0.8 was subsequently repository-qualified; see the BC-0.8 milestone below.

**Execution guardrails:** Each game requires the rules/scoring engine, Easy/Medium/Hard non-cheating AI, authenticated human and mixed-seat multiplayer, responsive playable UI, saved/reconnectable state, result history/rematches and actual live-browser qualification before marking it Playable or advancing. Off-chain 420ID account matches are wallet-optional and distinct from existing on-chain BG-15 canonical sessions. No wagers or unverified rewards; retain Cross-Country Chaos and other existing games. **Current status: ROADMAP ONLY; BC-0 through BC-25 not completed by adoption.**

---
**BC-0.8 private-view AI infrastructure qualification (2026-11-22 UTC):** [Exact-source evidence](games/classics/BC-0-8-QUALIFICATION.md) at `92b4223ae21efe68e37d280b7834695941a2bf59`. [BC-0.5–0.8 focused #44975420173](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44975420173) SUCCESS (PostgreSQL 16 Go -race, Go vet/build, 51/51 targeted Node tests); [Account Social regression #44975420166](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44975420166) SUCCESS (same source SHA, Go -race/static/build and 22/22 browser tests). All three AI difficulties have strictly registered game-specific policy interfaces, metered time/compute limits, isolated seat observations, legal-move-only authority, locked atomic bot actions, and seeded/replayed bot-v-bot simulation. This is shared infrastructure, not competitive game-specific AI or playable Classic games; production still registers neither rules nor bot policies. Live deployment was not validated. BC-0.9 was subsequently repository-qualified; see below. BC-0 remains IN PROGRESS.

**BC-0.9 reusable tabletop and accessibility qualification (2026-11-22 UTC):** [Exact-source evidence](games/classics/BC-0-9-QUALIFICATION.md), source `84a0c563d2cf312f2613265497123acbb83878f5`. [BC-0.9 targeted qualification #44977602591](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44977602591) SUCCESS: SHA verification, static security/syntax and **51/51** focused Node tests. The Games UI now has bounded reusable card decks/hands, tile racks, chess/checkers/Go boards, dice, complete multi-column scorecards, seats/teams, scores/turns, server deadline, feedback, verified localized help, self-contained glyph registry and inaccessible-until-qualified controls. Opponent hidden state and direct client moves remain gated. [Whole-web #44977602598](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44977602598) had **410/411 tests pass**; the sole failure is the existing unrelated CCC-ART-2 east-atlas-underlay size/hash mismatch, not a BC-0.9 regression. No game engine or production service was activated. BC-0.10 was subsequently repository-qualified; see the next paragraph. BC-0 remains IN PROGRESS.

**BC-0.10 authenticated Classic communications qualification (2026-11-22 UTC):** [Exact-head evidence](games/classics/BC-0-10-QUALIFICATION.md) at `6fb1852be6fbe1fe2d7a735fdaeec67300674944`. [BC-0.5–0.10 focused #44979666977](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44979666977) SUCCESS: PostgreSQL 16 Go `-race`, Go vet/restricted build, **58/58** targeted Node tests. BC-0.10 adds 420ID seat-authorized, block-aware 20s database-clock presence leases, independent heartbeat abuse limits, bounded public event cursor/replay, current session resnapshot on disconnect/gap, per-account privacy, app-level turn notifications and reconnect across tabs/devices, under explicit production-disabled flags. Existing unqualified Classic game engines, rules, AI and online Play remain fail-closed. Separate whole-web packaging [#44979402532](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44979402532) passed 429/429 web tests and 4/4 feed tests, but failed inherited `app.js` asset growth (8,386 versus 3,584 bytes); the historical cap is unchanged. No deployed two-account browser game is claimed. BC-0.11 was subsequently repository-qualified; see below. BC-0 remains IN PROGRESS.

**BC-0.11 authoritative security/integrity qualification (2026-11-22 UTC):** [Evidence](games/classics/BC-0-11-QUALIFICATION.md) at exact source `db2c218f4494485fbde2835f8859184beb8cce76`. [Focused PostgreSQL 16 Go race/vet/build and 58/58 Node tests #44982207650](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44982207650) SUCCESS; [Account Social Go race/security plus 22/22 browser tests #44982207654](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44982207654) SUCCESS. Immutable server-owned event sequences and current scores now bind to the public journal; replay gaps, forged/secret-bearing event bodies, non-deterministic views, input-mutating rule callbacks, cross-account replay, illegal actions and client-authorized scores/wagers fail closed. Existing 420ID app-session, block, no-wager and limited social-write policies remain intact. This is source-qualified shared infrastructure, not a claim that any actual Chess, Cribbage or other title is playable in production. BC-0.12 shared platform test/release qualification is now repository-qualified; see below. BC-1 Cribbage is next, with all per-game live Play gates still closed.

**BC-0.12 shared test and release qualification (2026-11-22 UTC):** [Exact-source evidence](games/classics/BC-0-12-QUALIFICATION.md) and [three-job workflow #44985051985](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/44985051985) SUCCESS at `836e8fa4c3ae54cd8e7b793aca9eb555feb1b64f`. Focused Node/property 30/30, PostgreSQL 16 race/vet/build with two independently authenticated fixture 420ID seats, 12 parallel idempotent requests, server restart and terminal score, and real headless Chromium desktop/mobile/axe A/AA with two isolated mocked-account browser contexts and reconnect passed. Serious contrast issues in two small dashboard labels were corrected at the shared CSS source without weakening accessibility checks or asset limits. The release evidence registry is empty: all 25 games remain **unreleased**, and the separate manual main-only live acceptance demands real 420ID accounts, deployed per-game adapters, full two-account session completion and qualified Easy/Medium/Hard AI before a Play switch can be approved. This is source qualification of BC-0 test infrastructure only, not real production match acceptance. Next **BC-1 Cribbage**, not started.

## 1. Product goal and definitions of done

Bong Goggles is the 420 Integrated social application: 420Wallet-based sessions, user profiles, friends/follows, posts and photos, stories and interactions, pages/groups/events, private messaging, discovery/reviews/search, seven zero-wager social games, notifications, rewards, and moderation/safety. The web application presents canonical or qualified projected data and prepares explicitly authorized intents; it does not become a second source of truth for identities, content, permissions, messaging, payments, rewards, moderation, or wallet signatures.

The status of each deliverable must be recorded at **four different levels**: (1) contract/service/schema implementation on `main`; (2) web code and automated CI on the feature branch or `main`; (3) actual service ingress plus browser-to-service integration in a named environment; and (4) production launch authorization with security, privacy, reliability, recovery, accessibility, and operational evidence. `Implemented` does not imply `deployed`; `CI passed` does not imply a browser journey passed; a prepared transaction intent does not imply a submitted or finalized transaction. All four levels must pass before calling the full product complete.

**Launch definition:** A new user can visit the deployed host, browse appropriately public content, connect 420Wallet, use each enabled Genesis feature through its authoritative service, sign and confirm real supported intents, recover from failures, and leave no unauthorized data accessible. The evidence ledger must name the build/commit, expected chain, contract and API versions, service origins, visibility-policy version, test accounts, devices, exact test runs, and approval/rollback record. Unsupported or unqualified features must remain clearly disabled, rather than simulated as successful.

## 2. Finished: foundations already merged into `main`

| Delivered foundation | Repository milestone | What it establishes — and what it does not |
| --- | --- | --- |
| Initial social protocol | PRs #55, #57, #62, #67, #69, #70, #75, #76 | Social objects, content/publication, relationship, reaction, repost/quote, tags/mentions and audience/feed policy primitives; not a live browser application. |
| Community and adjacent protocols | PRs #78, #80, #82, #83, #89, #91, #93, #96, #136 | Pages/groups/events, Messenger groundwork, games, discovery/reviews, trust and safety, rewards, search, wallet session and passkey bridges. Browser endpoints and end-user journeys require independent proof. |
| BG-12.1–12.7 — application/indexer backend | PR #307 | Deterministic indexer and backend projection foundations; materialized views are **not** permission to expose raw data over HTTP. |
| BG-13.1–13.7 — media/storage | PR #308 | Media storage, delivery and associated qualification foundations; no assertion of an operational public CDN/media origin for BG-19. |
| BG-14.1–14.7 — private messaging | PR #314 | Qualified Messenger backend and privacy boundary; no assertion of live encrypted browser send/receive or device recovery. |
| BG-15.1–15.9 — social games | PR #321; merge `95ab47efaccb1a50084c33c5b7c8d4faf44ab529` | Game protocol/application foundation with **zero-wager** separation from 420Bet. |
| BG-16.1–16.9 — notifications | PR #330 | Notification taxonomy, emitters, opt-in delivery handoff, centre semantics and privacy/recovery groundwork. Actual push/web delivery to the final site needs operational testing. |
| BG-17.1–17.9 — moderation | PR #335; merge `0612b39f017ad26092378e4292b61ec13adc172f` | Moderation-operations implementation; anonymous/browser disclosures still require independently qualified current-state enforcement. |
| BG-18.1–18.12 — rewards | PR #344; merge `db6dcb12b79af6c8afc5b15a6fd9ace28bb938fc` | Reward configuration, verification, budgets, lifecycle and shared-rewards interfaces. A submitted contribution is not an earned, claimable or paid reward. |

These milestones are merged repository foundations. Preserve all canonical boundaries, including 420Wallet, Identity, Messenger, media, rewards and moderation; do not duplicate their authority inside Bong Goggles.

## 3. Finished on the BG-19 feature branch: web implementation and CI

**Requalification baseline:** PR #350 head `91c951c75393c6a6f05423120e2d47bba9d0dfac`. Six workflows passed at that head: [Web #147](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/35470286583), [Games #125](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/35470286566), [Media #188](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/35470286632), [Indexer #143](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/35470286526), [420Docs #2422](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/35470286568), and [420 Integrated #4837](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/35470286552). **This roadmap edit creates a later head requiring its own check.** PR #350 is not merged and these runs do not certify deployed browser journeys.

| Web increment | Implemented and previously CI-qualified repository deliverables | Remaining real-world integration |
| --- | --- | --- |
| BG-19.1 — foundation | Browser-native web workspace, strict runtime config, typed service clients, fail-closed bootstrap, privacy-redacted telemetry and static build. | Production host and actual service origins/availability. |
| BG-19.2 — Wallet/session | 420Wallet discovery, network gating, connect/sign-out UX, passkey/session handoffs and reviewed transaction-intent states. | Real account/device/passkey tests, deployed ABI/address validation and canonical transaction receipt flows. |
| BG-19.3 — responsive shell | Desktop/mobile navigation, route guardrails, shared design system, loading/empty/error/read-only/degraded states. | Cross-browser/device, keyboard, screen-reader and accessible interaction sign-off. |
| BG-19.4 — social graph | Profile and relationship normalizers, screens and guarded friend/follow/block/mute intents. | Qualified public/account-scoped projection endpoints and on-chain/browser journeys. |
| BG-19.5 — feed and publishing | Feed/composer/story/media/interaction UI, audience-aware normalizers, pending-versus-confirmed and refresh semantics. | End-to-end feeds, authorized content resolution/media upload, real publish/react/edit/revoke receipts. |
| BG-19.6 — communities | Pages, groups, events, membership and RSVP views/intents with canonical permission guardrails. | Live community read routes, member visibility, actual transactions, notification/deep-link verification. |
| BG-19.7 — Messenger | Inbox/thread UI and sequence, privacy and session/device safeguards. | Authorized encrypted browser send/receive, epoch changes, recovery, cross-device and metadata leakage tests. |
| BG-19.8 — discovery | Search, review and recommendation presentation with non-authoritative ranking boundaries. | Real indexed results, qualification of stale/deleted/private results and supported review actions. |
| BG-19.9 — games | Hub and seven zero-wager games' presentation/state handlers and guarded session intents. | Real invitations, turn/finality, refresh/resume, mobile and zero-wager regression proof. |
| BG-19.10 — operations | Notification, reward, moderation and safety presentation and intent states. | Account-scoped real services, opt-in delivery, correct reward statuses and actual appeal/claim flows. |
| BG-19.11 — settings | Local display preferences, Wallet/settings handoffs, public indexing defaults. | Real user settings/privacy controls and accessibility verification. |
| BG-19.12–19.13 — security/reliability | URL, CSP, telemetry and static-asset safeguards; retry/abort, accessibility and build qualification utilities. | Deployed ingress/browser CSP/CORS/headers, performance, load and fault drills. |
| BG-19.14 — journey evidence | Readiness/journey inventory and test structures **partially prepared**. | Named-environment E2E matrix and evidence for each enabled product flow. **Open.** |
| BG-19.15 — deployment closeout | Manifest/package, security-header templates and launch gating **partially prepared**. | Attested deployment, live host verification, approvals, rollback and release record. **Open.** |

### BG-19 public-feed integration already implemented, but not released

`bong-goggles/web/app.js` can call qualified `GET /v1/status` through its indexer service and display a **non-authoritative diagnostic**. `bong-goggles/web/core/qualified-read.js` supplies a fail-closed opt-in read boundary; generic status is **not** a social feed. `services/bong-goggles-indexer-v1/src/publicFeedHttp.js` defines the bounded anonymous `GET /v1/public-feed` DISCOVER adapter, with an allowlisted schema, `no-store`, inactive/private filtering and an injected server-side visibility/moderation callback. The opt-in Node HTTP server adapter and real HTTP regression tests establish a testable transport, not a deployed public endpoint. Without a qualified view provider and visibility policy the route must remain **disabled**. The result is a bounded sample only: no authenticated audience feeds, qualified cursor pagination, decoded content, verified freshness/finality, production service origin or browser binding is established.

**Current position:** repo-level implementation and all six cited CI runs are complete on the PR; the next task is **BG-19.16, canonical current-state and visibility-policy qualification**. Do not call BG-19.14/15 or the full application complete because the screen routes render or the HTTP adapter tests pass.

## 4. Remaining implementation: critical-path sequence

The following work packages are proposed execution increments continuing BG-19. Their numbering denotes **new work**, not already completed milestones. Each package requires source/tests, service or browser evidence as applicable, a documentation update, and exact-head CI before changing its status.

### BG-19.16 — server-owned public-visibility policy and canonical snapshot (FIRST)

**Build:** Inventory the existing authoritative audience, author/profile, relationship/block, moderation/takedown and repost/source-object state and document exact providers and versioned contracts. Supply `getView` only from an expected-chain, current, canonical materialized snapshot with verified checkpoint, index lag/finality, reorg handling and freshness thresholds. Implement and independently test `canShowPublicObject` server-side against *current* eligibility for anonymous DISCOVER, including deleted/restricted authors, withheld objects, blocked subjects where globally relevant, source-object restrictions, policy withdrawal and moderation updates. Deny on unavailable/stale/inconsistent dependencies and never trust a browser-provided authorization verdict.

**Exit evidence:** A reproducible positive public case plus negative tests for non-public audience, inactive author, withdrawn/deleted/moderated/blocked content, restricted quote/repost source, stale checkpoint, reorg and policy-provider failure. Security reviewer records actual policy dependencies and confirms no private metadata in anonymous DTOs. Keep ingress off until evidence is complete.

### BG-19.17 — deployment-owned social API and ingress

**Build:** Attach the route to the real indexer/application server and canonical view provider with explicit enablement. Publish its own verified origin and versioned `/v1` contract; enforce HTTPS, exact CORS allowlist, no credential reflection for anonymous public reads, request/response size and deadline bounds, rate limiting, content-type, cache and security headers, privacy-safe logs, health/readiness and observable denied/failure rates. Add deployment configuration without assuming the generic 420Indexer status host serves social projections.

**Exit evidence:** Named testnet/staging deployment and real external HTTP checks for success, 400/404/405/429/503, wrong origin, injected credentials, policy outage, stale chain and reorg. Capture deployment revision, host, checkpoint/chain and API schema; route stays disabled in production until separately approved.

### BG-19.18 — browser public DISCOVER feed

**Build:** Extend runtime validation for only the attested social origin. Implement a strict versioned public-feed DTO validator and bind `qualified-read.js` into the DISCOVER screen through the real service client. Support accessible loading/empty/denied/offline states, navigation aborts, refresh and fail-closed invalidation after moderation/reorg. Resolve post text and media **only** through a separately authorized content/media delivery path; do not render a hash as if it were decoded content. Present incomplete sample semantics clearly until pagination is qualified.

**Exit evidence:** Real-browser request/response capture for public, denied, empty, stale, disconnected and recovery cases; verify screen content matches the authorized projection and disappears on policy withdrawal. No fake posts or mock responses may be presented as production data.

### BG-19.19 — complete public and authenticated social read APIs

**Build:** Implement stable cursor semantics, snapshot-bound pagination and `hasMore`/cursor truth for public DISCOVER. Then implement versioned HOME, FRIENDS and FOLLOWING feeds, profiles, relationship lists and community reads with server-verified 420Wallet/session identity, owner/audience and membership enforcement. Enforce authorization on every page and after session revocation, block or policy changes; do not accept a client account string as permission. Add privacy-safe content/media delivery and explicit index freshness/error contracts.

**Exit evidence:** Deterministic multi-page/refresh/reorg tests, no cross-account or private-group disclosures, failed/expired session tests and browser data consistency against canonical state. Public and scoped endpoints must remain independent of recommendation rank or client-side hiding.

### BG-19.20 — real publishing, relationships, communities and media

**Build:** Wire actual deployed contract addresses, ABIs and service origins from verified configuration. Deliver Wallet-confirmed post/comment/story/reaction/repost, media registration, friendship/follow/block/mute, group membership and event RSVP where supported by canonical primitives. Validate audience and moderation policies at submission; track pending/replaced/reverted/confirmed receipts and refresh from canonical projection. Never equate upload completion or browser optimistic state with publication or membership.

**Exit evidence:** Per-action testnet/staging journey with user confirmation, canonical transaction or service receipt, refreshed view, rejection/revert and permission-change cases; no unsupported button may claim success.

### BG-19.21 — remaining private and cross-product integrations

**Build:** Integrate Messenger authorized envelope transport/device keys, notifications consent and delivery, search/reviews, games, rewards claim/lifecycle, moderation/appeal operations and settings. Give each dependency an explicit service owner, environment and contract; keep message payloads out of telemetry/notifications and claims out of speculative earned/paid UI. Preserve zero-wager gameplay and all 420Wallet/Identity/moderation ownership boundaries.

**Exit evidence:** End-to-end per-feature browser tests including revoked session, cross-account access, block/withdrawal, failed/replayed message, game finality, notification dedupe, disputed/denied claim and appeal outcome. Disable any feature lacking qualification rather than introducing substitute authority.

### BG-19.14 — comprehensive product-journey and abuse qualification (REOPEN/CLOSE)

**Build:** Assemble a traceable matrix across anonymous and authenticated users, supported/wrong chain, desktop and mobile, keyboard/screen reader, fresh/stale/reorg chain, unavailable services, and public/private/muted/blocked/moderated content. Cover first-visit, Wallet/passkeys, feeds/posting/media, profiles, communities/events, Messenger, games, search/reviews, notifications, rewards and safety. Test privacy boundary, request abuse, API pagination, recovery after navigation/reconnect and measured response/performance. Use staging/testnet *deployed* services, not exclusively mocks.

**Exit evidence:** Every enabled Genesis journey has a green browser/device run with reproducible inputs and artifacts, deployment origin, commit/config and owner sign-off. Open failures explicitly identify feature flags or launch blockers.

### BG-19.15 — deployment, release reconciliation and operator approval (REOPEN/CLOSE)

**Build:** Reconcile PR #350 against the newest `main`, resolve conflicts without dropping other app work, re-run all required checks on the new exact head and merged result if/when explicitly requested. Attest build artifacts/config and contract/API/policy versions. Verify host/DNS/TLS, cache/CSP/CORS/headers, accessibility, monitoring/alerts, backup, rollback and incident procedures. Obtain operator/security/privacy review and controlled-release approval; keep `launchApproved=false` until evidence is complete.

**Exit evidence:** Signed-off release checklist, environment and immutable artifact references, production smoke tests, documented rollback and recovery drill, and explicit decision on every disabled/unfinished feature. Merge PR #350 only upon a separate explicit merge request; a green CI run alone is not production approval.

### BG-20 — production launch hardening, after BG-19 closeout

Conduct canary/limited rollout where appropriate, observe actual latency/error and privacy/moderation metrics, exercise incident response and abuse escalation, verify backups and retention, repeat accessibility/mobile testing and establish regression, dependency-upgrade and security-review cadence. Record measured thresholds, owners, runbooks and post-launch fixes. Do not use BG-20 as a shortcut around incomplete BG-19 integration or security gates.

## 5. Release blockers, dependencies and control ledger

| Gate | Current state | Who/what must supply proof |
| --- | --- | --- |
| Current canonical public social view | Not deployment-qualified | Indexer operator: chain/finality/freshness/reorg and view provenance |
| Server-side privacy/moderation eligibility | Injected callback contract, no independently qualified live implementation | Social-policy + moderation/security reviewers |
| Public HTTP social service | Opt-in server adapter tested; no attested deployment | API/deployment operator: host/ingress/origin/rate/error policy |
| Public DISCOVER browser content | UI and reader available; real data not wired | Web + API owners: live request, strict DTO, authorized content/media resolver |
| Authenticated/private social routes | Not browser-integration qualified | Identity/Wallet, social policy and indexer owners |
| Canonical write binding | Prepared intents; real deployed action journeys not qualified | Wallet/contracts/service integrators: ABI/address/receipt/refresh |
| Cross-service features | Service foundations merged; final consumer journeys not proven | Messenger, media, notifications, games, search, rewards and safety owners |
| BG-19.14 end-to-end readiness | Open | QA/security/accessibility: per-journey staging evidence |
| BG-19.15 production approval | Open | Deployment/operations/security: artifact, live smoke, rollback and sign-off |

**Operating rule for subsequent increments:** At every change, update this ledger with the phase, changed code paths, commit SHA, exact test URLs, actual browser/deployment evidence where relevant, unresolved blockers and the next dependency. Do not relabel a foundational contract or adapter as a delivered user-facing product. Source runbooks include `docs/BONG-GOGGLES-BG-19.md`, `docs/BONG-GOGGLES-BG-19-INTEGRATION-FOLLOWUP.md`, `docs/BONG-GOGGLES-BG-19-INDEXER-STATUS-INTEGRATION.md`, `docs/BONG-GOGGLES-BG-19-PUBLIC-FEED-HTTP.md` and `docs/BONG-GOGGLES-BG-19-15-DEPLOYMENT-CLOSEOUT.md`. Some earlier runbooks describe an older integration snapshot; this roadmap's dated ledger supersedes those older status statements, not their security requirements.


### Rollin’ Stoned — RS-6 closure

RS-6 authoritative multiplayer is **QUALIFIED and CLOSED** following [PR #1675](https://github.com/abvhiael/420-integrated-v0.1/pull/1675). See the [canonical Classics roadmap](BONG-GOGGLES-CLASSICS-ROADMAP.md) and [qualification record](games/classics/RS-6-QUALIFICATION.md). This closes the restricted repository qualification milestone, not production activation.


### Rollin’ Stoned — RS-7 closure

RS-7 lifecycle recovery and completed-match statistics is **QUALIFIED and CLOSED** for restricted repository acceptance following [PR #1680](https://github.com/abvhiael/420-integrated-v0.1/pull/1680). See the [canonical Classics roadmap](BONG-GOGGLES-CLASSICS-ROADMAP.md) and [RS-7 qualification record](games/classics/RS-7-QUALIFICATION.md). Production activation remains separately gated.

### Rollin’ Stoned — RS-8 closure

RS-8 presentation, audio, pacing and recovery is **QUALIFIED and CLOSED** for restricted repository acceptance following [PR #1683](https://github.com/abvhiael/420-integrated-v0.1/pull/1683). See the [canonical Classics roadmap](BONG-GOGGLES-CLASSICS-ROADMAP.md) and [RS-8 qualification record](games/classics/RS-8-QUALIFICATION.md). Production activation remains separately gated.

### Rollin’ Stoned — RS-9 closure

RS-9 dedicated security, concurrency, browser and capacity qualification is **QUALIFIED and CLOSED for restricted repository acceptance** following [PR #1687](https://github.com/abvhiael/420-integrated-v0.1/pull/1687), merge `0ce14586cf82ebde93a2e18957e77db4a8532a53`. See [RS-9 qualification record](games/classics/RS-9-QUALIFICATION.md) and [canonical Classics roadmap](BONG-GOGGLES-CLASSICS-ROADMAP.md). The later BG-9 CPU-headroom failure remains a separate capacity risk; previous passing evidence on unchanged production code is accepted for this repository milestone only. RS-10 production activation remains gated.
