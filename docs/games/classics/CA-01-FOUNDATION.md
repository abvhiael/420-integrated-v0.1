# CA-01 — Canasta artwork and rules foundation (BC-17)

Status: IMPLEMENTATION CANDIDATE — not yet qualified or merged. No gameplay activation.

203 uploaded PNGs, 13,687,947 bytes, pinned at b156c5bbabfb933e584021642a602abea77a89a5. Source inventory: all 64 card files 180 × 252; four decor sprites have peak alpha 250–253, valid partial opacity. No duplicate blobs. Twelve one-byte directory marker files are ignored, never published. Canonical source hash of sorted SHA-256 list: 5edb112d8e74b5a113f6c483e81bb39085d907dc6486bad68716689d12544176. Two incorrect printed indices and a player-icon edge sliver are corrected as build derivatives without modifying the approved source masters. Reference panels, sample melds, alternate cards/back and alternate crests are excluded from runtime; live values are dynamic. A uniform emerald back is selected. The publication verifier checks original bytes, dimensions, transparency, exact runtime derivatives and bounded size.

Canonical rules: [machine-readable immutable profile](../../../bong-goggles/web/core/canasta-rules.js), including deck IDs, opening thresholds, all three configurations, special cards and discard restrictions, concealed exits, stock exhaustion and scoring. Based on [Pagat Classic Canasta](https://www.pagat.com/rummy/canasta.html). Digital choices explicitly identified in profile; no wagering, account or wallet required to browse. Three-player cap-collision and tie rules are digital choices; CA-02 tests must exercise them.

Acceptance remains pending exact-source verification, browser/rendering, permanent archival, independent archive readback and merge. CA-02–CA-10 remain planned.
