# GO-1 artwork remediation and visual review

Scope: 72 existing sprites and one wallpaper. No logo has been supplied. Closure remains open until the separate approved logo is available and qualified.

Original qualification run 50433424489 failed on button-secondary-normal.png (no pixel reached alpha 255). The complete 73-file local audit found four affected files. The four corrected PNG blobs were generated from exact original repository binaries with source SHA-256 checked against the original local artwork. Only alpha values were normalized to the original maximum; RGB, dimensions and fully transparent pixel counts were preserved. PNG chunk CRCs and decoded pixel round trips were checked before creating the replacement blobs. The four files have 7153/15456/15647/28270 fully transparent pixels and 2/1/1/1 fully opaque pixels respectively.

Original board and wallpaper were visually inspected; stone composite was inspected against the exact pinned board. Board has 19 equally spaced horizontal and vertical lines, 361 intersections, nine star points at D/Q/K and rows 4/10/16, and coordinate labels A–T excluding I and 1–19 on both edges. The wallpaper is an unobstructed Japanese lounge with no gameboard, stones, logo or interface. Black and white stones are distinct at intersection spacing. The 72-sprite contact sheet was reviewed; some decorative crop fragments are visible, to be refined before using those decorative assets in the interface.

The ten earlier successful workflows are retained unchanged. No unrelated workflow was manually restarted. The dedicated workflow validates strict transparency, both hash pins, inventory, decoded and compressed budgets, board geometry, stone center color, and publication byte identity. Evidence is generated and checked by SHA-256. The missing logo is reported separately; no unapproved substitute is introduced.

This record is implementation evidence, not a claim of a successful CI run.
