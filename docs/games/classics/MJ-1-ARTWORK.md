# MJ-1 — Mahjong artwork and publication

Source inventory: 218 PNGs (47 tile images, 169 UI/avatar/decorative images, wallpaper and official logo). The nine existing placeholder files named `a` are source-only and never published.

All 218 original Git blob identifiers were reconciled with the delivered artwork archives before corrections. Eleven corrected assets are pinned in the new manifest: four complete player cards with sample names/scores removed, five correctly assigned status/room strips with sample variable values removed, and two isolated avatar frames. All 16 selectable avatars and all tile identities remain present. The 47 tile assets use 160 × 208 pixels. The wallpaper is opaque; other images require actual transparency and visible content. Static UI labels are artwork only; MJ-2 will render names, scores, room names, wall counts, round and turn values as live DOM data, never infer values from an image.

The official logo is registered for the catalogue and the canonical wallpaper path is exported. Mahjong remains non-playable until its later acceptance stages.

Publication verifies exact nested allowlist, bytes, Git blobs, SHA-256, PNG decode, dimensions, alpha, unique digests and separate compressed (16 MiB) / decoded (64 MiB) budgets. The full build publication and published static verification use the same pinned contract; other game budgets are unchanged.

Focused command: from `bong-goggles/web`, run `node scripts/qualify-mahjong-art.mjs`. Evidence: `qualification/mj1/`. Qualification/closure status remains OPEN until the actual command passes and evidence is independently read back. Do not trigger unrelated workflows or declare MJ-1 closed from this document.
