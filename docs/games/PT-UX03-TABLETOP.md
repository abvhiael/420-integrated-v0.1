# PT-UX03 — Dice prominence and property-improvement visibility

Status: implementation committed; focused qualification and live publication pending.

Scope: wallet-free Potopoly. Keep dice in the central board region above cash and flight canvases (z-index 5 vs 2/4); retain actual roll physics, results and timing; show two idle dice before the first roll without reporting a committed result, and restore the last canonical dice synchronously. Enlarge dice canvas to 66% of board width. Preserve fast/reduced-motion handling and PT-UX02 cash sizing. The later user instruction supersedes PT-UX02's automatic 1,500ms card dismissal: all drawn cards now require explicit OK.

Replace tiny 14×18 repeated grow room sprites with one upright grow-room artwork on an 88×88 logical-pixel owner-coloured marker, with a 40-pixel high-contrast numeric badge (1, 2 or 3). Level 4 uses existing Cannabis Complex artwork and gold-accented C badge. The owner strip and connecting line identify the exact property. Draw improvements over crowded tokens only where they overlap; no changes to assets, ownership, rent, development commands, rules, save schema, backend or activation flags. Preserve exact state-derived levels, mortgaged and unowned presentation. Desktop/mobile normal and reduced-motion browser checks will validate real artwork draw calls, badge labels, layer order, idle/settled dice pixels and actual legal improvement transitions. Prior PT-UX02 production package retained; no rebuild and no unrelated CI.

Marker footprints are 88×88, preserving separation on adjacent property lanes. Building textures are bounded to 256 pixels; owner lines and high-contrast badges remain upright on all four sides. Existing approved grow-room and complex PNGs are reused unchanged.

## Manual card acknowledgement (user refinement)

All computer and human Good Karma/High Risk reveals remain modal until explicit OK, including normal, fast, step and reduced-motion play. Removed the automatic card dismissal timer and its visibility lifecycle; Escape cannot clear a pending reveal. The existing saved reveal gate prevents any subsequent command until acknowledgement, and reload/resume restores the pending card. The existing authoritative card effect, command sequence, accounting and save schema are unchanged. Original PT-UX03 tabletop run 52060913166 passed all three dice/improvement scenarios; retain that exact evidence and requalify only the changed reveal path plus affected continuity checks. Reuse retained package 17956471495, replacing just the UI module.
