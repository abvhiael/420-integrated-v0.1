# RUM-04 — Retro tabletop and customization (ACTIVE)

RUM-03 is closed. [Engine acceptance](RUM-03-ENGINES.md), [frozen v1 rules](rummy/v1/README.md), and [closure receipt](../../../qualification/rum03/CLOSURE.json). Use the qualified JavaScript authority; do not create a separate rules engine. The Rummy catalogue remains planned; artwork rights hold and RUM-01-F01 remain in force.

## Acceptance scope

- Implement a functional 1970s tabletop using the approved wallpaper, logo and registered artwork. Dynamic seating, player panels, scores, card counts, stock/discard, expandable melds, hand sorting and manual rearrangement, multi-card selection, drag/drop and accessible keyboard/touch alternatives.
- Wire Draw, Meld, Lay Off, Discard, Sort, Rules, Options and Fullscreen controls to the authoritative engine and presentation state. Render legal action feedback, normal/hover/focus/selected/disabled controls, round summaries and match winner announcements.
- Require pre-game avatar choice from all 25 options; provide visual previews of six card backs (default plus five alternatives) and four table colours (green, red, brown, orange). Persist the local cosmetic preferences, support changes in Options and apply immediately. Synchronize player avatar metadata at the future authenticated integration boundary; card backs and felt remain per-viewer and independent of gameplay revision. Explain customization in Rules and Help. Verify real artwork paths and fail closed on invalid choices.
- Responsive desktop, tablet, mobile and fullscreen tabletop; verify actual interaction and engine binding, not static screenshots. Keep detailed cross-browser and accessibility qualification in RUM-09; AI in RUM-05, local save/practice in RUM-06, service integration in RUM-07/RUM-08.
- Qualify only affected Rummy tabletop, customization, engine binding and demonstrated publication dependencies. Preserve existing engine and art qualification where applicable. Do not release gameplay or repair unrelated Backgammon findings in this milestone.

Closure requires functional tabletop and customization, scoped qualification, permanent evidence, merge and acceptance reconciliation.
