# SP-3.6 — Nil bidding and settlement

Status: CLOSED — existing canonical engine implementation independently qualified and integrated into main, 2026-12-23.

The authoritative JS and Go scoring primitives already implement independent individual Nil outcomes, +100 for zero tricks and −100 otherwise. Failed-Nil tricks earn one point and one bag per trick and cannot rescue the partner's positive contract. Both Nil outcomes remain independent when both partners bid zero. Every complete block of ten accumulated bags deducts 100; both teams settle atomically after the thirteenth validated trick. No engine change is required: the frozen rules and production deck, bid, trick and score modules remain byte-identical. The new dedicated corpus adds fourteen explicit examples and 28,350 exhaustive attainable partnership cases including single and double Nil, both orientations and every prior-bag balance. Three four-hand sequences replay 12 real legal hands and independently verify each score and bag balance, with three successful Nil awards, 22 failed Nil awards, eight double-Nil partnerships, two contracts set despite combined tricks satisfying the bid, five penalties attributable to failed-Nil bags, nine mixed ordinary/Nil settlements and three actual partner-protection tricks. The latter qualify legal play and settlement, not AI partner strategy. Additional checks reject fabricated Nil outcomes, stale or incomplete settlements. Five focused groups in each engine. No game assets, deployment, UI or production source changes; SP-3.5 publication/security evidence remains applicable to the exact unchanged modules. Match-winning enforcement, authenticated room authority and AI are separate scope.

## Final acceptance register

| Criterion | Result |
|---|---|
| Successful and failed Nil independently scored | PASS — explicit vectors and exhaustive arithmetic |
| Failed Nil tricks count as points and bags, never satisfy partner's ordinary bid | PASS |
| Double Nil and simultaneous ordinary settlement | PASS |
| Bag penalties attributable to failed Nil and carryover | PASS |
| Partner protection in legal replay | PASS — three actual protective tricks per engine; AI strategy not in scope |
| Atomic settlement after thirteen tricks | PASS — twelve complete hands per engine |
| Reject incomplete, stale and fabricated Nil outcomes | PASS |
| Exact production engine identity | PASS — unchanged SP-3.5 implementation; retained publication/security evidence |
| Original artifact and all five extracted members | PASS — independent SHA-256 and Git blob readback |

Qualification commit `cce645ccc1a6184773a75d765a1e80faa20e7d60`. [Run 51461985506](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51461985506), job 159029369296, success. Five JS and five Go test groups passed; 56,700 exhaustive Nil arithmetic combinations total, fourteen explicit vectors and twelve full-hand settlements per engine. Coverage per engine: three successful Nil awards, twenty-two failed awards, eight double-Nil partnerships, two ordinary contracts set despite sufficient combined tricks, five penalties attributable to failed Nil, nine mixed ordinary/Nil settlements and three protective tricks. SP-3.1 through SP-3.5 production rules/engines unchanged. Prior publication, accessibility and security results reused; skipped checks are not new passes. Original artifact 17716472502, 2358 bytes, SHA-256 `d49ff0869f72a4a2eb0d60a89496181c6086d4634a51a994bf2a81ae0397cff7`; original ZIP, five extracted files, job log and provenance permanently retained under `qualification/sp3.6/`. Archive commit `5b3c8d3d429e9f33e2ba40af96f930b526973319`. Locally verified downloaded archive size, digest, CRC, source commit and all four member-manifest entries; independently fetched all six original objects from repository and recomputed SHA-256 against locally computed digests, verifying corresponding Git blob identities.

Integrated with main first parent `5de0f01c622cbcd88b77aecde28c3e064cbdb872`, archive second parent. 0 intervening commits since the qualification base; no related changes. No active mandatory PR rule; non-force direct integration with administrative CI skip avoids unrelated and redundant qualification. Nine earlier Compliance commits were preserved when the qualification branch was based on 5de0f01c622cbcd88b77aecde28c3e064cbdb872. Qualified production engine remains unchanged. SP-3.7 onward remain open; match-winning enforcement, authenticated authority, persistence, AI and release remain gated.
