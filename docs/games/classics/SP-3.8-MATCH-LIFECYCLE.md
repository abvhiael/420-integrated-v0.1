# SP-3.8 — Canonical match lifecycle

Status: QUALIFIED and CLOSED — integrated into main, 2026-12-23 (Saskatchewan local date).

The trusted in-memory JS and Go controllers create secure four-seat matches and invoke the qualified deck, bidding, trick-play and settlement primitives. The sole match target remains 500. Every legal final-card command settles the trusted current hand atomically; no external score, ledger, hand, ordinal or winner is accepted. A unique higher score at or above target terminates the match, including when both teams exceed target. Equal scores continue. Nonterminal hand completion permits an explicit next-hand transition, clockwise dealer rotation, fresh secure deal and retained scores/bags and last completed review.

The controllers require match identity and exact monotonic command version; wrong match, stale/replayed, out-of-phase, invalid-seat and illegal game commands reject without mutation. Go serializes command and projection access. Only trusted application callers may map participants to seats and authorize advance, abandonment and rematch. Active projections contain only the requesting seat's remaining cards and public play information. Abandonment is terminal, preserves settled history, awards no winner, and does not reveal unfinished hands. Completed and abandoned summaries contain canonical settled ledger entries, scores, bags and outcome. Rematches allocate a distinct trusted ID, reset scores/bags/ordinal/reviews, use fresh secure entropy and preserve the predecessor's terminal summary. One successor per terminal match; ancestor IDs cannot be reused. Application-level global ID allocation, authentication, durable atomic storage, clocks, AI, graphical local gameplay, and production activation remain future milestones.

Shared deterministic qualification fixture replays ten actual legal hands (first legal card in deal order), seed 42, including Nil, failed contracts, bag carryover, 501–501 after hand nine and 561–571 after hand ten; both implementations must match every expected score, bag balance, dealer, trick count, phase and winner. Deterministic entry points are qualification only. Focused tests include target boundaries, terminal commands, stale versions, rematch identity, privacy, abandoned history, secure deck creation, copied projections and Go concurrent duplicate-command protection. Publication budget: match module <= 8 KiB; source/dist equality required. No production route or prior engine modifications.

## Final acceptance register

| Criterion | Result |
|---|---|
| Secure creation and legal four-seat match progression | PASS — JS and Go |
| Atomic settlement and score/bag carryover, clockwise next dealer | PASS — ten complete legal hands per engine |
| Fixed target 500, unique higher-score victory and tie continuation | PASS — 501–501 after hand nine; 561–571 after hand ten, team index 1 wins |
| Completed-game summary and abandonment without revealing unfinished hands | PASS |
| Fresh rematch identity, reset ledger and predecessor isolation | PASS |
| Terminal-state, invalid-seat, illegal, stale and duplicate command rejection | PASS |
| Seat-local projection and copy isolation | PASS |
| Go concurrent duplicate-command protection | PASS — race detector enabled |
| Published module budget and byte identity | PASS |
| Prior qualified engine identity | PASS — unchanged, not re-run |
| Permanent original qualification archive and independent readback | PASS |

Exact qualification source `efbfd1694071b137c0cc818ef9956e25b3867fa2`; [run #51484699240](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51484699240), job 159105565579, SUCCESS. JavaScript 4/4; Go 5/5 with race detection; web build and published source/dist identity passed. Both engines exercised ten complete hands, 520 legal card plays per engine, and the shared reference scores, bags, dealer, trick counts, terminal phases and winners. Previous deck, bidding, trick, score and settlement modules unchanged; redundant and unrelated suites skipped, not represented as new passes.

Original artifact 17727207615, 2,269 bytes, SHA-256 `8efab37e212924eb988cd9e6432fc7fb1fe8e65a55ece9d20af732057c39e6d8`. Permanent archive commit `c4ba6a8207117ae70af88975d11a0b9447744963` includes the exact ZIP, all five extracted members, run/job/artifact metadata, full decoded job log and Git blob manifest. Local verification checked ZIP size/digest/CRC and all four member checksums. Independently fetched all ten retained objects and the Git manifest from the archive commit; recomputed SHA-256 on their returned bytes, confirming original ZIP and five members against the local download and all Git blob identities against the committed manifest. Final SHA-256 manifest retained in [qualification/sp3.8](../../../qualification/sp3.8/).

Integration: main first parent `71a91cc0ff492ce9798e585745be0f8b86d272e2`, archive second parent `c4ba6a8207117ae70af88975d11a0b9447744963`. Twelve intervening main commits (66 changed paths, Compliance and ShutterBud) compared against the common base; no overlapping implementation/evidence paths. Non-force two-parent integration and administrative CI skip preserve qualified sources and avoid redundant or unrelated workflows. Final reconciliation changes only this acceptance register, canonical roadmaps and evidence checksum manifest; original acceptance file remains at exact qualification source. No graphical gameplay or production deployment claim; authentication, durable persistence, clocks, AI and subsequent activation remain gated.
