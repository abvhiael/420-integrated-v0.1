# PT-01 — Potopoly artwork inventory and publication integrity

Status: IMPLEMENTATION CANDIDATE; NOT QUALIFIED, NOT MERGED, NOT DEPLOYED.

Source inventory checkout: ab130183c25fba9aa6921e44d7b0a6ecea743a4f. Located 187 PNGs, including the board, wallpaper, logo, 16 tokens, 32 faces and back per deck, 29 numbered deeds (23 properties, four networks, two utilities), six currency denominations (1, 5, 10, 25, 100, 500), two buildings, 11 characters, two dice previews, six markers, 16 buttons, 15 decorations, 10 icons and five play aids.

The two approved original deed master sheets were recovered. Existing deeds 26, 28 and 29 have visibly clipped top headings; the corrected set of all 29 was re-extracted with the entire artwork retained on 300 × 400 RGBA canvases. Local decode, transparent safety margins, contact-sheet visual review and ZIP integrity passed. The manifest intentionally pins the corrected files, not the known defective upload. The original Git blob identities are preserved as legacyBlob. Replacement binary upload and independent exact-checkout verification remain outstanding. Do not merge or publish this candidate while those pins are unresolved.

Runtime allowlist: 181 PNGs, 104271076 bytes. Dice previews and composite/sample reference artwork remain source-only; no gameplay, dice physics, rules, authentication, payment, or economic changes. Wallpaper and logo are exact source PNGs. Existing frontend budgets remain unchanged; Potopoly has a separate pinned art budget and a 16 KiB registry budget.

Qualification command (from bong-goggles/web after npm ci): node scripts/qualify-potopoly-art.mjs. This verifies only the Potopoly source and isolated publication. After replacement binaries and scoped qualification, run the existing static build and verifier for integration; do not run unrelated game, backend, auth or ResourceProtocol suites. Do not create a PR until dependency-aware CI restrictions and asset acceptance are established. No success or archive claimed in advance.
