# FH-02 — Complete Canadian 500 deterministic rules engine

Status: QUALIFIED AND CLOSED (effective upon main merge, 2026-12-25); engine only, not released.

Parent BC-16; depends on closed [FH-01](FH-01-FOUNDATION.md). Preserve the frozen Canadian rules profile. No UI, AI, room authority, transport, wagering or wallet changes in this milestone.

## Implementation
- JavaScript: [five-hundred-engine.js](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/bong-goggles/web/core/five-hundred-engine.js)
- Go: [fivehundred package](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/packages/fivehundred/engine.go)
- Shared [canonical scenarios and independent expected vectors](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/packages/fivehundred/testdata/fh02-vectors.json).

Both implementations expose trusted in-memory match controllers with defensive snapshot copies and seat-specific projections. The caller supplies authorized seat and version; authorization, persistence, serialized concurrency and transport are FH-05 scope. Secure creation uses OS/browser entropy and unbiased Fisher–Yates; seeded fixtures are qualification-only. Deal providers are trusted and errors are atomic. Commands enforce phase, current seat, expected version, legal bid, hand ownership, distinct discard and effective-suit obligations. All-pass redeals and hand advance rotate dealers. Nullo uses a private one-card partner exchange with inactive seat skipping and immediate failure on a won trick. Score allocation is exact, with no deduction or defensive extras. Match terminates on the awarded team reaching 1,000; creation of a new match does not accept previous scores.

Qualification exercises 30 shared scenarios, including all 25 ordinary contracts and Nullo, competitive raises including equal-value Nullo exclusion, all-pass redeal, explicit Nullo success/failure, no-trump joker nominations, full match completion, valid and invalid transitions, independent score and trick vectors, entropy and deck integrity, atomic rejection and four private projections per accepted state. Independent JS/Go traces compare complete state, legal-action lists and seat views, not just terminal scores.

## Acceptance
| Gate | State |
|---|---|
| Frozen profile and complete deck, deal, shuffle | PASS — see final qualification |
| Auction, kitty, Nullo, trick legality, scoring and match completion | PASS — see final qualification |
| Shared JSON vectors and exact actual-engine parity | PASS — see final qualification |
| Atomic rejection, private projections, terminal state | PASS — see final qualification |
| Isolated frontend publication budget (16 KiB engine module; existing caps unchanged) | PASS — see final qualification |
| Permanent qualification evidence and closure | PASS — original ZIP independently verified, closure effective on main merge |

Frontend runtime activation remains planned; the full integrated UI/browser/build release qualification is FH-03 and later. No claim of production or multiplayer qualification.

## Final qualification and closure

Exact qualified source: `237a43c0e7a5d32cc7729da45154094db8059308`. [Dedicated FH-02 qualification and archive #51749229130](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51749229130) passed both jobs. Four JavaScript and four Go test groups passed. Across 30 scenarios each engine executed 1,356 legal transitions, rejected 35,901 illegal commands atomically, completed 32 hands and two full matches, rotated on an all-pass redeal and executed 12 no-trump joker nominations. Independent actual-engine comparison matched all 1,386 state records, 5,544 seat projections and 30 case summary records (1,416 total records); canonical trace SHA-256 `21454368703ac9c0f7a6145ddcd74982f968fc912b488940204e113bc663dac6`. Independent expected scoring, trick and legal-choice vectors passed. No external authentication, transport, UI or production release claims.

Scoped source/publication allocation check passed: 9,194 bytes of the isolated 16,384-byte allowance; unchanged existing core-copy path and historical ceilings. The full integrated frontend build and browser qualification belongs to FH-03; no unrelated full web build was executed for this engine-only milestone. FH-01 frozen profile retained; no code changes after qualification.

Permanent [original evidence](../../../qualification/fh02/final/): [artifact 17834107236](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51749229130/artifacts/17834107236), 350,656 bytes, SHA-256 `0123d298ebde19e43f3212a7345f99755e4523f5da0fde21dec779f6dc3ebc89`, Git blob `767f701a51de2a53e38881219fbd4305b4528294`. Both the archive job and independent downloaded-artifact readback verified all ten internal checksums, exact source/run identity and all 1,416 JSONL records; repository readback matched the independently calculated Git blob. Implementation commits used skip-CI; one dedicated workflow was triggered by its own workflow-only commit, with separate qualification and archival jobs. No unrelated run observed. FH-03 through FH-08 remain open. Catalogue remains unreleased. Closure takes effect on merge into main.
