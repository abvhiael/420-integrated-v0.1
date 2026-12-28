# TB-03 — Deterministic Tarabish rules and scoring engine

Status: QUALIFIED AND CLOSED — independently qualified JavaScript and Go engines merged into main (PR #1870). Depends on closed [TB-02](TB-02-RULES.md).

The pure JavaScript module `packages/tarabish/engine.mjs` and independent Go package `packages/tarabish/engine.go` implement tarabish-cb-v1. The JavaScript module is deliberately isolated from the published web package until TB-05 UI integration; no shared build budget, existing game, or catalogue availability is modified.

## Runtime contract

Both engines accept a trusted profile, initial dealer, complete ordered deck and match identifier. Secure host shuffle uses CSPRNG words and rejection-sampled Fisher–Yates; xorshift32 is an explicit qualification-only reproducible stream. State transitions are pure with defensive input/output copies and version enforcement. The caller supplies the authenticated seat independently of the command envelope; trusted system actor -1 is reserved for trick/hand advancement and abandonment. Transport-level authentication, durable command-ID receipt deduplication, persistence and clocks remain TB-07 scope.

The engine preserves concealed kitties until a valid call, clockwise packet dealing, forced calls, partnership-independent legal play, overtrumping, captured-card history, retained trick, final bonus, sealed maximal runs and their comparison, independent Bella declaration/exposure, raw/awarded points, bate/half-bate, cumulative scores, tied terminal-score continuation and match completion. Seat projections expose only the appropriate private hand and public state; abandoned deals are not disclosed. Rejected actions preserve the source state, version and event history.

## Qualification

The shared TB-02 JSON fixtures are unchanged. TB-03 supplemental vectors and actual-engine qualification driver live in the same testdata directory. The driver verifies primitive outputs against independent frozen expectations, exercises every ordered pair of distinct cards under each trump, all suit permutations of the legal-move vectors, every raw-total calling threshold from 162 to 282, invalid declarations, explicit full-hand contract outcomes, a physically realizable 282-point hand, forced-call and redeal transitions, terminal ties, seeded complete matches, card conservation, all seat and spectator projections, and atomic rejection. The independent Go test replays the same commands and compares SHA-256 of canonical full state, result/event receipts and five projections after every step; Go-only frozen hands and secure entropy tests also run.

Run only the isolated package: `node packages/tarabish/testdata/verify-tb03.mjs /tmp/tb03-corpus.json`, then `TB03_CORPUS=/tmp/tb03-corpus.json go test ./packages/tarabish -count=1 -v`. No browser, authentication, database, resource, or other game qualification is required at this milestone.

| Acceptance | Status |
| --- | --- |
| Deck, entropy, packets, kitty and caller | PASS — actual engine qualification |
| Legal moves, winners, capture and final bonus | PASS — actual engine qualification |
| Manual runs and Bella | PASS — actual engine qualification |
| Settlement, match target, history and ties | PASS — actual engine qualification |
| Versioned transitions, privacy and atomic rejection | PASS — actual engine qualification |
| Actual JavaScript and Go replay parity | PASS — independent exact-state replay |

[TB-04 computer opponents](TB-04-AI.md) (qualified and closed), [TB-05 tabletop](TB-05-TABLETOP.md) (qualified and closed), TB-06 local integration, TB-07 multiplayer authority and TB-08–TB-11 remain separate. Tarabish remains planned/non-playable in the public catalogue.

## Permanent qualification evidence

[Run #52202950000](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52202950000) passed on exact formatted source `d18a2b33d0b8283b131154fba03c076bdce7aed9` (Node 22 and Go 1.26.12). All 110,703 JavaScript assertions and 6,420 independent Go primitive comparisons passed. The 23 scenarios exercised 2,150 accepted commands, 33 atomically rejected commands, 44 settled hands and nine complete matches. Every one of 2,206 full-state records and 11,030 seat/spectator projections matched. Both engines produced trace SHA-256 `fe061451f8ece7e386018ebc96cd8a6c8cfd76fc1ae8c4d40fff3fe091745317`. The full 282-point hand, actual successful call, bate and half-bate cases, all trump/lead rank comparisons, terminal-score tie continuation, and secure entropy checks passed. The original ZIP (140,642 bytes) has SHA-256 `e0c11be778de25c367af526b54645030a2d6612e6d82f066741d10561649d043` and Git blob `0e6d3d4f0b4f6d0b74ae8efac7a0dd9b4920c0cf`; all seven internal member checksums and ten exact source blob identities were independently verified. [Permanent archive and receipt](https://github.com/abvhiael/420-integrated-v0.1/tree/946969cc54e9f35b319b16f88a76ee9c70afc828/qualification/tb03/final). The dedicated engine and evidence archival workflow definitions are retained in commit history, not introduced as permanent shared CI triggers. Documentation qualification is the only intended pull-request check. No existing game, catalogue launch, shared frontend package or deployment changes are included.

## Final integration and closure

[Documentation qualification #52203476518](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52203476518) passed on exact PR head `eeb3218303234ba3367052423194dac79b76b53e`; 21 unrelated scope jobs were skipped. [PR #1870](https://github.com/abvhiael/420-integrated-v0.1/pull/1870) merged at [996cdbf3](https://github.com/abvhiael/420-integrated-v0.1/commit/996cdbf32e2a8423eac1c3caf7bb19a179a43316). The nine package/testdata blob identities and original archive Git blob were independently read back from main. All six engine acceptance gates passed; all three applicable workflows (engine, archive, documentation) passed. [Final evidence receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/main/qualification/tb03/final/RECEIPT.json). This administrative closure changes documentation and evidence only; no gameplay release or live documentation publication is claimed. At TB-03 closure, TB-04–TB-11 remained pending; BC-18 remained open.
