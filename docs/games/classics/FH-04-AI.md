# FH-04 — Computer opponents and complete single-player gameplay

Status: IMPLEMENTED — qualification pending; not released.

Single-player loopback entry defaults to Medium against three computers; existing four-human mode remains selectable. Settings select Easy, Medium or Hard; changing mode/difficulty confirms a new match. Computer turns are paced at least 500 ms; completed-trick hold remains 1,050 ms and blocks the next turn. Human controls are unavailable during computer actions. Opponent hands are never rendered. AI consumes only acting-seat projections, not full snapshots or kitty/discard identities. Easy uses bounded randomized legal decisions; Medium evaluates contracts, hand strength, kitty, partnership and defense; Hard adds public played-card counting, void inference, contract and score pressure and conservation. All levels handle Nullo, legal no-trump nominations and partner exchange. AI is local JS; server authority and remote opponents remain FH-05. No production activation.

Qualification: independent projected-input tests, seeded all-difficulty match simulation, real Chromium human-versus-three-computer matches at each difficulty, pacing and privacy, retained FH-02 and FH-03 unchanged-engine/artwork evidence, targeted module publication checks.
