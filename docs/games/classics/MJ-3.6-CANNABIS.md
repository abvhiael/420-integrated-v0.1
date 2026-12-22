# MJ-3.6 — Exclusive cannabis tile mechanics

**OPEN — implementation committed; qualification pending.**

Frozen ruleset blob d93a159a74e08ced2f2595b3838f1f449df022a3 is unchanged. One physical copy each of special-leaf, special-bong, special-jar and special-bud; existing registered tile-special-*.png artwork is unchanged. The shared bonus ownership zone is authoritative; the derived cannabis collection exposes only these four IDs, returns a copy, and does not introduce duplicate mutable state. The deal and draw paths already automatically expose bonuses and recursively replace them at the rear; no special bonus can be discarded, claimed, used structurally or moved into a meld. New hands construct fresh ownership from the new wall.

Both authoritative transition paths now enforce permanent same-seat cannabis ownership and reject fabricated acquisition from outside newly consumed wall positions. This is a transition invariant, not an assertion that a client-provided snapshot is trustworthy. Scoring remains one faan per distinct cannabis tile, with frozen exclusive-high/fixed-limit exclusions and Green Goddess requirements. Four bonuses alone do not win. Existing score and wall sources are unchanged; their direct qualification remains applicable. Only focused cannabis tests and directly affected hand transition regressions run. No live deployment or UI changes.
