# SP-3.2 — Deck, shuffling and dealing

Status: CLOSED — qualified and integrated into main, 2026-12-23.

The [frozen ruleset](SP-3.1-RULESET.md) is the authority. JS `bong-goggles/web/core/spades-deck.js` and Go `packages/spadesdeck` implement the same 52 canonical plural-suit/lowercase-rank identities, strict full-permutation validation, four 13-card hands, clockwise one-card dealing from dealer's left, secure random initial dealer and clockwise dealer rotation. No card passing or redeal. The Go package is independent of the account-social service until multiplayer authority integration, so unrelated service tests are not needed. Both languages use descending Fisher–Yates with rejection sampling of uniform 32-bit cryptographic words; the acceptance limit is 2^32 − (2^32 mod bound), eliminating modulo bias. Entropy failure rejects rather than falling back to weak randomness. The 1024 rejection cap fails closed. Seeded xorshift32 paths and injected ordered decks are explicitly fixture/replay helpers, never online authority. Validation rejects missing, extra, duplicate, fabricated identities, wrong hand counts and invalid dealer/first-seat/ruleset metadata; inputs are not mutated. Dealt state is a trusted internal object; never expose the full hands to an opponent. Actual lifecycle, bidding, legal play, scoring, authenticated state transitions and production activation remain subsequent work.

[Shared deal vectors](spades/spades-v1-deal-vectors.json) include four ordered deals, six seeded complete decks and deals, 24 rotations and three rejection-sampling boundaries. Both implementations compare against the same independently calculated oracle (unsigned 32-bit BigInt reference). Tests exercise malformed inputs, secure generation and rotations; no statistical sampling claim substitutes for rejection arithmetic. JS publication has a dedicated 8 KiB ceiling, preserving previous asset and base budgets. SP-3.2 adds no UI route or gameplay activation.

Qualification: targeted JS/Go deck suites and shared vector agreement, actual frontend publication and existing static publication gates (new core module), no unrelated room/auth/browser/game suites. Exact-head evidence permanently archived and independently verified.

## Final acceptance

| Criterion | Result |
|---|---|
| Canonical 52 identities, four 13-card hands | PASS — JS/Go |
| Secure Fisher–Yates, rejection boundaries and fail-closed entropy | PASS — JS/Go |
| Clockwise deal and dealer rotation | PASS — four ordered and 24 rotation vectors |
| Six seeded deck/deal vectors | PASS — both engines against shared independent reference |
| Missing/duplicate/fabricated card, malformed hand and metadata rejection | PASS — JS/Go |
| Exact published JS module; static web checks, build and existing static asset/accessibility gates | PASS |
| Frontend secret scan | PASS |
| Original artifact ZIP and all five members | PASS — original SHA-256 and independent repository readback |

Qualification commit: `c98d520e09b205edf41132ee3c723ca5f3dd1489`. [Run 51439169597](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51439169597), job 158951733832, conclusion success. Seven JS and seven Go test groups passed, zero failures. Unrelated web/social, SP-1/SP-2, browser and activation suites skipped. Artifact 17706478992, 1865 bytes, SHA-256 `47cabe09c0d374f84ab53d73211851dab68efa396379dac09687a6b02f0a00ce`. Original ZIP, all five extracted members, full job log and provenance retained in `qualification/sp3.2/`. Archive commit `30574ca928d3f8ae1ac690ca11ed98459effaf76`. Independent retrieval of all six original objects recomputed their SHA-256 digests and checked Git blob identities; all matched.

Integrated with main first parent `be933b1445b22c97372eec30ec05bb96df60bd17` and archive second parent. Exact qualified implementation unchanged. No active mandatory PR rule; non-force merge avoids unrelated qualification and evidence-only reruns. SP-3.2 is a deck foundation only. SP-3.3 onward remain open; no gameplay, room integration or deployment activated.
