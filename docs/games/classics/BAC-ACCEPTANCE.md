# Baccarat acceptance register

Scope: BAC-01 through BAC-07 local gameplay and persistence; no live deployment. Evidence: [rules](BAC-01-RULES.md), [profile](baccarat/v1/profile.json), [fixtures](baccarat/v1/fixtures.json), [roadmap](BAC-ROADMAP.md).

| Criterion | Acceptance evidence | Status |
| --- | --- | --- |
| BAC-01.01 | Canonical identity and planned catalogue key | Accepted — specification integrated |
| BAC-01.02 | Traditional Punto Banco and no optional variants | Accepted — specification integrated |
| BAC-01.03 | Eight decks, physical identities, burn/cut lifecycle | Accepted — specification integrated |
| BAC-01.04 | Card points and modulo scoring | Accepted — specification integrated |
| BAC-01.05 | Natural hands stop both hands | Accepted — specification integrated |
| BAC-01.06 | Player third-card decision | Accepted — specification integrated |
| BAC-01.07 | Banker matrix, including Player stand | Accepted — specification integrated |
| BAC-01.08 | Outcomes, ratios, push and void | Accepted — specification integrated |
| BAC-01.09 | Isolated fixed-point virtual counters | Accepted — specification integrated |
| BAC-01.10 | Local/online authority, persistence and social reuse | Accepted — specification integrated |
| BAC-01.11 | Approved visual style, customization and accessibility | Accepted — specification integrated |
| BAC-01.12 | Versioned fixtures, acceptance register and roadmap | Accepted — specification integrated |

The owner-supplied settlement rules are binding. Seven seats, 5,000 starting chips, one selection, cut convention, five felt colours and shared tournament ranks are selected v1 digital defaults; they are not claims of universal casino practice. Later implementation gates remain pending. Existing planned catalogue entry is not a release. No artwork binary qualification in BAC-01.

BAC-01 closed after exact-head qualification and independently verified PR #1967 merge. [Closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/1ab964068d479e569d0c0f9abf93e112afed3c71/qualification/692117a515b20664ad0b1fc59e0fe38cf46fdfc3/bac01-closure/receipt.json). BAC-02 isolated artwork qualification passed: [run](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53160406950) and [original retained artifact](https://github.com/abvhiael/420-integrated-v0.1/tree/10009e39cf83d7433ae7f326d96bdc372ad1d83f/qualification/de5873f5cc7e17071473c9a4d41bfee6987e2356/bac02-original-artifact). Closure is effective on independently verified integration. No production gameplay activation.

| Criterion | Acceptance evidence | Status |
| --- | --- | --- |
| BAC-02.01 | Corrected canonical source assets | Passed (172 PNGs) |
| BAC-02.02 | 60 uniform cards and 25 uniform avatars | Passed |
| BAC-02.03 | Runtime registry, five felt colours and publication | Passed (177 PNGs) |
| BAC-02.04 | Chromium, Firefox and WebKit at three viewports | Passed (9/9) |
| BAC-02.05 | Original artifact integrity and publication readback | Passed |

## BAC-03 — Deterministic engine

The dependency-free JavaScript engine and shared language-neutral vectors are in `packages/baccarat/`. The existing BAC-01 profile and ten original round fixtures are unchanged. Independent exact-source V8 execution passed 63,121 assertions across 10,000 round scenarios, 100 initial-total pairs, 80 Banker matrix cases and 190 parity cases. [Retained evidence](https://github.com/abvhiael/420-integrated-v0.1/blob/d73c823956cc16f18679c2740a5673f2a43678fc/qualification/4dcfb060277939a1ac65493b6e58d85eb1d1ca38/bac03-local/receipt.json). The exact-source Node 22.16.0 suite subsequently passed all 63,121 assertions. Runtime backend parity belongs to BAC-08; shoe lifecycle and chip accounting belong to BAC-04 and BAC-05. BAC-03 was merged and independently verified. [Closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/18cb1029c5e2e9bb89e35e23755247d13abaf123/qualification/6ac9bce73fec8c6ca60c7bbff202bd66373f1d67/bac03-closure/receipt.json).

| Criterion | Evidence | Status |
| --- | --- | --- |
| BAC-03.01–04 | 416 physical identities, ranks, suits, modulo scoring, alternating initial deal | Passed |
| BAC-03.05–08 | Naturals, all drawing decisions, every outcome and card count | Passed |
| BAC-03.09–11 | Strict phases, command/card validation, immutable replay and recovery validation | Passed |
| BAC-03.12 | 190 versioned shared language-neutral parity vectors and original fixtures | Passed |

## BAC-04 — Card shoe and dealing mechanics

The private authority shoe module uses the unchanged BAC-03 engine. The normal shuffle uses Web Crypto and rejection-sampled Fisher–Yates; deterministic seeds and ordered fixtures are explicit test-only interfaces. Full state restoration verifies the 416 identities, burn count, dealing order, round replay, cursor, and cut transitions. Public projection excludes hidden burns, undealt stock, seeds, physical copy identities and private snapshots. Settlement acknowledgment is not chip accounting. Server transport authorization and database integration remain BAC-08 responsibilities.

| Criterion | Acceptance evidence | Status |
| --- | --- | --- |
| BAC-04.01–02 | 52-card and 416-card construction; unique physical identities | Passed |
| BAC-04.03–04 | Rejection sampling, secure entropy, seeded fixtures, all 13 burn ranks | Passed |
| BAC-04.05–07 | Cut and final-round lifecycle; alternating and conditional dealing | Passed |
| BAC-04.08–10 | Full conservation, remaining-card information, automatic replacement | Passed |
| BAC-04.11 | Versioned snapshot recovery, replay validation, corruption rejection and repeated pre-deal void recovery | Passed |
| BAC-04.12 | Allowlisted public projection and future-order noninterference | Passed at module boundary |

Node 22.16.0: 60,235 assertions, 24 complete seeded shoes, 1,943 resolved rounds, 145 snapshot restorations, 24 cut crossings, 24 final rounds, 12 seeded replacements and secure generation/replacement. Recovery after 417 consecutive pre-deal voids passed. [Original qualification log and receipt](https://github.com/abvhiael/420-integrated-v0.1/tree/d2a437bd03f2e232146fcb8d0b59aae74b1132fe/qualification/53c6009a7a1a29b22043521b8644a16dbbe75c1d/bac04-local). BAC-04 was merged and independently verified. [Closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/3e2b278d5ccfa775317cf8bba91edbf7bd87ff3d/qualification/87d7a63b55979e3cdf4df5a6639e7a9b43d3f609/bac04-closure/receipt.json).

## BAC-05 — Virtual chip accounting and settlement

The isolated single-session authority ledger in `packages/baccarat/chips.mjs` uses integer hundredths of a chip and exact BigInt ratio arithmetic, with safe integer bounds and no cash, wallet, purchases, paid replenishment, transfer or redemption. Each session starts with 5,000 chips. A single Player, Banker or Tie selection reserves whole-chip stakes. Draft edits, undo, clear and repeat preserve available plus reserved balance. Confirmation locks the selection and advances the private authority shoe; settlement derives the outcome from the validated resolved shoe and returns the new session and acknowledged shoe together. Consumers must commit the pair atomically and enforce current revisions; multi-seat aggregation, authorization and transactional server persistence remain BAC-08. Void refunds the reserve; free reset is permitted only between rounds and retains the round high-water mark. The private replay log reconstructs balances and verifies round proofs; it is not authentication of storage.

| Criterion | Acceptance evidence | Status |
| --- | --- | --- |
| BAC-05.01–03 | 5,000 chips, seven denominations, one selection or abstention | Passed |
| BAC-05.04–06 | Stake adjustment, undo, clear/repeat and locked authoritative shoe | Passed |
| BAC-05.07–10 | Player 1:1, Banker 19:20 profit, Tie 8:1, pushes and integer fractional credits | Passed |
| BAC-05.11–13 | Insufficient balance, duplicate prevention, void refunds and free reset | Passed at module boundary |

Independent exact-source V8 executions each passed 136,399 assertions, 45,000 settlement cases, all 36 canonical fixtures and 63 integrated denomination journeys. The Node test wrapper is provided; these executions directly evaluated the committed JavaScript function bodies, not the Node test runner. [Evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/23f8a1aa934b431309a4648b37913d4b9a6c6626/qualification/3258e5d25bf4d95b478a6a903e37a8580a939824/bac05-local). BAC-05 was merged and independently verified. [Closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/08184473855170797ddde2c9b94b30b04ac75e31/qualification/d5afd41320d8a176605338cb62feb8c8253ee610/bac05-closure/receipt.json). No live service or monetary economy is claimed.

## BAC-06 — Full-screen gameplay interface and animations

The isolated table route is produced by `node packages/baccarat/publish-table.mjs OUTPUT` after installing the existing locked web dependencies. It serves the actual `/games/baccarat/` interface and the approved 177 runtime artwork assets. The dedicated local authority controller uses the unchanged BAC-03 through BAC-05 modules. The production shared build and catalogue release remain gated. Chat is a local table log and user-message panel, not a claim of live social transport. Only customization preferences are persisted at this stage; durable local sessions and computer tables are BAC-07, and network rooms/chat are BAC-08/09.

| Criterion | Evidence | Status |
| --- | --- | --- |
| BAC-06.01–04 | Full-screen route, approved wallpaper, two dynamic card zones and rotated third cards | Passed in isolated publication |
| BAC-06.05–09 | Alternating animated reveal, hand values, seven denominations, draft controls, natural and settlement banners | Passed |
| BAC-06.10–12 | Rules/information dialogs, separate desktop sidebar, local chat literal-text rendering | Passed |
| BAC-06.13–14 | Avatar/back/felt options, sound and animation controls, reduced motion | Implemented; customization and animated-back browser journeys passed |
| BAC-06.15 | Chromium, Firefox, WebKit at 1920 × 900, 1024 × 768 and 390 × 844; no horizontal overflow, character-safe desktop composition | Passed browser/viewport checks; no comprehensive assistive-technology audit claimed |
| BAC-06.16 | Planned route metadata and Return to Games link | Passed at route boundary; production catalogue stays planned |

The exact-source Node controller test passed 120 rounds and the isolated publisher verified 177 approved assets. Chromium and Firefox passed all six combinations in [run 53191115240](https://github.com/abvhiael/420-integrated-v0.1/tree/561a8e46cf27e2366386c8118a6d4a6ed5f0062e/qualification/b90bdade0eb065f9a146febf7f485c8bde2d3ea8/bac06-run-53191115240); WebKit initially failed its immediate chat assertion, and a harness-only wait/literal-text correction passed all three WebKit combinations in [run 53191495728](https://github.com/abvhiael/420-integrated-v0.1/tree/51a7dfa9b23e1b2e71ca993d361517668fbd064f/qualification/b872092df8fe4f758008f6687e69bb1be6eacfc1/bac06-webkit-53191495728). Runtime source and dependencies were unchanged between runs. Both original ZIPs were independently verified by SHA-256 and all 28 member checksums (19 + 9); durable logs, reports and checksum manifests are retained on the evidence branch. Screenshot binaries remain in the original downloadable Actions artifacts, subject to retention. No unrelated suites or redundant Chromium/Firefox runs were initiated. Integration closure requires the verified merge and applicable documentation qualification.

## BAC-07 — Local gameplay and persistence

The isolated wallet-free route requires no authentication, backend connection, wallet or external account. A versioned browser storage record persists shoe and chip ledger atomically; draft edits persist, locked interrupted rounds recover through deterministic settlement, and settled results cannot be applied twice. Browser storage is not an authenticated authority. Optional Little Critters guests are atmospheric, receive only the public settled outcome and do not predict subsequent rounds. Confirmed new game clears the local shoe, balance and history while retaining preferences. No live multiplayer or shared catalogue activation is asserted.

| Criterion | Evidence | Status |
| --- | --- | --- |
| BAC-07.01–03 | Explicit stake-free practice, local session and automated Catastrophe Jack dealer | Passed |
| BAC-07.04–06 | Optional computer guests, descriptive dialogue and continuous progression | Passed |
| BAC-07.07–10 | Avatar, card back, table colour and persistent preferences | Passed |
| BAC-07.11–14 | Atomic balance/shoe persistence, refresh, interrupted-round settlement, reset and new game | Passed |
| BAC-07.15 | 250-round persistent endurance, 120-round controller regression and three 250-round retained-heap cycles | Passed at controller boundary |

[Browser and Node run 53202111030](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53202111030): five passing Node tests, 177 published artwork assets, nine passing Chromium/Firefox/WebKit viewport combinations. [Focused memory run 53203346466](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53203346466): maximum snapshot 858,702 bytes, peak retained heap growth 3,264,600 bytes, maximum post-reset heap growth 1,498,856 bytes; all acceptance budgets passed. No indefinite browser storage or renderer heap guarantee is asserted. Original archives permanently retained, including all 18 screenshots; independent local ZIP/member verification and repository blob identity/readback passed (25 member hashes and two ZIP hashes). [Evidence archive](https://github.com/abvhiael/420-integrated-v0.1/tree/155f583f6b92552489ecdce34cfb14c0b826b313/qualification/db914437a5d6a7c01351fa6ffb86dc640ecf6fc2/bac07-original). The isolated qualification trigger has been retired. Closure effective upon applicable documentation qualification and verified integration. No redundant browser or unrelated application qualification initiated.

BAC-07 formal integration closure: [receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/5230efbd65343c6fc92a378635a8955e870ff054/qualification/db914437a5d6a7c01351fa6ffb86dc640ecf6fc2/bac07-closure/receipt.json).

## BAC-08 — Multiplayer backend

The restricted candidate reuses the authenticated account-social HTTP server and PostgreSQL store, with a dedicated migration 037, runtime grants and bounded settlement worker. The Go rules port uses the unchanged canonical BAC-03 vectors and BAC-04 eight-deck burn/cut semantics. All participants share a single server-authoritative round; chip balances, drafts and stakes are participant-specific and nonredeemable. Private invitations, blocked-peer checks, row-lock serialization, server time, command fingerprints and unique round records constrain the authority. Production activation remains gated; no Render or Neon deployment is claimed.

| Criterion | Acceptance evidence | Status |
| --- | --- | --- |
| BAC-08.01–04 | Authenticated composition, public/private table admission, seven seats | Passed |
| BAC-08.05–06 | 190 canonical vectors, 25 secure shoes, 36 settlement cases | Passed; unchanged rules source |
| BAC-08.07–10 | Database-clock deadlines, one shared outcome and transactional duplicate prevention | Passed |
| BAC-08.11–13 | Persistent state, reconnect, deadline recovery and actual restricted runtime role | Passed |
| BAC-08.14–15 | Rules parity and concurrent PostgreSQL integration | Passed |

Original run [53221084066](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53221084066), [independently verified original artifact](https://github.com/abvhiael/420-integrated-v0.1/tree/f0e03c3ec82ee8a38e9af7ab9c8d675bd2f7b6a8/qualification/bba360610f14c609c48c167ac04703c2ad927f19/bac08-original). Command locking and persisted deadline validation correction `dd61024b7e220b7d3af8fefd99a53a52fb4b3e44`; focused closeout [53222498024](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53222498024). Closeout passed, including the actual restricted database role, forbidden writes, host authority, rejected card injection, concurrent settlement and independent cold-process recovery. [Independently verified security and recovery archive](https://github.com/abvhiael/420-integrated-v0.1/tree/5143d28a7981948c002111418877a7c201ec31b8/qualification/dd61024b7e220b7d3af8fefd99a53a52fb4b3e44/bac08-security-recovery). Temporary workflow retired at `541512b71922cb29422c4a9c9f819bf4fc6d3960`. All BAC-08 acceptance criteria passed at the restricted backend boundary. Formal closure is effective on documentation qualification and verified integration. BAC-09 becomes active on verified integration and owns frontend presentation and BAC-12 owns production publication.

BAC-08 formally closed following verified integration [PR #1986](https://github.com/abvhiael/420-integrated-v0.1/pull/1986) and [closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/fca85298a84f23543a7d1f667d4bc00710d15f5f/qualification/99111bc8d6bdf566bd8524d4aa5a1be0f3f3c339/bac08-closure/receipt.json).

## BAC-09 — Multiplayer frontend and social integration

The restricted online route is published separately from the existing local controller and is not activated on production Pages. The online browser obtains authenticated identity from `/v1/me`, validates allowlisted table projections, uses the database-clock countdown and renders only already-settled authoritative hands. No browser shoe or credit engine controls multiplayer. Invitations use the existing mutual-follow friend directory and server-side block checks; ready consent, avatars, acceptance/decline and leave actions are persisted and revision-guarded. Participants must all be ready and connected before the host starts a round. Disconnect preserves the occupied seat and confirmed selection; permanent departure is between rounds, and the host closes the table between rounds. Public spectators see shared results but not selections, balances or chat. Private uninvited accounts cannot access the table. Shared classic room chat uses the existing immutable message DTO, cursor, authorization/transaction helper and UI; independent table authorities use migration 038's classic table message relation with SELECT/INSERT-only grants.

| Criterion | Implemented acceptance surface | Status |
| --- | --- | --- |
| BAC-09.01–03 | Restricted online/local entry, public discovery, private table creation and 1–7 seat capacity | Passed |
| BAC-09.04–06 | Mutual friend invites, accept/decline, persisted participant roster, names and avatars | Passed |
| BAC-09.07–10 | Server-ready consent, deadline, authoritative reveal timing, own selections and balances, common outcomes | Passed |
| BAC-09.11–14 | Shared classic chat, authenticated reconnect, spectator restrictions and departure/lobby navigation | Passed |
| BAC-09.15 | Real isolated PostgreSQL + authenticated Chromium, Firefox and WebKit participants | Passed |

[Original run 53226604745](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53226604745) passed affected backend composition, restricted runtime recovery, shared chat authorization and shared chat restricted-role tests. [Verified retained evidence and failed browser diagnostics](https://github.com/abvhiael/420-integrated-v0.1/tree/88fedef6a7e98a4e398fb7d6d950eab2756415e1/qualification/5b53cfa246e45b5ca0b58b1be6b421827ffd7dba/bac09-original). The first browser failure was a selector lookup; the next was an asynchronous test predicate returning before settlement. The subsequent [run 53230505057](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53230505057) exposed an avatar revision conflict; [documentation run 53230919679](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53230919679) passed CI preflight but stopped at the PB-R13 broken link. [Retained diagnostic evidence](https://github.com/abvhiael/420-integrated-v0.1/commit/2b32d6d6b45c3876ea285623bb41f6e9b6244833). The corrective candidate `623c41110969d9a472684c7a047cd71e55d6a7c2` uses bounded, identity-verified avatar-only retry following an explicit revision rejection, restores authoritative appearance on failure, polls actual settlement and exercises both private and public rounds across three browser engines. The PB-R13 reference is pinned to the verified merchant-owner README. [Corrective browser run 53249445553](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53249445553) and [documentation run 53249455930](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53249455930) both completed successfully. The browser test passed in 97.13 seconds, including actual stale-revision rejection and bounded avatar recovery, complete private and public rounds, independent participant balances, chat, recovery, spectator privacy and responsive layout. All 420Docs stages and CI preflight passed. [Independently verified final evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/8e9b8fdd925116234eff150a485b6b5c96a5394f/qualification/623c41110969d9a472684c7a047cd71e55d6a7c2/bac09-final). The passing browser artifact and both job logs were archived byte-for-byte; original backend evidence remains retained. Browser trigger retired at `d2598897fdf142c9b95fc4f855e094526e254bf3`. No production release, Render or Neon activation. Closure requires successful browser and affected shared contract qualification, retained verified evidence, reconciliation and verified integration.

All BAC-09 acceptance criteria passed at the restricted integrated boundary. Formal closure and BAC-10 activation are effective upon final documentation validation, temporary documentation trigger retirement and independently verified integration on `main`; production activation remains BAC-12 scope.

## BAC-10 — Statistics, roadmaps and tournaments

The BAC-09 closure receipt is retained at [60842e83](https://github.com/abvhiael/420-integrated-v0.1/commit/60842e835d8af139bc68a47b3b84f73bcd4b5e35). BAC-10 uses the existing local ledger and PostgreSQL table/immutable round authority, not a second settlement engine. New round receipts add shoe generation and competition configuration; legacy rows lacking the generation are labelled unknown, not assigned invented boundaries. Online round history is cursor-paged in 100-row batches; statistics describe the loaded session and chosen shoe. No unsettled cards, physical copy IDs or other ordinary table balances are exposed. The personal index includes the most recent 100 tables where the account retains membership, including closed tables; existing private-table leave and block restrictions remain. Local history survives reload/reset in the existing atomic snapshot; explicit New game continues to discard the local session. Replay shows actual settled hands and private receipt without dealing or changing balances.

The five roads use chronological six-row Bead Plate, Big Road streaks with attached ties and collision-safe dragon tails, and three derived comparisons using logical streak depths (one, two, three columns back). Natural statistics count natural rounds and separate Player/Banker natural eights and nines; a three-card total is not a natural. No prediction or selection advice.

Online tournament tables offer fixed 2–100 rounds, 2–7 entrants, equal 5,000-chip starting balances, all seats filled and ready for the first round, and immutable entrants thereafter. Free reset is disabled even before the tournament begins. The host starts each round using the existing deadline worker; disconnected entrants abstain if they do not submit a selection, and may reconnect with the same seat. Between later rounds, connected participants and host must be ready; disconnected participants need not consent again. No early close or permanent leave once started; closing a completed tournament retains the roster and final result. The standings rank descending exact minor balances; equal balances share competition rank (1,1,3), with subject order used only for stable display. Entrants see competition balances by explicit competition rules, ordinary spectator balances remain private; spectators see ranks only. No entry fees, payments, monetary prizes, resets or transfers. No live activation or new hosting.

| Criterion | Implementation | Status |
| --- | --- | --- |
| BAC-10.01 | Chronological settled round history | Implemented; qualification pending |
| BAC-10.02–06 | Bead Plate, Big Road, Big Eye Boy, Small Road, Cockroach Pig | Implemented; qualification pending |
| BAC-10.07–08 | Session, shoe and natural-hand statistics | Implemented; qualification pending |
| BAC-10.09 | Local and authenticated session history and replay | Implemented; qualification pending |
| BAC-10.10–11 | Fixed round limit and equal starting balances | Implemented; qualification pending |
| BAC-10.12–13 | Authoritative progression, standings, final shared ranks | Implemented; qualification pending |
| BAC-10.14 | Local snapshot and PostgreSQL persistence/recovery | Implemented; qualification pending |

Closure requires reproducible historical algorithms, actual PostgreSQL tournament history, cross-engine browser integration, independent evidence archive, documentation and verified integration. Existing BAC-08 and BAC-09 qualified guarantees remain binding.
