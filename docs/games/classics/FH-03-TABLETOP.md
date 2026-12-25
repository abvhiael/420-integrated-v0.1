# FH-03 — Canadian 500 complete tabletop

Status: IMPLEMENTED — browser qualification pending; not released.

The local four-human pass-and-play preview at `/core/five-hundred-table.html` is built by the existing core publication path. Only loopback hosts may mount it; public catalogue remains planned. It binds FH-02's actual engine, not simulated view states. A handoff hides private cards until the active seat explicitly reveals. FH-04 remains AI/single-player and FH-05 remains authenticated transport/persistence.

Approved cabin wallpaper, three felt tables, seven selectable avatars, card faces, two backs, logo and dealer artwork are used directly. Four fixed seats, team scores, bids, contract, tricks, active/dealer markers, private veuve and Nullo selection, effective legal cards and joker nominations, hand sorting/manual rearrangement, handoff, completed-trick hold (minimum 1,000 ms), winner announcements and match settlement are bound to real engine transitions. English and Canadian French UI, full rules and score matrix, printable dialog, keyboard controls, reduced motion, full-screen control and locally persisted visual settings. No wallet, backend calls or chat placeholder; room chat belongs to FH-06. No AI is claimed in FH-03.

Acceptance requires actual desktop, tablet and mobile browser execution against the built frontend, including all engine phases, privacy, artwork, responsive layout and full publication gate. Existing FH-02 JS/Go results retained; no Go changes.

Browser qualification uses the built application and real engine-backed local controls at 1440×900, 768×1024, 390×844 and 320×640. Each viewport executes an ordinary full match and a successful Nullo hand, with extra all-pass and failed Nullo cases. Test-only fixtures are served only by the qualification HTTP server and are not published.
