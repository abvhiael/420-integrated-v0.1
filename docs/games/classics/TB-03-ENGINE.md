# TB-03 — Deterministic Tarabish rules and scoring engine

Status: implementation candidate, qualification pending. Depends on closed [TB-02](TB-02-RULES.md).

The pure JavaScript module `packages/tarabish/engine.mjs` and independent Go package `packages/tarabish/engine.go` implement tarabish-cb-v1. The JavaScript module is deliberately isolated from the published web package until TB-05 UI integration; no shared build budget, existing game, or catalogue availability is modified.

## Runtime contract

Both engines accept a trusted profile, initial dealer, complete ordered deck and match identifier. Secure host shuffle uses CSPRNG words and rejection-sampled Fisher–Yates; xorshift32 is an explicit qualification-only reproducible stream. State transitions are pure with defensive input/output copies and version enforcement. The caller supplies the authenticated seat independently of the command envelope; trusted system actor -1 is reserved for trick/hand advancement and abandonment. Transport-level authentication, durable command-ID receipt deduplication, persistence and clocks remain TB-07 scope.

The engine preserves concealed kitties until a valid call, clockwise packet dealing, forced calls, partnership-independent legal play, overtrumping, captured-card history, retained trick, final bonus, sealed maximal runs and their comparison, independent Bella declaration/exposure, raw/awarded points, bate/half-bate, cumulative scores, tied terminal-score continuation and match completion. Seat projections expose only the appropriate private hand and public state; abandoned deals are not disclosed. Rejected actions preserve the source state, version and event history.

## Qualification

The shared TB-02 JSON fixtures are unchanged. TB-03 supplemental vectors and actual-engine qualification driver live in the same testdata directory. The driver verifies primitive outputs against independent frozen expectations, exercises every ordered pair of distinct cards under each trump, all suit permutations of the legal-move vectors, every raw-total calling threshold from 162 to 282, invalid declarations, explicit full-hand contract outcomes, a physically realizable 282-point hand, forced-call and redeal transitions, terminal ties, seeded complete matches, card conservation, all seat and spectator projections, and atomic rejection. The independent Go test replays the same commands and compares SHA-256 of canonical full state, result/event receipts and five projections after every step; Go-only frozen hands and secure entropy tests also run.

Run only the isolated package: `node packages/tarabish/testdata/verify-tb03.mjs /tmp/tb03-corpus.json`, then `TB03_CORPUS=/tmp/tb03-corpus.json go test ./packages/tarabish -count=1 -v`. No browser, authentication, database, resource, or other game qualification is required at this milestone.

| Acceptance | Status |
| --- | --- |
| Deck, entropy, packets, kitty and caller | Implemented; qualification pending |
| Legal moves, winners, capture and final bonus | Implemented; qualification pending |
| Manual runs and Bella | Implemented; qualification pending |
| Settlement, match target, history and ties | Implemented; qualification pending |
| Versioned transitions, privacy and atomic rejection | Implemented; qualification pending |
| Actual JavaScript and Go replay parity | Qualification pending |

TB-04 computer opponents, TB-05 tabletop, TB-06 local integration, TB-07 multiplayer authority and TB-08–TB-11 remain separate. Tarabish remains planned/non-playable in the public catalogue.
