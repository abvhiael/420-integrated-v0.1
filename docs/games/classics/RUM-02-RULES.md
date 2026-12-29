# RUM-02 — Rules specification and canonical game model (CLOSED)

The immutable v1.0.0 [rules profile](rummy/v1/profile.json), [state and command contract](rummy/v1/contract.json), [shared JSON fixtures](rummy/v1/fixtures.json) and [player-facing rules](rummy/v1/README.md) form the canonical specification for both JavaScript and Go. The executable fixture oracle is `rummy/v1/validate.mjs`. [Qualification receipt](rummy/v1/qualification.json) pins the exact source files.

## Accepted scope

Classic 52-card and optional 54-card Joker Rummy; 2–4 players; clockwise deal and dealer rotation; canonical card IDs and order; sets, runs, layoffs, permanent explicit joker assignments; single draw and protected discard; going out and doubled going-rummy award; blocked-hand zero scoring; finite stock and turn caps; fixed-hand and point-target match completion with tied co-winners; command/revision/idempotency contracts; private/public/seat projections; authority-only shuffle, timer priority, abandonment and authenticated reconnection.

All 25 selectable avatars, six card backs and four felt colours are mandatory, with local cosmetic persistence and independent presentation preferences. Wallet-free local play and an authenticated online mode remain architectural requirements. No gameplay route or release is activated.

## Qualification

Initial 71 specification vectors passed. Corrected deadline priority and command boundary cases expanded the fixture set to 81; all 81 passed an independent connector-runtime oracle using committed JSON at the qualified source SHA. All 89 artwork identities and three README references matched. Standalone Node entrypoint and broad repository documentation CI were not executed; the local sandbox cannot retrieve GitHub files directly, and the committed fixtures were instead fetched through the authorized connector. No application test was needed. Production engine implementation, full-state command traces and JavaScript/Go parity belong to RUM-03.

RUM-01-F01 and the documented celebrity-artwork rights hold remain recorded. RUM-02 is a specification freeze, not an authorization to release the game.

## Formal closure

PR #1903 merged at `12cd05985d4ee5254d3968f461e5f80da85cc071`. All seven integrated paths and five qualified source pins independently matched. [Closure receipt](rummy/v1/closure.json). RUM-03 is active; the specification is frozen and production gameplay remains disabled.
