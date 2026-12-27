# PT-08 — Token movement and property visualization

**Status: QUALIFIED AND CLOSED, effective on merge into main (2026-12-26).**

## Scope

Snapshot-driven isolated tabletop preview. Six seat colours, 16 approved token choices, canonical 40-space clockwise/reverse traversal, distinct stack positions, rules-directed Lockup entry/release, colour-coded property ownership, Grow Room and Cannabis Complex sprites, mortgage markers, property inspector and reduced-motion settlement. The renderer validates the committed command/result against the canonical engine; it does not decide the destination or own game state. Staged preview controls demonstrate legal transitions; no live match, authenticated multiplayer, wallet or production activation is claimed.

| Acceptance | Evidence | Result |
|---|---|---|
| PT-08.1 Approved board and token inventory | 19 unchanged artwork identities; all 16 token options | PASS |
| PT-08.2 Exact movement | 3,200 clockwise/reverse paths, 1,440 canonical dice outcomes, 28 movement-card scenarios | PASS |
| PT-08.3 Stack separation and seat colours | Six distinct slots across 40 spaces and cross-space checks | PASS |
| PT-08.4 Lockup and transfers | Entry, doubles, release, forced bail and delayed debt settlement | PASS |
| PT-08.5 Property visualization | 29 inspector entries; ownership, Grow Room, Cannabis Complex and mortgage transitions | PASS |
| PT-08.6 Responsive presentation | Four Chromium configurations, rendered pixels, property centres clear, zero browser errors | PASS |
| PT-08.7 Reduced motion and retained presentation | Reduced-motion settlement, dice and currency smoke | PASS |
| PT-08.8 Evidence integrity | 37 exact-source checksums passed in qualification; eight independently recomputed archive checksums; permanent repository readback passed | PASS |
| PT-08.9 Integration and closure | Preserve CA-01 additions, exact Potopoly source and evidence, both roadmaps reconciled | Effective on main merge |

## Qualification

- [Run 51907943658](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51907943658): both qualification and archive jobs passed; eight automated groups, zero failures.
- Qualified source `59ff9eaef87cac614716cb8491448e2401c2f834`; original base `ac15c0730705bf29886ca763a9ed3f061246e080`.
- Desktop 1440×900, tablet 768×1024, mobile 390×844, small mobile 320×640 reduced-motion; all passed, zero browser errors.
- Permanent [evidence archive](../../qualification/pt08/run-51907943658/), archive commit `c226234f95c35a488e68a199739e293c03a35978`. Artifact 17896855281, SHA-256 `8f3c2ea69a7ff9675a6add99c698d4bb5d1b7761e3ebeb90320d41f6baa96089`.
- 37 source checksums passed on the exact qualified commit. Eight archive-member SHA-256 values were independently recalculated and matched; archive workflow verified remote readback.
- PT-05 canonical accounting, PT-06 dice and PT-07 currency remain unchanged; no previous application suites rerun.

## Integration reconciliation

CA-01 advanced main to `49d73e6f5af5d9f39c8d76cbbaa4afac1bfca220` while PT-08 qualified. The shared web workflow is the newer CA-01 version with only the qualified PT-08 branch exclusion inserted. The shared publication verifier is the newer CA-01 version with only the qualified PT-08 module-budget map line inserted. The newer build script is retained unchanged: its five CA-01-only additions do not alter the Potopoly routes, source copy or headers. All other 35 qualified source/asset entries retain exact blob identities. Both roadmaps preserve CA-01 entries. See [integration record](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt08/INTEGRATION.json). No full integrated build or redundant application rerun is claimed; publication configuration was reconciled by exact-source inspection. No production release is authorized by this closure.
