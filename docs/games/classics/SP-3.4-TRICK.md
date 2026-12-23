# SP-3.4 — Legal selection and trick resolution

Status: CLOSED — qualified and integrated into main, 2026-12-23.

The frozen SP-3.1 rules, SP-3.2 validated deal and SP-3.3 completed bidding state govern both engines. Legal choices follow the led suit whenever held, otherwise permit discard or trump. Unbroken spades cannot lead unless the hand contains only spades; any spade play breaks trump. Four distinct owned cards in clockwise order resolve to the highest trump or highest led-suit rank. Winner leads the next trick. Exactly 52 accepted plays, thirteen four-card tricks, empty hands and thirteen total tricks taken conclude the hand. No further plays accepted. State reconstruction replays at most 52 commands from the validated original deal and completed bids, checking each transition and all derived counts, cards, winners and metadata. Per-seat projections expose only own remaining cards and already public cards. Commands never trust client snapshots; network actor authentication and match persistence remain later milestones. No scoring, new hand, room activation or deployment in this scope.

Shared reference vectors: six frozen legal-card cases, four frozen winner cases, ten deterministic full-hand transcripts and 530 intermediate states. Seven focused JS and Go test groups cover legal/winner rules, transcript parity, malformed inputs, illegal commands, only-spades lead, forged history/state and private projection. Dedicated 12 KiB publication ceiling. Prior deck and bidding modules unchanged.

## Final acceptance register

| Criterion | Result |
|---|---|
| Follow leading suit when possible; otherwise discard or trump | PASS — both engines and frozen legal-card vectors |
| Restrict unbroken spade leads; all-spades exception; break on any spade | PASS — both engines |
| Highest trump or highest led suit wins; winner leads next | PASS — frozen winner vectors and 130 resolved tricks |
| Exactly four cards per trick and thirteen tricks per hand | PASS — ten complete transcripts, 520 transitions, 530 states |
| Reject out-of-turn, not-owned, replayed, malformed and post-completion commands | PASS |
| Validated replay rejects forged winners, hands, counts, metadata and history | PASS |
| Private per-seat projection and state isolation | PASS — JS/Go |
| Static checks, publication build, asset/accessibility gates, module identity and secret scan | PASS |
| Original artifact and all five extracted members | PASS — independent SHA-256 and Git blob readback |

Qualification commit `7f6e8635e5abdc9d4658a297ed28347a0de3b572`. [Run 51449501848](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51449501848), job 158987092028, success. Seven JS and seven Go top-level test groups passed; ten Go full-hand reference subtests passed. Previously qualified deck/bidding and unrelated suites correctly skipped. Original artifact 17713110613, 1946 bytes, SHA-256 `9f36bfeaa56de4bc80778dd77ccb48cc361b461aebbf709bf5b9f86fe51c840a`; original ZIP, five extracted files, full job log and provenance retained in `qualification/sp3.4/`. Archive commit `07a91986cdc2006545c5032d9fbb96c2d128e8ca`. Independently retrieved all six original objects and recomputed SHA-256 against the locally verified ZIP and extracted members; all matched Git blob identities and digests.

Integrated with main first parent `37a68a9f78f6fcbd8526588f48f5dfba9bf6fb82`, archive second parent. Four intervening commits preserved without related source or dependency changes. No active mandatory PR rule; non-force direct integration with administrative CI skip avoids unrelated PR-triggered and redundant evidence-only suites. Qualified implementation unchanged. SP-3.5 onward remain open; scoring, subsequent hand settlement, authenticated room authority and deployment remain gated.
