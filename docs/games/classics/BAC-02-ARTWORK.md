# BAC-02 — Artwork reconciliation and qualification (QUALIFIED; closure on verified integration)

BAC-01 closed: [verified closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/1ab964068d479e569d0c0f9abf93e112afed3c71/qualification/692117a515b20664ad0b1fc59e0fe38cf46fdfc3/bac01-closure/receipt.json). Inventory baseline: `d8527be4edb0a7c89128964cd99d1ab6879ff90c`. The existing planned catalogue entry and owner-approved visual identity remain unchanged.

## Initial source inventory

| Category | PNG count |
| --- | ---: |
| Logo and wallpaper | 2 |
| Avatars | 25 |
| Buttons | 20 |
| Cards (fronts and backs) | 60 |
| Chips | 7 |
| Decor | 16 |
| History | 8 |
| Icons | 21 |
| Outcomes | 5 |
| Panels | 7 |
| Total | 171 |

Ten additional one-byte files named `a` are present in the asset root and nine category directories. They are not PNGs; exclude them from runtime registration and reconcile their disposition during artwork cleanup. Counts are Git tree observations only, not binary or visual qualification.

## Qualification scope

- Verify PNG signatures, decode, transparency where required, dimensions and canonical character/rank/suit identity; preserve the approved logo and wallpaper.
- Reconcile filename-to-artwork mappings and missing or misaligned decorative and icon assets; preserve 52 faces, eight backs and 25 avatars.
- Qualify controls, panels, chips, history and outcomes; establish selectable table colours and deterministic asset registry/checksums.
- Qualify affected artwork publication and actual browser rendering; archive evidence, reconcile main, merge and verify closure. No unrelated game suites or runtime activation.

## Qualification outcome

171 uploaded PNGs reconciled to 172 source PNGs; 37 filename mappings corrected, the missing icon restored, ten one-byte marker files removed. The publisher produced and verified 177 runtime PNGs, including five distinct felt options. All 60 cards are 120 × 192 pixels; all 25 avatars are 112 × 112 pixels. Chromium, Firefox and WebKit passed at three viewports each (531 image checksum verifications; no browser errors or overflow). Original approved logo and wallpaper bytes preserved.

- [Passing exact-source run](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53160406950) at `de5873f5cc7e17071473c9a4d41bfee6987e2356`.
- [Original qualification ZIP, inventory and SHA-256 member manifest](https://github.com/abvhiael/420-integrated-v0.1/tree/10009e39cf83d7433ae7f326d96bdc372ad1d83f/qualification/de5873f5cc7e17071473c9a4d41bfee6987e2356/bac02-original-artifact).
- Isolated artwork publisher and preview only; shared production build, playable game and live deployment remain later milestones.

Closure is effective only after the exact integration candidate has passed applicable integration and documentation gates, been merged, and been independently verified.
