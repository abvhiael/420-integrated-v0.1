# PT-01 — Potopoly artwork inventory and publication integrity

Status: QUALIFIED AND CLOSED (2026-12-25, effective on main merge). Artwork and publication only. Potopoly remains a planned catalogue game.

## Acceptance register

| ID | Qualification | Result |
|---|---|---|
| PT-01.1–2 | 29 corrected property, distribution and utility deeds committed; exact repository blobs | PASS |
| PT-01.3 | 187/187 PNGs decoded; pinned names, lengths, blobs and inventory | PASS |
| PT-01.4 | 16 player token identities, 512 × 512 canvases, foreground bounds and alpha | PASS |
| PT-01.5 | 32 Good Karma and 32 High Risk faces and both backs | PASS |
| PT-01.6 | 1, 5, 10, 25, 100 and 500 denominations, visual and programmatic | PASS |
| PT-01.7–8 | Two buildings, eleven characters, six markers, two dice previews, 16 buttons, 15 decorations, ten icons and five play aids | PASS |
| PT-01.9–10 | Transparent approved logo, board and wallpaper | PASS |
| PT-01.11–13 | Isolated publication, actual frontend build/static verification and 181/181 independent dist SHA-256 comparisons | PASS |
| PT-01.14–15 | Permanent original/corrective archival; independent remote-byte readback of all 29 members | PASS |
| PT-01.16 | Acceptance and canonical roadmaps reconciled | PASS |
| PT-01.17–18 | Integration and formal closure | Effective only upon successful main merge |

## Provenance and evidence

- Original failed artwork/archival [run #51849408574](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51849408574); [permanent original evidence](../../qualification/pt01/run-51849408574/), five checksums independently verified. Original failures retained.
- Logo and log recovery [run #51851241061](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51851241061) committed both corrections at `1efc2e5cfe629b064b6ca501fa73a0433f3ce02b`; archive readback path failed subsequently, not the artwork. Corrected logo blob `8e2eb1e54e3ade35d02b1a253eff427ffa5a28f1`; RGB and zero-alpha mask unchanged, maximum alpha normalized from 254 to 255.
- [Successful run #51851932818](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51851932818): 2/2 jobs passed, exact qualified implementation `246c7e147c17716c7e9fe83c48e44aa3b36158cc`, [permanent corrective evidence](../../qualification/pt01/run-51851932818/), archive commit `7763e1fc2420288b304c7555d7ebd3d7a3118cbe`. All 24 checksummed corrective members independently read back from GitHub and hashed, including visual sheets. Original plus corrective: 29/29.
- [Repository inventory](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt01/repository-inventory.json) and [visual token/currency review](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt01/visual-token-currency-review.json) retain original independently verified identities. The final isolated and publication JSON records supersede the pre-logo-correction inventory totals.

Source inventory 187, runtime allowlist 181, actual static artwork 104,869,902 bytes. Six source-only reference/preview files excluded. Historical budgets retained; artwork and registry separately accounted for. Latest main `0bc1245e397834fb4e9032cb707b0fc1eb8319bf` includes FH-06's independently qualified Canadian 500 changes. Its two shared verifier line changes (FH module allocation and shared UI growth) compose exactly with the PT-01 delta; all other PT-01 implementation blobs and retained evidence are unchanged. No combined full-build rerun is claimed. Exact integration scope is recorded in [integration receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt01/INTEGRATION.json). No unrelated CI rerun, gameplay activation, live deployment, wallet, economic or backend qualification is claimed.
