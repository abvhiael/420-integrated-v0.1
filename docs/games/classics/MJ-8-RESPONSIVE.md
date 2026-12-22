# MJ-8 — Browser, desktop, tablet and mobile qualification

**OPEN — responsive implementation and qualification pending.**

The tabletop occupies the full available desktop width with room chat on the right. Tablet and mobile layouts prioritize the board, local rack and action/progression controls; chat and score information follow the table. The existing CSP is unchanged. Responsive controls, layout and the qualification harness are scoped to Mahjong.

## Acceptance matrix

| Viewport | Target | Result |
|---|---|---|
| 1920 × 1080 | Full-HD desktop | Pending |
| 1440 × 900 | Standard desktop | Pending |
| 1280 × 720 | Compact desktop | Pending |
| 768 × 1024 | Tablet portrait | Pending |
| 1024 × 768 | Tablet landscape | Pending |
| 390 × 844 | Modern mobile | Pending |
| 320 × 640 | Small mobile | Pending |

Chromium covers local and authenticated online gameplay per resolution. Firefox and WebKit check the supported browser layouts, local keyboard interaction and online mobile rules/chat access. Additional browser scenarios cover the computer worker, refresh/reconnection, final local action from canonical replay, full authenticated service match settlement displayed by the browser, scorecards, illustrated rules, full-screen toggle, broken asset and console error detection, and horizontal geometry. The full online match is driven through the authenticated backend and durable scheduler, with final browser settlement and recovery; it is not represented as every move clicked by a human in a browser. No CSP exceptions or page-evaluation assertions.

MJ-7 repository qualification and original evidence remain closed and retained. Production activation remains gated.
