# TB-09 — Browser, responsive layouts and accessibility

Status: QUALIFIED AND CLOSED (PR #1887 merged). Baseline: TB-08 formally closed at `85b6f0960be3cc6b985819dda23ff5fb5c8ae84e`. Production remains locked until TB-11.

Qualify the real restricted local and authenticated multiplayer routes, retaining TB-05, TB-06 and TB-08 evidence rather than repeating rules, AI or backend qualification. Initial matrix: Chromium, Firefox and WebKit, desktop 1440×960, tablet 768×1024, phone 390×844 and narrow 320×700. Capture layout screenshots, keyboard operation, named controls, scorecard semantics, focus restoration, reduced-motion behavior, chat polling focus and browser runtime errors. Native fullscreen and assistive-technology behavior require explicit qualification; automated role checks alone do not establish WCAG conformance or real screen-reader usability.

Initial presentation-only corrections: descriptive card labels, semantic partnership score headers, keyboard skip link, retained selected-card/chat focus, deduplicated status announcements, minimum interactive control height and reduced-motion styles. No change to game rules, score authority, authentication or production gates.

Acceptance remains pending until the browser matrix, remaining accessibility scenarios, permanent evidence, scoped integration and formal closure are verified. TB-10 security/parity/endurance and TB-11 release are excluded.

## Supplemental qualification

Initial run 52351194725 passed 24 layout scenarios. Upload referenced an incorrect directory; no artifacts were created. Preserve original job logs, recapture screenshots without repeating the layout assertions, qualify fullscreen and browser semantic accessibility trees, and probe real Linux AT-SPI in Chromium. No human screen-reader or complete WCAG conformance claim.

## Final technical qualification

[Original layout run #52351194725](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52351194725): 24 layout scenarios passed. [Supplemental run #52358407593](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52358407593): native fullscreen and semantic accessibility passed on all three engines; Chromium local and online AT-SPI passed. [Archival and independent readback #52366832425](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52366832425) verified all three archives and 47 member checksums. [Permanent receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/2ca1f18c7288355e2b7ea146c9147a81771aa64b/qualification/tb09/final/RECEIPT.json). Original screenshots were unavailable due to the original upload path; supplemental screenshots retained. No complete WCAG or human screen-reader claim. Production locked until TB-11.

## Formal closure

[PR #1887](https://github.com/abvhiael/420-integrated-v0.1/pull/1887) merged at [fb25b0d](https://github.com/abvhiael/420-integrated-v0.1/commit/fb25b0dd3fd5337b0fc59dacf683f20fdaa837ed); exact-source integration verified all 57 paths, three ZIPs and 47 member checksums; 31 PR workflows skipped and 163 unrelated jobs excluded by the exact-source gate. [Documentation qualification #52373282590](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52373282590) and all three scoped integration checks passed. [Closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/main/qualification/tb09/closeout/RECEIPT.json). TB-10 is next; production remains locked until TB-11.
