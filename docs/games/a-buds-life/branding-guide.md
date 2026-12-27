# A Bud's Life — GFX-02 branding specification and usage guide

**Status:** Source inventory and identity reconciliation; production acceptance pending.

**Canonical title:** A Bud's Life. **Tagline:** Life happens. Roll with it.

## Identity

Primary identity is selected moodboard design 16: red hand-lettered title, vintage camper van, winding road, purple mountains and sunrise. Do not substitute alternate lettering for the primary title lockup. Use the exact primary PNG as a separately composited layer, not regenerated text.

Alternate identifiers 02, 07 and 20 refer to generation order and intended moodboard references. The uploaded source compositions are not faithful reproductions of the selected concepts; retain their exact bytes as source candidates, not approved concept-faithful masters. Alternate use requires final artistic acceptance. The original UUID was the first generated alternate; the two other files were displaced by one position. The source verification receipt records the corrected identity and original blob for each file.

## Technical production requirements

- Logo masters: 2048 × 2048, straight-alpha RGBA PNG, explicit sRGB, 8-bit, fully transparent background, visible art with opaque samples, at least 32 px clear canvas margin. Preserve aspect ratio, no stretching, no unintended clipping. Any resampling is a derived export; never represent interpolated pixels as native detail.
- Wallpaper master: 3840 × 2160, RGB or fully opaque RGBA PNG, explicit sRGB. Preserve aspect ratio and safe zones; record any crop and source provenance. Current corrected scene contains Spin the Leaf in place of dice but uses the wrong title emblem. Replace the embedded title using the exact selected primary identity; final visual review required.
- Current PNG originals are retained with their actual native dimensions. Do not mislabel untagged or undersized originals as accepted masters. Record original and derivative hashes, transformation version and visual evidence before accepting a derivative.
- Readability: keep lettering unobstructed; use exact title as accessible text, avoid duplicate spoken labels, preserve visible keyboard focus in later UI implementation. At small display sizes use accessible plain-text fallback rather than an illegible decorative lockup. Do not treat an illustration of the spinner as rules or component specification; GFX-35 owns exact 1–10 values and component geometry.

## Usage boundary

Primary logo for game title and approved game branding; alternate identities only after approval for promotional/context-specific use. Keep the title-screen wallpaper separate from interactive menu text and controls. No catalogue activation, new gameplay, runtime allowlist entry, deployment or publication rehearsal in this milestone.

## Qualification

All five original PNGs were decoded, visually reviewed and SHA-256 matched independently against their exact uploaded Git blobs. See `qualification/abl-gfx02/source-verification.json` for the actual source records and unresolved production requirements. Original PNGs remain source-only until the final approved masters have been produced and qualified. Existing Word Salad, Potopoly and unrelated shared regression failures are excluded from GFX-02.

## Local master export and source retention

The five original PNGs are preserved under `archive/revisions/branding/` using their exact Git blobs. Five technically checked, explicitly sRGB, exact-size local candidate exports exist; the title wallpaper now composites the actual primary PNG over a newly generated clean backdrop. These are derived exports, not native higher-resolution source originals. Their repository binary upload is blocked by the observed connector transport failure; do not list the local exports as published or production-approved. See `qualification/abl-gfx02/local-master-candidates.json` and `qualification/abl-gfx02/ci-path-filter-preflight.json` for precise hashes and scope dispositions.
