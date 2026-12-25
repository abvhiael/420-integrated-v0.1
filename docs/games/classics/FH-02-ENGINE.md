# FH-02 — Complete Canadian 500 deterministic rules engine

Status: IMPLEMENTED — qualification pending; not released.

Parent BC-16; depends on closed [FH-01](FH-01-FOUNDATION.md). Preserve the frozen Canadian rules profile. No UI, AI, room authority, transport, wagering or wallet changes in this milestone.

## Implementation
- JavaScript: [five-hundred-engine.js](../../../bong-goggles/web/core/five-hundred-engine.js)
- Go: [fivehundred package](../../../packages/fivehundred/engine.go)
- Shared [canonical scenarios and independent expected vectors](../../../packages/fivehundred/testdata/fh02-vectors.json).

Both implementations expose trusted in-memory match controllers with defensive snapshot copies and seat-specific projections. The caller supplies authorized seat and version; authorization, persistence, serialized concurrency and transport are FH-05 scope. Secure creation uses OS/browser entropy and unbiased Fisher–Yates; seeded fixtures are qualification-only. Deal providers are trusted and errors are atomic. Commands enforce phase, current seat, expected version, legal bid, hand ownership, distinct discard and effective-suit obligations. All-pass redeals and hand advance rotate dealers. Nullo uses a private one-card partner exchange with inactive seat skipping and immediate failure on a won trick. Score allocation is exact, with no deduction or defensive extras. Match terminates on the awarded team reaching 1,000; creation of a new match does not accept previous scores.

Qualification exercises 30 shared scenarios, including all 25 ordinary contracts and Nullo, competitive raises including equal-value Nullo exclusion, all-pass redeal, explicit Nullo success/failure, no-trump joker nominations, full match completion, valid and invalid transitions, independent score and trick vectors, entropy and deck integrity, atomic rejection and four private projections per accepted state. Independent JS/Go traces compare complete state, legal-action lists and seat views, not just terminal scores.

## Acceptance
| Gate | State |
|---|---|
| Frozen profile and complete deck, deal, shuffle | Implemented; qualification pending |
| Auction, kitty, Nullo, trick legality, scoring and match completion | Implemented; qualification pending |
| Shared JSON vectors and exact actual-engine parity | Implemented; qualification pending |
| Atomic rejection, private projections, terminal state | Implemented; qualification pending |
| Isolated frontend publication budget (16 KiB engine module; existing caps unchanged) | Implemented; qualification pending |
| Permanent qualification evidence and closure | Pending |

Frontend runtime activation remains planned; the full integrated UI/browser/build release qualification is FH-03 and later. No claim of production or multiplayer qualification.
