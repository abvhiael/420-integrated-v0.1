# SP-3.3 — Canonical bidding engine

Status: CLOSED — qualified and integrated into main, 2026-12-23.

The [frozen ruleset](SP-3.1-RULESET.md) and [validated deck](SP-3.2-DECK.md) are the authority. JavaScript `core/spades-bidding.js` and Go `packages/spadesdeck/bidding.go` accept only complete validated deals. Bidding begins at the dealer's left and advances clockwise. Pending bids are null; confirmed bids are integers 0–13, including Nil (0). No pass, re-bid, edit, aggregate cap or Blind Nil. Contracts are derived for seats 0+2 and 1+3; Nil seats are explicitly retained. Four bids atomically transition to playing with the first leader at the dealer's left. All invalid transitions reject without modifying the prior state. Derived totals, phase, turn, count and Nil seats are validated against the contiguous clockwise prefix. The JS state is frozen and Go transitions copy state without aliasing; authority must retain the current state and authenticate the actor, not accept arbitrary client snapshots. The public per-seat projection contains own hand, public bids/contracts/Nil, turn and counts, not opponents' card identities. No actual trick play or online authority activated in this milestone.

Shared vectors: 24 complete sequences (six patterns across four dealers), 120 intermediate states, including all-Nil, same-team Nil, 26-trick combined bids and ordinary/mixed cases. Six test groups in each language exercise reference parity, invalid commands, immutable confirmed bids, inconsistent state rejection, own-hand projection and secure-deal integration. Dedicated 8 KiB publication ceiling. Qualification only for the new module and its directly dependent interfaces; SP-3.2 unchanged.

## Final acceptance register

| Criterion | Result |
|---|---|
| Clockwise bidding from dealer's left | PASS — all four dealers |
| Individual bids 0–13; zero is confirmed Nil; no pass or edit | PASS — both engines |
| Partnership totals, independent Nil seats, no aggregate cap | PASS — 24 shared sequences, 120 states |
| Invalid, repeated, out-of-turn and post-completion commands | PASS — no prior-state mutation |
| Four confirmed bids transition atomically to playing and first leader | PASS |
| Trusted-state validation, deal cloning and per-seat privacy | PASS — JS/Go |
| Secure deals and rotating dealer integration | PASS — both engines |
| Static web checks, publication build, asset/accessibility gates, published module identity and secret scan | PASS |
| Original artifact and all five extracted members | PASS — independent SHA-256 and Git blob readback |

Qualification commit `98f9d5a6b710d721bed1dccca3784f259475de79`. [Run 51443088899](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51443088899), job 158965239266, success. Six JS and six Go top-level test groups passed; 24 Go reference subtests passed. SP-3.2 and unrelated suites correctly skipped. Original artifact 17710710601, 2046 bytes, SHA-256 `19c5de3554e41556317fb9010bfef48c1e1f27a3f344baa3f265e2d27b705419`; original ZIP, five extracted files, full job log and provenance retained in `qualification/sp3.3/`. Archive commit `48b4ff0b2b1bc20384714801a49ef8bbe54a3ea2`. Independently retrieved all six original objects by path and recomputed SHA-256 against the locally verified ZIP and extracted members; all matched Git blob identities and digests.

Integrated with main first parent `715e6db83c232f90372a4c4a332a95b556c6c5ad`, archive second parent. Four intervening commits preserved without related source or dependency changes. No active mandatory PR rule; non-force direct integration with administrative CI skip avoids unrelated PR-triggered and redundant evidence-only suites. Qualified implementation unchanged. SP-3.4 onward remain open; no actual trick play, authenticated room authority or deployment activated by SP-3.3.
