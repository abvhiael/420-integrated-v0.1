# HSM-UX01 — isolated demonstration marketplace
12 fictional merchants and 72 illustrative nonregulated products. The showcase is static and never imports canonical SDK, Wallet, checkout or API code. In an unconfigured public build only, the showcase replaces the root landing page; public.html remains the canonical marketplace. Approved-manifest builds keep the canonical root; demo.html is an explicit preview in either build. The original HSM-R16 freeze remains historical, not qualification of this new frontend revision.
Artwork upload: add 72 product PNGs under assets/products/ and 12 merchant PNGs under assets/merchants/, plus assets/hero.png. Filenames are authoritative in catalog.js. Missing artwork is visibly marked, never substituted with a different product. Do not merge or deploy until all 85 files pass the artwork publication gate and targeted browser/desktop/tablet/mobile qualification. Run node --test commerce/web/showcase/catalog.test.js. No fake reviews, purchase or checkout.

Targeted browser qualification: install the existing commerce/web locked dev dependencies, then run `node commerce/web/showcase/browser.mjs` after the artwork gate. It tests the static demo only at 1440, 768 and 320 pixels. No application/service/contract suites are required for the demonstration preview itself; integration with the existing build needs separate scoped verification.

## Uploaded artwork reconciliation
All 12 merchants and 72 products retained as counts. The fictional product selection was aligned with the uploaded visual subjects; no real inventory changed. Two filename mismatches corrected, seven fictional product records aligned (including the general store gift set), and 12 selected UI icons published. Only the manifest-listed artwork is copied to dist; alternates, review-only and composite screenshots are retained in source, not deployed. Browser qualification now exercises the built dist output. Original R16 evidence is untouched. No PR until trigger isolation is checked.
- independent-music-zine → forest-sunset-tote
- canvas-market-bag → woodland-lifestyle-gift-set
- woodland-gift-box → matches-jar
- field-sketchbook → note-card-box
- cotton-tea-towels → cotton-tea-towels
- macrame-wall-hanging → wall-hanging
- mini-gallery-set → incense-dish
- trail-cap → trail-thermos
- oak-keepsake-box → wall-shelf

## Public Worker publication
Repository implementation merged in PR #1824 at `2141cdf4ed1ed1b41d6df0e39880603f085baa49`. All four integration scope checks passed; 56 unrelated jobs skipped. The existing public Worker is `highstreet`, serving `https://highstreet.420integrated.org/`; do not confuse it with the separate approved-manifest Pages testnet configuration. The unconfigured build publishes the fictional showcase at the root and `/demo.html`; canonical entrypoints remain available. GitHub merge is not Cloudflare deployment evidence. The dashboard showed production builds disabled, with the previous live deployment approximately one month old. This documentation-only publication reconciliation is also a fresh watched-path push to `main` for the existing Git integration after builds are enabled. No new qualification suites are required or requested. Verify the actual Cloudflare build/deployment and live content before closing external publication.
