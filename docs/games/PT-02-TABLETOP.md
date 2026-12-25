# PT-02 — Potopoly catalogue, route and tabletop foundation

Status: IMPLEMENTED; exact-source Chromium and publication qualification pending. No gameplay or multiplayer activation.

- Catalogue: Potopoly logo, existing originals group, planned status, wallet-free public link.
- Dedicated published routes: /games/potopoly/ and /games/potopoly/table/. Existing SPA direct screens remain gated and link only to the preview.
- Actual approved board and wallpaper, responsive full-page shell, two-to-six dynamic local preview player panels, distinct token selector, names, inactive cash and turn indicators, approved button art, deck backs, bank and Chill Zone.
- Gameplay controls and room chat remain disabled; no match engine, storage of match state, wallet, room or network calls.
- Native fullscreen with viewport fallback, accessible rules dialog, printable rule overview. Unspecified rule values are not invented; later canonical rules qualification remains required.
- PT-01 source artwork and manifest are unchanged. Existing static limits retained, with bounded PT-02 code and catalogue allocation.

Acceptance requires focused unit tests, exact published shell identity and actual frontend build/static qualification, plus five Chromium configurations for catalogue link, artwork, responsive layout, seat changes, fullscreen, rules and print, gated controls, and zero preview API requests. Catalogue browser fixture renders the real catalogue without live external services. No physical-device or production deployment claim.
