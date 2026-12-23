# MJ-8 — Browser, desktop, tablet and mobile qualification

**CLOSED — repository-qualified and permanently archived.**

The tabletop occupies the full available desktop width with room chat on the right. Tablet and mobile layouts prioritize the board, local rack and action/progression controls; chat and score information follow the table. The existing CSP is unchanged. Responsive controls, layout and the qualification harness are scoped to Mahjong.

## Acceptance matrix

| Viewport | Target | Result |
|---|---|---|
| 1920 × 1080 | Full-HD desktop | PASS |
| 1440 × 900 | Standard desktop | PASS |
| 1280 × 720 | Compact desktop | PASS |
| 768 × 1024 | Tablet portrait | PASS |
| 1024 × 768 | Tablet landscape | PASS |
| 390 × 844 | Modern mobile | PASS |
| 320 × 640 | Small mobile | PASS |

Chromium covers local and authenticated online gameplay per resolution. Firefox and WebKit check the supported browser layouts, local keyboard interaction and online mobile rules/chat access. Additional browser scenarios cover the computer worker, refresh/reconnection, final local action from canonical replay, full authenticated service match settlement displayed by the browser, scorecards, illustrated rules, full-screen toggle, broken asset and console error detection, and horizontal geometry. The full online match is driven through the authenticated backend and durable scheduler, with final browser settlement and recovery; it is not represented as every move clicked by a human in a browser. No CSP exceptions or page-evaluation assertions.

MJ-7 repository qualification and original evidence remain closed and retained. Production activation remains gated.

## Final acceptance

All seven Chromium local and authenticated online viewport pairs passed (Full-HD local retained); Firefox and WebKit functional compatibility passed. Eight tabletop tests, compilation and module budgets were retained. The online 30-hand match completed all 16 rotations and its browser scorecard and reload passed. The final local browser won the sixteenth dealer rotation from a validated replay journal, persisted the exact canonical state and recovered the final standings. The four previous stylesheet errors were traced to the pinned Playwright WebKit screenshot implementation; an isolated control reproduces the injection, and the actual application passed all six functional CSP checks; the retained report had one isolated match API access-control console error. The native same-origin HTTPS console qualification passed Chromium and Firefox; WebKit isolated the remaining error to cancellation of a history GET during navigation. The narrow history polling lifecycle correction was qualified in WebKit only: intentional cancellation of a pre-navigation read was recorded separately, and fresh authenticated history, score and participant recovery, chat, and zero genuine console, network or CSP errors were verified. Chromium and Firefox earlier console results are retained, not rerun on the lifecycle correction. Previously captured WebKit screenshots are retained without repeating screenshot-induced styles. No CSP exception or production activation.

Qualified candidate `208c55870809a27acc159793d8d9eb130cf0887c`; permanent [evidence](../../../qualification/mj8/) contains five verified original artifact member sets and 45 member checksums. Readback verified before merge. Archive run [#51221079617](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51221079617).
