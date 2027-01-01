# BAC-02 — Artwork reconciliation and qualification (ACTIVE)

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

## Remaining acceptance

- Verify PNG signatures, decode, transparency where required, dimensions and canonical character/rank/suit identity; preserve the approved logo and wallpaper.
- Reconcile filename-to-artwork mappings and missing or misaligned decorative and icon assets; preserve 52 faces, eight backs and 25 avatars.
- Qualify controls, panels, chips, history and outcomes; establish selectable table colours and deterministic asset registry/checksums.
- Qualify affected artwork publication and actual browser rendering; archive evidence, reconcile main, merge and verify closure. No unrelated game suites or runtime activation.
