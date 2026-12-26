# PT-14 — Browser, device and performance qualification

**QUALIFIED AND CLOSED — effective upon verified integration into main, 2026-12-26. Restricted acceptance only.**

Scope: desktop, tablet, mobile board layout and independent 100/150/200% board zoom; keyboard operability; full/automatic/low rendering profiles; reduced motion; bounded backing stores and textures; worker-based local AI with one public observation and one pending decision, trusted main-thread command/dice validation; retained canonical rules, jackpot ledger and authenticated recovery. The immutable canonical financial journal remains intentionally durable and is not truncated to fabricate constant memory; the browser test assesses retained heap and DOM across repeated long matches after GC.

Qualification: Chromium primary (desktop 1440×900, tablet 768×1024, mobile 390×844 and reduced-motion 320×640), narrow final Firefox and WebKit compatibility smoke; authenticated Chromium online display using real PostgreSQL-backed service; exact Potopoly publication, runtime resource bounds, worker parity and long-match evidence. Dice target is 60 FPS where supported. The original Chromium frame-rate threshold assertion passed before the Firefox startup failure; the numeric frame-rate sample was not persisted because the combined browser report was interrupted. No device-independent 60 FPS guarantee is asserted.

No production activation, live migration or unrelated app qualification.

## Final acceptance and qualification

| Acceptance area | Disposition |
|---|---|
| Desktop, tablet and mobile layouts | Passed four local Chromium viewport configurations; three authenticated Chromium configurations; final Firefox and WebKit mobile smoke |
| Board zoom and accessibility | Fit/150/200% zoom, keyboard roll and reduced motion passed |
| Dice performance | Original Chromium threshold assertion passed; exact numeric sample not retained |
| Low-quality rendering | 627×627 board backing store, 75% pixel reduction; automatic device detection unit qualification passed |
| Large jackpot | $168,000, 7,500 notes, 32/48 stacks, 48,896 retained cash texture pixels; exact inventory in full and low rendering |
| Worker AI | Deterministic classic worker generated from unchanged canonical engine and policy; 40 decisions per Chromium, Firefox and WebKit, 120 total, exact command/state parity |
| Long-running matches | Three six-seat sessions, 151 commands each; retained heaps 2,827,448 / 3,000,504 / 2,990,136 bytes; zero retained workers after teardown; bounded measured DOM/listeners |
| Artwork | 181 assets, 104,869,902 bytes; original 24 module publication checks passed; canonical corrective worker bundle 56,084 bytes verified |
| Authenticated multiplayer | Real PostgreSQL-backed Chromium display, keyboard command and revision advance; zero errors, missing or outside requests |

Original [run 52012760557](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52012760557), source `c11208707e722a67b4d2e1ede1dd30ae445ed1da`, [permanent archive](../../qualification/pt14/run-52012760557/): 15 independently verified checksums. Its overall failure was Firefox module-worker startup; successful Chromium, jackpot, endurance, unit, artwork and authenticated display groups retained. Initial invalid workflow run 52012653679 executed zero jobs. Corrective [run 52014746589](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52014746589), exact source `f50619b17ffe76d95ef7f8456550f6293d526b9a`, [permanent archive](../../qualification/pt14/run-52014746589/): 10 independently verified checksums, both qualification and archival jobs successful. Artifact 17937059078 digest sha256:79bc8f140662dd58768c34356db2d4bcb54b53a6825e0c2b529db62b5cb350fe. Total 25/25 independently matched. Original numerical FPS sample unavailable; finite endurance results do not prove indefinitely constant memory, and durable ledger growth is expected. No live physical device or production deployment assertion.

## Integration and CI disposition

Exact concurrent main baseline `cc20477b87bd7829b66ff702515f9967be4cade5`; 47 concurrent changed paths, no overlap with the 51 PT-14 paths. All 50 non-administrative branch blobs preserved byte-for-byte; canonical engine and server authority unchanged. Closeout uses the established [skip ci] [CF-Pages-Skip] evidence-only convention after exact-source qualification. Main is unprotected and the mandatory qualification ruleset is disabled; no protections modified. Prior external Cloudflare Workers checks were outside GitHub Actions control; no deployment asserted. Production activation remains gated. Closure effective only after verified merge to main.
