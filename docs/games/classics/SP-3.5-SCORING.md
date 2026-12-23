# SP-3.5 — Partnership scoring and bags

Status: CLOSED — qualified and integrated into main, 2026-12-23.

Both engines implement frozen v1 contract scoring: positive bids sum to the contract, +10 per bid trick if made, −10 per bid trick if set, +1 per ordinary overtrick and one bag per overtrick. Every ten bags subtract 100 points; multiple penalties are possible in one hand and remainder carries. Negative scores are retained. No ordinary bags are added to a failed contract. The frozen Nil arithmetic is included in the common scoring primitive to ensure legitimate completed hands are scored consistently: individual ±100 outcomes and failed-Nil tricks add points/bags but do not rescue the partner contract. Dedicated Nil and match lifecycle qualification remain subsequent scope. Both team deltas and bag remainders are calculated atomically from the actual validated thirteen-trick transcript. Ledger begins at zero, accepts the next trusted hand ordinal only, requires clockwise dealer rotation and reconstructs all totals from stored settlement records on validation. Stale ordinals, partial or fabricated hands and inconsistent score records reject without mutating the previous state. The ledger is an internal trusted state transition, not a client-authorized API; the future match authority must bind the ordinal to the active hand and serialize commands. Match-winning enforcement, room persistence and deployment are not introduced here.

Reference qualification includes the six assigned examples, an additional double-penalty example, twelve frozen scoring vectors, 177450 exhaustive ordinary contract/trick/bag combinations, and twelve consecutive full-hand settlements with independent cumulative score and bag expectations. Six targeted test groups per language. Dedicated 8 KiB publication budget.

## Final acceptance register

| Criterion | Result |
|---|---|
| Successful and failed partnership contracts | PASS — both engines, assigned examples and frozen vectors |
| Overtrick points, bags, negative scores and carryover | PASS — 177,450 ordinary combinations per engine |
| Ten-bag penalties, including multiple penalties in one hand | PASS — exhaustive oracle and explicit double-penalty vector |
| Atomic both-team settlement after thirteen validated tricks | PASS — twelve consecutive full-hand settlements per engine |
| Reject partial, fabricated, stale or skipped settlement | PASS — no prior-state mutation |
| Ledger reconstruction and derived score/bag validation | PASS |
| Static checks, publication build, asset/accessibility gates, module identity and secret scan | PASS |
| Original artifact and all five extracted members | PASS — independent SHA-256 and Git blob readback |

Qualification commit `0225c1cfbf961a6853447d9a2bfc3be41079356a`. [Run 51455377895](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51455377895), job 159006981819, success. Six JS and six Go top-level test groups passed; 354,900 ordinary arithmetic combinations total, twelve frozen scoring vectors plus seven explicit examples and twelve consecutive full-hand settlements per engine. Previously qualified deck/bidding/trick and unrelated suites correctly skipped. The independent local oracle initially omitted multiple bag penalties; corrected before publishing the qualification candidate, with all exhaustive checks subsequently passing. Original artifact 17716075160, 1808 bytes, SHA-256 `3f41cf4041e81252c42afa933c1dd95b8d9786a2f4697a4a110027c174640f09`; original ZIP, five extracted files, full job log and provenance retained in `qualification/sp3.5/`. Archive commit `77f1b36451295e9a7147c96753d3ee0c690afd4e`. Locally verified original ZIP CRC and all four manifest entries, then independently retrieved all six original objects from repository and recomputed SHA-256; all matched locally calculated Git blob identities and digests.

Integrated with main first parent `2838768c9d56935898772fc318cd9940b1509348`, archive second parent. Eight intervening commits preserved without related source or dependency changes. No active mandatory PR rule; non-force direct integration with administrative CI skip avoids unrelated PR-triggered and redundant evidence-only suites. Qualified implementation unchanged. SP-3.6 onward remain open; dedicated Nil qualification, match-winning enforcement, active-hand identity binding and serialized room authority, persistence and deployment remain gated. The settlement API is a trusted pure transition, not an authenticated online command handler.
