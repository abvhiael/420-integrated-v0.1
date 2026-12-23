# SP-2 — Spades tabletop and graphical interface

Status: CLOSED — repository-qualified tabletop and graphical interface, integrated into main on 2026-12-23.

Scope: approved lounge wallpaper, semi-transparent burgundy mat, four relative seats and opposite partners, fanned desktop hand and two readable phone rows, concealed cards, central trick slots, deal/place/winner/collection animations, legal/turn/dealer/trump indicators, dynamic avatar/name/bid/trick/status/Nil fields and sidebar scoreboard/current hand/details/history/chat. Commands require an authoritative adapter and legal actions or capabilities. Preview display examples never submit game commands. Settings, hints, provisional rules/print, fullscreen and leave are UI operations. No live match, wallet requirement or production activation. Canonical rules and gameplay remain SP-3/SP-4, online authority SP-6.

Qualification: six focused Node tests; actual frontend build, unchanged prior budgets and SP-2 independent limits; seven published Chromium viewports and adapter scenario. No unrelated game or backend suites required. Permanent original evidence archival and independent remote readback complete.

## Final acceptance register

| Criterion | Result |
|---|---|
| Approved wallpaper, semi-transparent burgundy mat, opposite partnerships, concealed hands, dynamic seats and trick positions | PASS |
| Fanned hand, legal/winner highlighting, deal/place/collection states and reduced motion | PASS |
| Dynamic scoreboard, hand, room details, history and chat | PASS |
| Bid, select, sort, hint, settings, rules, fullscreen and leave controls | PASS — preview and adapter qualification; rules provisional |
| Bid/play/chat/invite/rematch submission gating and concealed opponent data | PASS — isolated adapter and focused tests |
| Chromium viewports 1920×1080, 1440×900, 1280×720, 1024×768, 768×1024, 390×844, 320×640 | PASS — seven |
| Frontend publication, runtime configuration and static asset/accessibility gates | PASS — initial unchanged source |
| Frontend secret scan | PASS |
| Original ZIP, 11 members and nine qualification checksums | PASS — independent remote readback |

## Qualification provenance

- Implementation `f4ae003cfadd71a19b3f4d2e189e9a002e6915f1`. [Initial run 51421070583](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51421070583) remains historically failed because Playwright 1.56.1 cannot install Chromium on Ubuntu 26.04. Static checks, six focused tests, frontend build/runtime and publication gates passed; browser and secret scan were not executed.
- Correction `38d6e00d1820a985b651e5516abbce48f6d23782`. Ubuntu 24.04 pinned; web source unchanged. [Run 51430072496](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51430072496) passed seven viewports, isolated command adapter and secret scan. Build reconstructed only as browser prerequisite.
- Original artifact 17705170074: 9,062,698 bytes; SHA-256 `6ff4aa3faa625b57564080656b34754a6dbddc6a231a42af76f2d4c8d972af81`. Original ZIP, seven screenshots, report, checksums, three job logs, provenance and verifier retained in `qualification/sp2/`.
- Archive `71e64787474c546fd2d38b504efcfa94e28a357a`. [Run 51434335469](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51434335469) fetched remote commit independently, verified original ZIP and all members/checksums and confirmed unchanged frontend.

## Integration and closure

Merge first parent `be9f7e808159d8c3706e8ddc8b11f17e3d5509a5`, second parent verified archive `71e64787474c546fd2d38b504efcfa94e28a357a`. Seven intervening commits preserved; no overlapping Spades/frontend dependency changes. Main has no active mandatory rule requiring PR; direct non-force integration avoids unrelated PR-triggered ResourceProtocol and Resource 8A8 suites. No live game, real room service, wallet integration or production deployment authorized. SP-3 canonical rules and authoritative engine is next; SP-4 through SP-10 remain open.
