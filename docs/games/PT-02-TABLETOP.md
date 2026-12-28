# PT-02 — Potopoly catalogue, route and tabletop foundation

Status: QUALIFIED AND CLOSED (2026-12-25, effective on main merge). Presentation-only; gameplay and multiplayer remain gated.

## Acceptance register

| Requirement | Result |
|---|---|
| Approved catalogue logo, originals group, wallet-free route and planned status | PASS |
| Dedicated /games/potopoly/ and /games/potopoly/table/ published shells | PASS |
| Approved board and wallpaper, proportional responsive layout | PASS |
| Dynamic 2–6 seats, editable preview names and 16 allowlisted tokens | PASS |
| Native duplicate-token disabling, forced duplicate rejection, unique assignments, release and reselection | PASS |
| Ten artwork-based inactive game controls, decks, bank, Chill Zone, room chat area | PASS |
| Native fullscreen and viewport fallback; rules dialog and printable overview | PASS |
| Gameplay and multiplayer restrictions; no preview API requests | PASS |
| Focused unit tests 2/2 and static build/publication 1,916 files | PASS — retained |
| Chromium 1440×900, 1024×768, 768×1024, 390×844, 320×640 | PASS 5/5; zero runtime errors and horizontal overflow |
| Permanent evidence and independent repository SHA-256 readback | PASS 37/37 |
| Exact-source integration, acceptance and canonical roadmaps | PASS; formal closure effective on main merge |

## Provenance

- [Original run #51858855956](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51858855956), source `1851e5b4c0ba4607d4bc70ed2c243df39633bedd`: unit and full static publication passed; Chromium fixture encoding failed. [Evidence](../../qualification/pt02/run-51858855956/), 10 checksummed members.
- [Corrective run #51867361504](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51867361504), source `fff1b87d4082874d5d7d56b1bba01a7383a1ba6e`: corrected UTF-8; isolated publication setup initially failed because a tracked dist/runtime-config.json already existed. [Evidence](../../qualification/pt02/run-51867361504/), four members.
- [Corrective run #51871951197](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51871951197), source `71419206d25f5d668134144c1ae2f9513efa928a`: isolated publication, retained source and artwork checks passed; Chromium generic option disabled assertion failed. [Evidence](../../qualification/pt02/run-51871951197/), six members.
- [Successful run #51873233946](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51873233946), exact candidate `489adf1e76892e2b4250c782a21a23361f541824`, archive `ac8abec95e5beb9479dfe3b9abd14fa46dc6069c`: native DOM option checks and synthetic duplicate guard passed across all five Chromium configurations. [Evidence](../../qualification/pt02/run-51873233946/), 17 members including five screenshots and five rules PDFs. Both qualification and archival jobs succeeded.
- All 37 member SHA-256 digests independently recomputed from repository bytes at `ac8abec95e5beb9479dfe3b9abd14fa46dc6069c`. All original failed evidence retained. No redundant unit/full build execution; no production implementation change during browser corrections. PT-01 artwork unchanged (181 runtime PNGs, 104,869,902 bytes).

## Integration boundary

Main `c01ed4f10dfec642712593b3404ab1b39a58075b` contains newer Canadian 500 release changes. The exact Potopoly catalogue delta (463 bytes) is applied to current main, preserving all Canadian 500 edits; static verifier retains the newer FH growth allocations (classics 106, games-ui 783) alongside PT-02's original 463-byte allocation. The Potopoly shell, build publication path, artwork, tests and browser fixture remain byte-identical to qualified source. Both roadmaps updated; [exact integration receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt02/INTEGRATION.json). No combined full build or live deployment is claimed. The browser catalogue is the actual renderer served by a local fixture; physical devices and live service readiness were not qualified. Exact game rules and active match mechanics remain later work.
