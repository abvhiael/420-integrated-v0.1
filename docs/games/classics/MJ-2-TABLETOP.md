# MJ-2 — Mahjong tabletop and graphical interface

**Status: CLOSED — repository-level graphical tabletop and publication acceptance completed (2026-12-21).**

The four-seat presentation uses the approved wallpaper, official logo, exact MJ-1 artwork, player-relative orientation, individually accounted wall stacks, concealed opponent counts, local hand, exposed melds, separate flower/season/cannabis collections, chronological discards and dynamic score/turn/dealer indicators. Exposed, concealed and added kong views are distinct. Desktop room sidebar and responsive mobile stacking use external CSS; the 14-tile mobile rack wraps into two rows. Six action buttons use approved four-state artwork on larger displays and native text on small screens; Pass is a native styled control. Dialogs expose provisional illustrated rules, settings, 16 avatars, permitted history and leave confirmation. The preview is explicitly non-playable, all game actions fail closed without an upstream authority, and chat is disabled without an authorized adapter. No rule or faan decision is frozen here; live engine, multiplayer and final rules remain later milestones.

Integration: `/games/mahjong`, `/games/mahjong/table`, `/games/mahjong/play` (preview only) and `/games/mahjong/rules`. Table/play render without the social rail. The existing app shell and publishing budgets are extended only for MJ-2; previous game budgets are preserved. Same-route app refresh preserves current table selection and dialog state.

Implementation commit `a089825d442bc62ba5b1fa045a074ca5b58d7122`. Focused local qualification `node --test test/mahjong-tabletop.test.js`: 8/8 PASS. Exact tested file bytes were verified by their Git blob IDs. [Local qualification record](https://github.com/abvhiael/420-integrated-v0.1/blob/f905cdd188c816cb21c2cf44e340cfe6a993f850/qualification/mj2/LOCAL.json). Existing MJ-1 evidence remains applicable to unchanged artwork.

## Final acceptance register

| Gate | Result / evidence |
| --- | --- |
| MJ-1 unchanged artwork | PASS — 218 pinned PNGs; 13,153,444 compressed / 33,109,144 decoded bytes |
| Focused Mahjong unit tests | PASS — 8/8; source blobs unchanged from local evidence |
| Go comment-only publication transform | PASS — 2/2; source retained, published syntax verified, 149,616 / 151,552 bytes; original 148 KiB cap unchanged |
| Pinned Sharp 0.35.6, production build, shared publication | PASS — [run 50901484458](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50901484458), 1,371 files, 156,214,534 bytes |
| Chromium published table | PASS — seven viewports (1920×1080, 1440×900, 1280×720, 1024×768, 768×1024, 390×844, 320×640) |
| Browser action and chat adapter scenarios | PASS — draw, discard, chow, pung, kong, mahjong, pass, chat (8/8; non-production authority fixture) |
| Browser resource isolation | PASS — exact read-only indexer diagnostic receives non-authoritative unavailable fixture; unexpected requests and resource/CSP errors fail qualification |
| Evidence identity and integrity | PASS — [run 50909541556](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50909541556), independent archive job 157154412520, nine SHA-256 entries verified before and after Git archival |

Qualified build source `0a6f4571c0136ed82e64f2658ca86802266e4820`; final candidate `4a3d168aaef2e94a645fe3ff89a87cb2a9579b39`. Candidate only changes browser qualification harness and evidence relative to build-qualified source. Browser archive `1f20d5300114992ea1f75653e8ad1fd4bf3cb2d1`; [permanent evidence](../../../qualification/mj2/). Earlier failed attempts remain historical evidence, superseded by successful applicable gates. MJ-1 toolchain exception is resolved.

Main baseline `8ffcaa2cb2cadf8dc37599bf4f00e03acbe81224`: 43 intervening commits reconciled without overlapping edits or unexpected frontend differences. Only qualified candidate files, verified archive blobs and administrative closure records are integrated. The isolated runner branch is not merged. This closure qualifies the preview and adapter controls, not live rules-engine adjudication, authenticated multiplayer, or production deployment. MJ-3–MJ-10 remain separate milestones. No qualification rerun is required for archival or closure.
