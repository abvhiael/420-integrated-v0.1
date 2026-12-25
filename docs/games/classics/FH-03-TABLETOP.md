# FH-03 — Canadian 500 complete tabletop

Status: QUALIFIED AND CLOSED (effective on main merge, 2026-12-25); tabletop only, not released.

The local four-human pass-and-play preview at `/core/five-hundred-table.html` is built by the existing core publication path. Only loopback hosts may mount it; public catalogue remains planned. It binds FH-02's actual engine, not simulated view states. A handoff hides private cards until the active seat explicitly reveals. FH-04 remains AI/single-player and FH-05 remains authenticated transport/persistence.

Approved cabin wallpaper, three felt tables, seven selectable avatars, card faces, two backs, logo and dealer artwork are used directly. Four fixed seats, team scores, bids, contract, tricks, active/dealer markers, private veuve and Nullo selection, effective legal cards and joker nominations, hand sorting/manual rearrangement, handoff, completed-trick hold (minimum 1,000 ms), winner announcements and match settlement are bound to real engine transitions. English and Canadian French UI, full rules and score matrix, printable dialog, keyboard controls, reduced motion, full-screen control and locally persisted visual settings. No wallet, backend calls or chat placeholder; room chat belongs to FH-06. No AI is claimed in FH-03.

Acceptance requires actual desktop, tablet and mobile browser execution against the built frontend, including all engine phases, privacy, artwork, responsive layout and full publication gate. Existing FH-02 JS/Go results retained; no Go changes.

Browser qualification uses the built application and real engine-backed local controls at 1440×900, 768×1024, 390×844 and 320×640. Each viewport executes an ordinary full match and a successful Nullo hand, with extra all-pass and failed Nullo cases. Test-only fixtures are served only by the qualification HTTP server and are not published.

## Acceptance register and closure

| Acceptance gate | Result |
|---|---|
| Approved artwork, frontend build and static publication budgets | PASS — retained original run; 127 published assets, 12,962,888 bytes |
| Actual engine-backed interface across desktop, tablet and mobile | PASS — 1440×900, 768×1024, 390×844 and 320×640 Chromium |
| All seven gameplay phases, ordinary contract, Nullo, match settlement | PASS — each viewport; extra all-pass and failed Nullo cases |
| Settings, rules, printable scoring table, private handoff and responsive layout | PASS — scoped browser qualification, original desktop settings evidence retained |
| Completed-trick timing | PASS — 131/131 DOM observations, minimum 1,048.3 ms, maximum 1,054.7 ms |
| Permanent evidence and independent readback | PASS — 86/86 checksums and exact original Git blob identities |

Original [qualification #51752042096](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51752042096) passed full frontend build, publication, asset and budget gates. Browser qualification failed on an unreliable post-click timing measurement. The corrective commit adds 50 ms scheduling margin and measures actual DOM visibility using MutationObserver and performance.now(). [Corrective qualification and archival #51813620803](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51813620803) passed both jobs. Exact qualified candidate: `a02a40e49654113f91eb248102fdd0fc90a0c1ea`. Across four viewport configurations and two supplemental cases, the browser executed 566 commands, measured 131 completed tricks and exercised eight joker nominations. All seven phases passed in each viewport; no horizontal overflow or browser errors were reported. The original successful build and publication evidence was retained; corrective qualification reconstructed only the 500 publication subset and checked the changed module against its unchanged cap. Full frontend rebuild and FH-02 engine requalification were not repeated. This is loopback tabletop acceptance, not live production, AI, authenticated multiplayer or social feature acceptance. The native full-screen control is implemented; no separate full-screen API activation test is claimed.

Permanent [evidence](../../../qualification/fh03/):

- Original artifact 17835786592, 1,374,584 bytes, SHA-256 `5a3d8a672ecbca2ef0cc4f3c5db127c44b9a55f5d9ffffde1a4a304d05a1b943`, Git blob `7eaf91aa00cdad87b1f86e8b37f1db35fa55e951`; 14/14 internal checksums.
- Corrective artifact 17858558985, 6,807,251 bytes, SHA-256 `442e0a40fa001a23441adec6641d0f9a9cf7bc441d04db710845c057d8ca71cb`, Git blob `468703d4c7da1ed3740bbc00c630ee99f40d9ff7`; 72/72 internal checksums.

Independent local ZIP CRC, member inventory, SHA-256 verification, run and source identity, timing summary and remote Git tree blob/size readback all matched. Only archival changes followed the qualified candidate. FH-04 through FH-08 remain open. Closure takes effect upon main merge. Catalogue remains unreleased.
