# CA-01 — Canasta artwork and rules foundation (BC-17)

Status: QUALIFIED AND CLOSED upon integration into main (2026-12-26). Foundation only; no gameplay activation.

203 uploaded PNGs, 13,687,947 bytes, pinned at b156c5bbabfb933e584021642a602abea77a89a5. Source inventory: all 64 card files 180 × 252; four decor sprites have peak alpha 250–253, valid partial opacity. No duplicate blobs. Twelve one-byte directory marker files are ignored, never published. Canonical source hash of sorted SHA-256 list: 5edb112d8e74b5a113f6c483e81bb39085d907dc6486bad68716689d12544176. Two incorrect printed indices and a player-icon edge sliver are corrected as build derivatives without modifying the approved source masters. Reference panels, sample melds, alternate cards/back and alternate crests are excluded from runtime; live values are dynamic. A uniform emerald back is selected. The publication verifier checks original bytes, dimensions, transparency, exact runtime derivatives and bounded size.

Canonical rules: [machine-readable immutable profile](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/bong-goggles/web/core/canasta-rules.js), including deck IDs, opening thresholds, all three configurations, special cards and discard restrictions, concealed exits, stock exhaustion and scoring. Based on [Pagat Classic Canasta](https://www.pagat.com/rummy/canasta.html). Digital choices explicitly identified in profile; no wagering, account or wallet required to browse. Three-player cap-collision and tie rules are digital choices; CA-02 tests must exercise them.

## Acceptance reconciliation

- Source inventory, card dimensions, transparency and 203 artwork checksums: PASS.
- Runtime publication of 177 assets and repaired derivatives: PASS.
- Two original foundation tests: PASS, retained from run 51894888826 without repetition.
- Potopoly catalogue regression: PASS (one corrective test in run 51899920267).
- Static publication qualification: PASS, 2,098 files on qualified source `0fa396c63e9229875fcb7841d544382fc6151c9d`.
- Original and corrective archives: PASS; all eight corrective checksums verified from committed Git objects and 11 remote blob identities reconciled. Archive-only run 51901745773; archive commit `8ab45c008298078380d762e1a3c90aa14254fa12`.
- Foundation rules and gated route rendering tested in Node; interactive browser gameplay is outside this milestone and remains gated for CA-03/CA-07.
- Integration preserves the separately qualified PT-06/PT-07 module allocations and CI branch exclusions. No repeated application testing; this integration is subject to exact-source evidence and diff verification.

CA-02 is tracked in the [engine acceptance register](CA-02-ENGINE.md); CA-03–CA-10 remain planned. BC-17 is not fully closed.

