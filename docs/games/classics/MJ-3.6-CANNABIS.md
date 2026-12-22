# MJ-3.6 — Exclusive cannabis tile mechanics

**CLOSED — cannabis lifecycle qualification, permanent archival and repository integration (2026-12-21 Saskatchewan local date).**

Frozen ruleset blob d93a159a74e08ced2f2595b3838f1f449df022a3 is unchanged. One physical copy each of special-leaf, special-bong, special-jar and special-bud; existing registered tile-special-*.png artwork is unchanged. The shared bonus ownership zone is authoritative; the derived cannabis collection exposes only these four IDs, returns a copy, and does not introduce duplicate mutable state. The deal and draw paths already automatically expose bonuses and recursively replace them at the rear; no special bonus can be discarded, claimed, used structurally or moved into a meld. New hands construct fresh ownership from the new wall.

Both authoritative transition paths now enforce permanent same-seat cannabis ownership and reject fabricated acquisition from outside newly consumed wall positions. This is a transition invariant, not an assertion that a client-provided snapshot is trustworthy. Scoring remains one faan per distinct cannabis tile, with frozen exclusive-high/fixed-limit exclusions and Green Goddess requirements. Four bonuses alone do not win. Existing score and wall sources are unchanged; their direct qualification remains applicable. Only focused cannabis tests and directly affected hand transition regressions run. No live deployment or UI changes.

## Final acceptance register

| Requirement | Result |
| --- | --- |
| Four unique physical cannabis tiles and registered artwork | PASS |
| Automatic exposure, derived collection and recursive replacement | PASS |
| Discard, claim, meld and pair exclusions | PASS |
| Immutable same-seat ownership and fabricated acquisition rejection | PASS |
| Fresh-hand collection reset and replacement-wall exhaustion | PASS |
| One faan per cannabis tile; four alone cannot win; Green Goddess preserved | PASS |
| JavaScript cannabis qualification | 7/7 PASS |
| Go cannabis qualification | 2 top-level tests, 8 total PASS entries including subtests |
| Exact JS/Go lifecycle parity | 6 scenarios; 266 identical states and 9 matching rejections PASS |
| Dependent hand regression | 13 JS tests; 19 Go PASS entries; 16 scenarios; 842 identical states and 11 matching rejections PASS |
| Dependent special-hand transitions | 3 JS tests; 5 Go PASS entries; 4 scenarios and 19 identical states PASS |
| Frozen ruleset, wall and scoring modules unchanged | PASS |
| Permanent archive and independent checksums | 14/14 PASS before and after archival |

Candidate `540dca35c5c287250fc76a0372778d2743ba6be2` qualified in [run 50944092136](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50944092136). Archive job 157267832941 independently verified evidence and repository readback at `0b47802614b95a0fb6294452aef59a15b64570c1`. [Permanent evidence](../../../qualification/mj3-6/).

Main baseline `ded80ce714f611c1158653b34e4e5cf1ffaf041a` includes seventeen intervening DOOBR RM09 and SmokeSignals SS-05 commits; reconciliation found no overlapping changes or unexpected differences in the relevant frontend, Go service, Go module or frozen specification. Exact qualified source and evidence blobs are integrated, excluding the isolated runner tree. Prior unchanged wall and scoring qualification remains applicable. Closure concerns the assigned cannabis lifecycle and directly affected transitions only; later rules-engine milestones and live integration remain separate. No implementation tests restarted for closure.
