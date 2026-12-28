# TB-05 — Cape Breton gameplay interface

Status: implementation candidate; isolated browser qualification pending. Dependencies: [TB-03](TB-03-ENGINE.md) and [TB-04](TB-04-AI.md).

The functional tabletop lives under `packages/tarabish/tabletop/`. Its staging command (`node packages/tarabish/tabletop/stage.mjs <empty output directory>`, with the existing BongGoggles web dependencies installed) calls the approved TB-01 artwork publisher and verifier, preserving the corrected 36-card deck, tartan back, approved logo, tavern wallpaper and Little Critters avatars. It produces a complete private preview at `tabletop/index.html`. The existing public catalogue remains locked; no shared web build, production deployment or live network connection is modified. TB-06 owns local-session publication and persistence; TB-07 owns remote seat identity, reconnect, authority and PostgreSQL. The preview adapter uses actual qualified engine and AI modules, not simulated scoring. Remote connection indicators render supplied seat metadata; the default local adapter truthfully identifies local and computer seats.

The interface includes green felt, brass and gold borders, decorative Celtic accents, dynamic player nameplates, partnership and active-seat indicators, dealer/caller badges, hidden opponent hands, selectable avatars, sort modes, rules, score history, completed-match history, settings, full-screen and exit controls. Call Trump, Pass, Play Card, Call Run, Show Run and Bella depend on the current engine legal actions; declarations are staged and submitted atomically with the selected card. Runs are selectable individually. Public run/Bella revelation dialogs retain cards until OK; only public revealed runs are displayed. The six-card kitty expands to nine with an animated reveal; bots wait at least 500 ms between consecutive plays and completed tricks remain for at least 1,000 ms. Scoring and terminal results require explicit player action, including rematch or leave. Score history derives captured card points, single last-trick bonus, run and Bella awards, raw and awarded scores from authoritative completed hands. No reference-only panel or hardcoded score is rendered.

| Gate | Acceptance |
| --- | --- |
| TB05-01 | Approved artwork, full tabletop and responsive hand layout |
| TB05-02 | Dynamic seats, partnership, turn, dealer, caller and connection indicators |
| TB05-03 | All applicable gameplay controls, legal declarations and sorting |
| TB05-04 | Computer pacing, trick retention, readable kitty and declaration revelation |
| TB05-05 | Dynamic scores and distinct settlement components; results retained |
| TB05-06 | Functional rules, scores, history, rematch, settings, fullscreen and leave |
| TB05-07 | Isolated actual-browser qualification and retained evidence |

Qualification exercises the actual private preview with approved published artwork, a frozen full hand, real AI full match, forced dealer, all-pass redeal, clock-controlled timing, declaration selection, score breakdown, settings, desktop and narrow mobile layouts. Comprehensive browser/assistive-technology coverage remains TB-09. No runtime engine or AI changes are required. No public release is authorized at TB-05.
