# PT-01 — Potopoly artwork inventory and publication integrity

Status: implementation committed; qualification outstanding; not merged or deployed.

Original inventory: ab130183c25fba9aa6921e44d7b0a6ecea743a4f. The 187 PNGs include board, wallpaper, logo, 16 tokens, 32 faces and back per deck, 29 numbered deeds (23 properties, four networks, two utilities), six denominations (1, 5, 10, 25, 100, 500), two buildings, 11 characters, two dice previews, six markers, 16 buttons, 15 decorations, 10 icons and five play aids.

Corrective commit ea14374b00add381177e868c4c16e8cbf84e0d59 replaces all 29 deeds, with original heading, illustration and pricing panels on uniform transparent 300 × 400 canvases. Independent repository tree readback matches all 187 pins and lengths, including 29 corrected deed blobs. All six currency images visually match their filename and denomination in both numbers and words. [Repository inventory readback](../../qualification/pt01/repository-inventory.json).

Runtime allowlist: 181 assets, 104271076 bytes. Six composite/sample/preview assets remain source-only. No gameplay, authentication, payment or economic changes. Existing frontend budgets remain unchanged; PT-01 has separately pinned artwork and registry budgets.

The candidate incorporates main a159c20c8ccd1c09f89af2fab1fb98a393525064, preserving newer 500 online publication changes. Remaining: full PNG decode/transparency/crop qualification; isolated art publication, full frontend build and static publication verification; evidence archive and readback; roadmap reconciliation, scoped CI controls and merge.
