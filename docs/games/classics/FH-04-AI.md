# FH-04 — Computer opponents and complete single-player gameplay

Status: QUALIFIED AND CLOSED (effective on main merge, 2026-12-25); local single-player only, not released.

Single-player loopback entry defaults to Medium against three computers; existing four-human mode remains selectable. Settings select Easy, Medium or Hard; changing mode/difficulty confirms a new match. Computer turns are paced at least 500 ms; completed-trick hold remains 1,050 ms and blocks the next turn. Human controls are unavailable during computer actions. Opponent hands are never rendered. AI consumes only acting-seat projections, not full snapshots or kitty/discard identities. Easy uses bounded randomized legal decisions; Medium evaluates contracts, hand strength, kitty, partnership and defense; Hard adds public played-card counting, void inference, contract and score pressure and conservation. All levels handle Nullo, legal no-trump nominations and partner exchange. AI is local JS; server authority and remote opponents remain FH-05. No production activation.

Qualification: independent projected-input tests, seeded all-difficulty match simulation, real Chromium human-versus-three-computer matches at each difficulty, pacing and privacy, retained FH-02 and FH-03 unchanged-engine/artwork evidence, targeted module publication checks.

## Acceptance register and closure

| Acceptance gate | Result |
|---|---|
| Easy, Medium and Hard legal computer policies | PASS — 84 forced-contract scenarios, including Nullo and no-trump |
| Complete match progression and difficulty differentiation | PASS — 120 automated matches, 40 per difficulty; 2,305 Easy/Medium and 3,618 Medium/Hard decision differences |
| Information boundary and deterministic noninterference | PASS — corrective regression; full-table input rejected before projection validation |
| Human versus three computer opponents | PASS — complete Chromium matches on desktop Easy, tablet Medium and mobile Hard |
| Computer pacing and completed-trick visibility | PASS — 575 computer commands; 170 holds; minimum 531.3 ms and 1,051.1 ms respectively |
| Mode/difficulty selection, private handoff and no opponent hand rendering | PASS — mode selection verified; zero DOM privacy leaks |
| Retained FH-02 engine and FH-03 artwork/publication integrity | PASS — exact identity and narrow changed-module allocation verified |
| Permanent evidence and independent readback | PASS — 21/21 internal checksums, ZIP CRC, SHA-256 and exact Git blobs |

Original [qualification #51816631818](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51816631818) passed the two substantive AI gameplay groups: 120 complete automated matches, 84 forced-contract scenarios, 61,859 legal commands, 1,356 completed hands, 41 redeals and 24 joker nominations across all tested scenarios. Its information-boundary test failed because full-table input was rejected with the generic projection diagnostic rather than the explicit private-table diagnostic. No private cards were accessed by that rejection. Corrective commit `353d894b180f2c9adc99fa7d5d698d43de7199a3` changes only validation order and rejects private table fields before ordinary projection validation. [Corrective qualification and archive #51819477602](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51819477602) passed both jobs. The original successful metrics were reused byte-for-byte; source checksums and the validation-only difference were verified. Only the failed information-boundary regression and outstanding browser scenarios were executed; no automated match rerun or full frontend rebuild.

Exact qualified implementation: `3f648f28324a0ba5027039a7c3a077e27a719df5`. Browser qualification completed three full matches, 779 total commands (190 human gameplay commands, 575 computer gameplay commands and 14 hand-advance commands), 170 completed-trick holds, and zero opponent-hand DOM leaks. Minimum computer delay was 531.3 ms (required 500 ms); minimum trick hold was 1,051.1 ms (required 1,000 ms). Browser matches covered ordinary contracts; Nullo and no-trump coverage is established by the automated contract qualification. Browser human-seat actions were driven through the real UI by a deterministic test policy, not an actual human usability study. The AI consumes the active seat projection; local browser state is not a remote security boundary. Server-authoritative multiplayer remains FH-05. Production remains disabled.

Permanent [evidence](../../../qualification/fh04/):

- Original artifact 17859709616, 3,403 bytes, SHA-256 `255f5c871426de976946d834593ce33072caa33ed8d0f3e9c6c40248b42e86f3`, Git blob `9e843ddaf2db2af714dde627428fac6ecd1841a4`; 6/6 checksums.
- Corrective artifact 17862335084, 765,895 bytes, SHA-256 `72fa4fd92268a27a32e89c899f45b96f651b02c4259462d67587cc92c2203c50`, Git blob `4cfdd18b13c4a6b1efe1846761997fd823ca4e0f`; 15/15 checksums.

Independent downloaded ZIP verification established exact CRC, inventory, all checksums, qualified source/run identity, retained AI summary identity, browser acceptance metrics and remote repository Git blob and size readback. No implementation changes followed qualification. FH-05 through FH-08 remain open. Closure takes effect on main merge.
