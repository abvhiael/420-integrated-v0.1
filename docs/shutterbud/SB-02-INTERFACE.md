# SB-02 — Artwork, branding and responsive interface

Status: implementation candidate; exact-head qualification pending. No activation, no production publication, no provider requests.

The recovered owner-selected full-resolution artwork is Vintage ShutterBud Filmstrip Poster.png (1536×1024 RGB PNG, 3,614,557 bytes, SHA-256 dbf4e7fc1f2d4c958221a306a6974c33badbf4d97daa6fa8b7ddb6a392e88ce5). The original is preserved in the owner's Library; the repository contains a bandwidth-optimized 180×120 WebP derivative with transparent outer corners and the selected photographic composition intact. It is a badge, not a fully background-isolated wordmark. Separate transparent SVG icon, 32px favicon and typography-based wordmark are new derivatives inspired by the selected filmstrip. Three self-contained vector illustrations are explicitly labeled sample artwork, not actual user posts.

Visual system: warm photographic paper, forest green, amber and charcoal; darkroom mode uses charcoal-green surfaces, warm cream and amber. Georgia display, system sans-serif body and monospace labels, no external fonts. Desktop three-column contact-sheet layout, tablet two-column layout, mobile six-destination bottom navigation. Semantic landmarks, skip link, visible focus, current-route indication, touch-size controls, theme persistence, reduced motion, labels and disabled unavailable actions. Feed, Explore, Stories, Reels, Profile and Creator Studio are implemented as navigable interface previews. Sample gallery filtering and manual frame paging work locally. No playback, publishing, accounts or economic operations are claimed.

Build: node shutterbud/scripts/build.mjs /tmp/shutterbud-dist. Exact inventory, dimensions, transparent logo, asset budgets, computed SHA-256 manifests, deterministic output, inactive policy and restricted CSP. Publishable directory only; actual Cloudflare activation is not authorized. SB-01 policy and manifest unchanged. Browser qualification covers five viewport sizes, both themes, all six routes, filtering, frame navigation, overflow, local image loads and no external requests; screenshots and checksum evidence retained by scoped CI. SB-02 acceptance is limited to branding and interface architecture.

| Requirement | Candidate evidence |
| --- | --- |
| Selected logo | source provenance, optimized WebP |
| Independent branding | film-icon.svg, favicon.svg, wordmark.svg |
| Palette/type/components | styles.css |
| Responsive shells and navigation | index.html, app.mjs, styles.css |
| Six layouts | app.mjs |
| Light/dark and accessibility | theme, semantic controls, focus, reduced motion |
| Publication integrity | asset manifest, deterministic build, exact-head CI |

Closure requires actual successful browser and asset qualification, permanent archive/readback, acceptance and roadmap reconciliation, authorized merge. No broad or unrelated qualification.
