# A Bud's Life — GFX-02 branding specification and usage guide

**Status:** GFX-02 formally closed. Five original branding masters approved at native resolution and integrated into main.

**Canonical title:** A Bud's Life. **Tagline:** Life happens. Roll with it.

## Approved identity

Primary design 16: red hand-lettered title, vintage camper van, winding road, purple mountains and sunrise. Use the exact primary PNG as principal branding. Alternates 02, 07 and 20 are the actual uploaded designs explicitly accepted by the user; numbers are stable variant identifiers, not claims of moodboard equivalence. The existing title-screen scene is accepted by delegated reviewer; its embedded alternate 02 lettering is an approved exception. Spin the Leaf is visible, illustrative only.

## Approved masters

| Asset | Native dimensions | Format |
|---|---:|---|
| `abl-logo-primary.png` | 1254 × 1254 | RGBA PNG |
| `abl-logo-alternate-02.png` | 1536 × 1024 | RGBA PNG |
| `abl-logo-alternate-07.png` | 1536 × 1024 | RGBA PNG |
| `abl-logo-alternate-20.png` | 1536 × 1024 | RGBA PNG |
| `abl-wallpaper-title-screen.png` | 1672 × 941 | RGB PNG |

The D07 targets (2048 × 2048 logo and 3840 × 2160 wallpaper) remain general targets. Only the five exact original blobs have asset-specific approval to retain native dimensions and original encoding/alpha/edge characteristics. The originals are untagged; no explicit sRGB profile is asserted. Four logos have transparent pixels; three alternates have maximum alpha 254. Preserve native bytes and aspect ratios. Supply clear space in layout or separately qualified derivatives if necessary. No artificial upscaling is required. Retained archive copies are source-only; historical local normalized exports are superseded and not published.

## Usage and accessibility

Use the primary identity for the principal game logo, alternate designs for promotional/contextual use including the approved wallpaper. Keep title and controls readable; preserve aspect ratio and avoid clipping. Provide accessible text “A Bud's Life” and “Life happens. Roll with it.” where presented, avoid duplicate spoken labels, provide plain-text fallback for small decorative text. GFX-35 owns mechanical spinner values 1–10 and component geometry; GFX-36 owns interface rendering. No catalogue activation, gameplay, runtime allowlist entry, deployment or publication rehearsal here.

## Qualification

The five original PNGs passed full pixel decoding and independent SHA-256 verification against their uploaded Git blobs. Native approval and immutable-source readback are recorded under `qualification/abl-gfx02/final/`; preserve historical source, derivative and CI evidence unchanged. Word Salad, Potopoly, unrelated catalogue, backend, auth, blockchain and deployment suites are out of scope.
