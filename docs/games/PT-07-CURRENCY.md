# PT-07 — Physical currency and jackpot presentation

**Status: QUALIFIED AND CLOSED, effective on merge into `main` (2026-12-26).**

## Scope and integration boundary

PT-07 adds the physical-banknote presentation layer to the Potopoly tabletop preview. It consumes validated PT-05 snapshots and renders the exact existing jackpot balance and denomination inventory. The approved $1, $5, $10, $25, $100 and $500 artwork is reused unchanged. A deterministic match-seeded scatter layout supplies position, rotation and layering; a bounded renderer represents the pile using at most 48 labeled stacks, while the denomination counter retains exact note counts.

Adjacent, newly committed ledger transitions can animate paid contributions into the pile and Chill Zone collections out of it. Duplicate notifications, stale snapshots and sequence gaps cannot replay historical payment animations. Restored snapshots render their final state immediately. Reduced-motion preference, document visibility and page teardown settle/cancel active presentation.

The tabletop preview includes staged payment, collection and reset controls. It uses legal local rules-engine transitions and isolated session storage. **It is not a live match integration**: there is no active public game, authenticated account match, multiplayer connection, production activation or real-money transfer. PT-05 remains the accounting authority; PT-06 remains the dice authority. Both authorities are unchanged by this increment.

## Acceptance register

| Sub-milestone | Acceptance evidence | Result |
|---|---|---|
| PT-07.1 | Approved six banknote values and exact PT-05 denomination inventory | PASS |
| PT-07.2 | Match-stable scatter, independent rotation/layering and labeled physical stacks | PASS |
| PT-07.3 | Adjacent payment/collection presentation; duplicate, stale and sequence-gap protection | PASS |
| PT-07.4 | Snapshot restoration without historical animation replay; exact counters retained | PASS |
| PT-07.5 | Bounded rendering: maximum 48 stacks; 2,000 inventory stress scenarios covering 595,443,000 notes | PASS |
| PT-07.6 | Reduced motion and animation cleanup on visibility/page teardown | PASS |
| PT-07.7 | Responsive Chromium: 1440×900, 768×1024, 390×844, 320×640 reduced motion; exact $168,000 restored inventory, rendered pixels, zero browser errors, dice overlap or control overlap | PASS |
| PT-07.8 | Exact-source, prior-authority identity, publication-budget and 22 source-checksum verification | PASS |
| PT-07.9 | Permanent evidence archive, independent SHA-256 verification and remote repository readback | PASS |
| PT-07.10 | Acceptance register and both canonical roadmaps reconciled; merge and formal closure | Effective on successful main merge |

## Exact-source qualification and evidence

- Dedicated [qualification #51900929302](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51900929302) passed both jobs: `qualify` and `archive`.
- Qualified implementation source: `a56847cd8e528db825baf58033ddb5c426ddf43f`; exact base: `b5034aa7c7d7a9247bb01b6c176dae6d51a09caf`.
- Five JavaScript test groups passed. The 2,000-inventory stress test covered 595,443,000 notes. The maximum rendered stack count remained 48.
- Four Chromium viewport configurations passed. Each verified payment and collection preview, large-pile restoration, exact denomination counters, rendered canvas pixels, reduced-motion behavior where applicable, no historical replay, no control/dice overlap and zero browser errors.
- The large restored inventory reconciled to **$168,000** with counts `[0, 1000, 2000, 1500, 0, 3000]` in denomination order `[500, 100, 25, 10, 5, 1]`.
- All 22 entries in the source checksum manifest passed on the exact-source qualification runner. PT-05 engine/rules/cards and PT-06 dice source identities were retained.
- Permanent evidence: [`qualification/pt07/run-51900929302/`](../../qualification/pt07/run-51900929302/). It contains the source SHA, scope, browser and currency results, checksum manifests and artifact receipt. The original GitHub artifact is ID `17893312482`, SHA-256 `4562cbacfcaa8ebc242ea41ffa2d084afd0d1ca4ccebd4c34ad7a1fb6d3e09c9`.
- Evidence commit: `0ee8761dae8bc74b9e841bc09b51aa9974b23586`. The archival workflow fetched the committed repository archive and passed all eight evidence-member checksums plus the receipt; an independent recalculation against the repository bytes also passed 8/8.
- No full frontend build, PT-05 accounting suite, PT-06 trajectory suite, unrelated service suite or production deployment was repeated.

## Closure boundary

PT-07 closes the repository-qualified physical currency presentation and isolated tabletop preview increment. It does not mark Potopoly playable or deployed. Live match authority, authenticated multiplayer, server persistence integration, complete game activation and production publication remain separate gates.
