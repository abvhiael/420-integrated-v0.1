# MJ-3 — Mahjong rules-engine consolidated acceptance register

**CLOSED — all nine submilestones qualified and integrated on 2026-12-21 (America/Regina).**

Normative ruleset: hong-kong-mahjong-bonggoggles-v1, revision 1.0.0, frozen blob `d93a159a74e08ced2f2595b3838f1f449df022a3`. The owner-authorized reference exception remains in force; the selected Hong Kong Mahjong Table page was unavailable and its content was not reconciled. This is the expressly authorized Bonggoggles profile, not a claim of exact fidelity to that unavailable source.

| Submilestone | Acceptance | Permanent record |
| --- | --- | --- |
| MJ-3.1 — Canonical ruleset freeze | CLOSED | [Record](https://github.com/abvhiael/420-integrated-v0.1/blob/f905cdd188c816cb21c2cf44e340cfe6a993f850/qualification/mj3-1/FINAL-FREEZE.json) |
| MJ-3.2 — Physical inventory and wall engine | CLOSED | [Record](https://github.com/abvhiael/420-integrated-v0.1/blob/f905cdd188c816cb21c2cf44e340cfe6a993f850/qualification/mj3-2/FINAL-ACCEPTANCE.json) |
| MJ-3.3 — Turn and claim engine | CLOSED | [Record](https://github.com/abvhiael/420-integrated-v0.1/blob/f905cdd188c816cb21c2cf44e340cfe6a993f850/qualification/mj3-3/FINAL-ACCEPTANCE.json) |
| MJ-3.4 — Conventional winning-hand recognition | CLOSED | [Record](https://github.com/abvhiael/420-integrated-v0.1/blob/f905cdd188c816cb21c2cf44e340cfe6a993f850/qualification/mj3-4/FINAL-ACCEPTANCE.json) |
| MJ-3.5 — Traditional special hands | CLOSED | [Record](https://github.com/abvhiael/420-integrated-v0.1/blob/f905cdd188c816cb21c2cf44e340cfe6a993f850/qualification/mj3-5/FINAL-ACCEPTANCE.json) |
| MJ-3.6 — Exclusive cannabis tile mechanics | CLOSED | [Record](https://github.com/abvhiael/420-integrated-v0.1/blob/f905cdd188c816cb21c2cf44e340cfe6a993f850/qualification/mj3-6/FINAL-ACCEPTANCE.json) |
| MJ-3.7 — Green Goddess | CLOSED | [Record](https://github.com/abvhiael/420-integrated-v0.1/blob/f905cdd188c816cb21c2cf44e340cfe6a993f850/qualification/mj3-7/FINAL-ACCEPTANCE.json) |
| MJ-3.8 — Scoring and settlement | CLOSED | [Record](https://github.com/abvhiael/420-integrated-v0.1/blob/f905cdd188c816cb21c2cf44e340cfe6a993f850/qualification/mj3-8/FINAL-ACCEPTANCE.json) |
| MJ-3.9 — Cross-language engine parity | CLOSED | [Record](https://github.com/abvhiael/420-integrated-v0.1/blob/f905cdd188c816cb21c2cf44e340cfe6a993f850/qualification/mj3-9/FINAL-ACCEPTANCE.json) |

## Final integrated rules-engine gate

- Canonical private engine serialization: 2,718 identical states across 1,260 wall, 1,148 hand and 310 match states.
- Legal-action enumeration: 1,458 identical sets and 8,802 executable legal commands; 48 matching illegal-command rejections.
- All six hand phases and command types; 30 hand scenarios and four match scenarios.
- Retained conventional scoring: 304 cases and 294 independent decomposition oracle comparisons.
- Retained special recognition: 101 cases covering all 18 frozen special hands, including 309 separately qualified Green Goddess cases.
- Deterministic settlement: 176 payment comparisons; 34 actual settled hands in MJ-3.8, including a complete 31-hand, sixteen-rotation match.
- Final focused qualification: eight JavaScript and two Go tests passed. Forty retained checksums and eight new checksums verified; eleven dependency pins and ten fixture pins retained without restarting old suites.

Final gate: [run 50956628490](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50956628490). [MJ-3.9 structured evidence](../../../qualification/mj3-9/) and [consolidated machine-readable acceptance](https://github.com/abvhiael/420-integrated-v0.1/blob/f905cdd188c816cb21c2cf44e340cfe6a993f850/qualification/mj3/FINAL-ACCEPTANCE.json). Historical acceptance and archive records remain immutable. Counts are not additive across overlapping replays and previously qualified comparisons.

## Boundary of closure

This closes the rules-engine milestone only. Canonical states include hidden tiles and must not be exposed as client projections. Local gameplay UI and printable rules, AI, authenticated multiplayer and persistence, rooms/history/rematch, device acceptance, security/concurrency and production release remain in MJ-4 through MJ-10. No live deployment is claimed. Next milestone: MJ-4. No new tests initiated for the administrative closure.
