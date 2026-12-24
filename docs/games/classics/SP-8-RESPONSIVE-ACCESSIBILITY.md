# SP-8 — Responsive layout, accessibility and browser qualification

Status: QUALIFIED and CLOSED — integrated into main, 2026-12-24 (Saskatchewan local date).

## Scope

The SP-2/SP-4/SP-6/SP-7 shared tabletop is retained, along with all prior canonical game rules, secure dealing, local persistence, AI, account/session authority, online synchronization, social features and completed-hand records. This step changes presentation and interaction only. It does not activate production online play or revisit the deferred 420ID HTTP 503.

The complete human hand is a non-overlapping grid: thirteen columns on sufficiently wide desktop layouts, seven columns for tablets, six on mobile and five at the smallest supported width. Every face retains its original registered art and receives a high-contrast readable rank/suit index. Concealed card backs remain concealed and reflow into non-overlapping compact grids; each opponent hand announces its count without repeating thirteen identical descriptions. Completed trick and original-hand reviews receive visible indices and narrower responsive grids. Desktop retains the full scoreboard/sidebar; native information-panel disclosures and a keyboard-accessible group toggle let tablet/mobile users collapse and reopen the panels. Individual disclosure state persists across game updates, and online chat draft and social panel DOM remain outside tabletop refresh replacement.

Touch targets are at least 44 CSS px for actionable controls in the supported matrix; bidding uses a responsive 14-option dialog, explicit bid selection and named confirmation. Cards retain individual native buttons, rank/suit accessible names, selection state and legal-play descriptions. Arrow keys, Home/End, Enter/Space, natural Tab order, visible focus, focus retention across stage updates and native dialog return focus permit keyboard play without drag gestures. Atomic polite live announcements identify the player's turn, selection and completed hand. Manual and OS reduced-motion preferences remain effective. Plain readable button text and high-contrast backgrounds replace decorative text-bearing skins where the previous skin made button text transparent. Approved card faces, table mat, wallpaper, avatars, logo and all underlying asset inventory remain unchanged. Vertical scrolling is permitted on small screens; horizontal clipping and overlapping human-hand targets are not.

## Qualification

Exact published assets and affected tabletop regression; real wallet-free local gameplay through a complete 13-trick hand for every viewport; keyboard card navigation, native dialogs, bid confirmation, touch controls, card bounds and contrast, panel toggling and persistence, accessible names/live regions, reduced motion, complete settlement and original-hand review. The same published online route is exercised using deterministic seat-local API projections and social messages for responsive UI acceptance, not a substitute for live authentication or authoritative online match tests (SP-6/SP-7 evidence is retained).

Required matrix: desktop Chromium 1440×900, Firefox 1366×768, WebKit 1440×900; Chromium tablet 768×1024 and 1024×768; WebKit tablet 820×1180 and 1180×820; Android-compatible Chromium 360×640 and 412×915; iOS-compatible WebKit 320×568 and 390×844. Mobile/tablet contexts use touch and mobile viewport emulation; this is browser-engine/viewport qualification rather than physical handset testing. One build, affected tabletop tests and the isolated browser matrix only. Record original/corrective evidence as applicable and verify exact source/publication identity before closure.

## Corrective scope

Original qualification [#51629948167](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51629948167), exact source `a61828359e11fca4ee9dbe3bc6fc65384e7e4867`, job 159586541462: exact scope, canonical source preservation, JS 7/7, web build and three-engine installation passed. All eight mobile local/online UI scenarios passed (four completed thirteen-trick hands); all fourteen desktop/tablet scenarios failed the same enabled-control size assertion. No card overlap or horizontal overflow was reported before those assertions. Original artifact 17786616734, 63,022,963 bytes, SHA-256 `016b02742d8e261f09b32c0ac4189b663e9d2efc759c8568d7544f4fa7dfc596` retained. The specific .sp-tabletop .sp-button rule enforced 40px despite a later generic 44px minimum; the explicit <=600px mobile override already enforced 44px. Corrective production change is exactly 40px → 44px in that rule, leaving mobile computed dimensions and all other production source unchanged. Retain the eight passing mobile scenarios and seven JS tests; execute only seven desktop/tablet configurations (local and online UI, fourteen scenarios), using the existing assertions without weakening them, plus publication verification. No backend tests, live authentication, or unrelated CI.

## Final acceptance register

| Criterion | Result |
|---|---|
| Exact source scope, canonical engine and backend unchanged | PASS |
| Affected JavaScript regression | PASS — 7/7 original |
| Original mobile matrix | PASS — 8/8 retained |
| Original desktop/tablet minimum control sizing | FAIL — 14 scenarios retained and superseded |
| Corrective desktop/tablet matrix | PASS — 14/14 |
| Combined browser matrix | PASS — 22/22 across 11 configurations |
| Complete local hands | PASS — 11 hands, 143 completed tricks |
| Keyboard navigation, bid dialogs, focus and disclosure persistence | PASS |
| Non-overlapping hands, accessible card indices, contrast and reduced motion | PASS |
| Published online responsive interface and chat draft | PASS — controlled seat-local fixtures |
| Exact final publication and source identity | PASS — 8/8 hashes |
| Permanent original and corrective evidence | PASS — 67/67 ZIP members, 23 retained repository evidence objects independently verified |

Original exact source `a61828359e11fca4ee9dbe3bc6fc65384e7e4867`, [run #51629948167](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51629948167), job 159586541462. Original artifact 17786616734, 63,022,963 bytes, SHA-256 `016b02742d8e261f09b32c0ac4189b663e9d2efc759c8568d7544f4fa7dfc596`. Seven JavaScript tests and eight mobile scenarios passed; fourteen desktop/tablet scenarios failed the undersized enabled controls assertion. All 34 original members retained; final publication manifest not generated in original run.

Corrective exact source `5eec506bfe8693a9a26965e3ba0ed2de76691903`, [run #51656104455](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51656104455), job 159673755060, SUCCESS. Corrective artifact 17796853088, 66,492,210 bytes, SHA-256 `6cfdc954e7b96abd6bb2b1114926924311f48c61597c8690f2efdd1aea6c1c08`. The exact 40px-to-44px correction left the existing mobile override unchanged. All fourteen failed desktop/tablet cases passed without repeating the eight passing mobile cases or seven JavaScript tests. All 33 corrective members retained; 32 member checksums and eight source/publication checksums passed. Combined local cases completed eleven full hands (143 tricks); online cases exercised the published adapter with deterministic seat-local API fixtures. No physical-device, actual screen-reader, live 420ID or online authoritative gameplay qualification is claimed by SP-8. Automated target-size checks use a 43 CSS px tolerance for the intended 44px minimum.

[Archive #51658029911](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51658029911), job 159680110868, SUCCESS; archive commit `afbf889b59de9be508d9bd12c7e9c4c4d8d289ff`. Both ZIPs are retained byte-for-byte in ordered chunks of at most 32 MiB, with run/job/artifact metadata, logs, extracted non-image members, per-ZIP member SHA-256 manifests, archive manifests and verifier. Reconstruct each ZIP with `cat artifact.part-* > artifact.zip` within its original or corrective directory; SHA-256 must match the recorded digest before extraction. Independent readback from fetched Git verified 23 retained objects, reconstructed exact ZIP sizes and digests, CRCs and all 67 member hashes, including all 58 screenshots; corrective source/publication hashes and unchanged source constraints verified. [Permanent evidence](../../../qualification/sp8/).

Integration first parent `0e89513a74ff8a1e8247eacfc9518c54b4edb039`, second parent `afbf889b59de9be508d9bd12c7e9c4c4d8d289ff`. Thirty-two intervening main commits and 146 changed paths checked with no overlap with affected Spades web, social service, engine, deployment or roadmap paths. Administrative non-force merge with CI skip; no implementation reruns. SP-8 closed within its defined responsive/accessibility/browser-emulation scope. Later qualification, production activation and deferred live 420ID HTTP 503 remain separately gated.
