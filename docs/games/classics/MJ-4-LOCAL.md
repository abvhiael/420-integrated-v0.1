# MJ-4 — Complete local gameplay and illustrated rules

**CLOSED — local gameplay, publication, Chromium qualification and permanent archival (2026-12-21 America/Regina).**

The local Mahjong routes use the frozen MJ-3 browser match engine and canonical legal commands. Four human seats take turns using the same device; explicit handoff/reveal hides the next seat's rack and disables play until the player confirms. Other seats' concealed tiles remain hidden. A stale discard must match the original revision and seat; stale claims require their frozen token and seat. No computer selection or decision-making is introduced. Each legal claim seat explicitly responds, including pass; the engine determines priority and terminal outcomes. The view derives the real wall cursors, current tile holdings, drawn tile, discards, exposed melds, replacement bonuses, dealer/prevailing wind, and the complete settlement ledger from engine state. Terminal presentation includes winning tiles, bonuses, scoring awards, matched limits, cap reduction, all four deltas/balances and final placements. Hand progression uses secure new walls and the qualified match controller. Local saves are versioned command journals containing walls and commands, replayed through legal actions on recovery; no supplied score or terminal result is trusted. Corrupt saves require explicit restart; storage denial is visible and in-memory play continues.

Local routes render before application service bootstrap; no wallet, 420ID or backend connectivity is required. Static assets still must be available to the browser. The rules route and table dialog render the illustrated frozen profile, complete special-hand catalogue and point schedule, with print support. Existing preview adapter remains testable, and authenticated multiplayer, computer opponents, deployment and production verification are separate milestones.

Qualification: retained MJ-3 dependency pins, local session tests against archived real match and cannabis fixtures, all four human seats, claim/rejection/recovery, full 31-hand match, score and result projection, affected tabletop regressions, frontend publication budgets, Chromium actual route operation and offline service independence. No unrelated application test suite is authorized.

The two public catalogue surfaces link to local play, but the canonical production release status remains `planned`; the existing release gate is unchanged. No production or authenticated release has been authorized.

## Final acceptance register

| Requirement | Result |
| --- | --- |
| Frozen MJ-3 engine and rules dependencies | PASS — retained unchanged |
| Local session and tabletop tests | 17/17 PASS, retained from run 50969556157 |
| Four human seats, explicit handoff and legal commands | PASS |
| Deterministic match / cannabis scenarios | 4/4 and 6/6 PASS |
| Full match / dealer rotations | 31/31 hands and 16/16 rotations |
| Frontend build and publication budgets | PASS |
| Actual published desktop/mobile route scenarios | 2/2 PASS |
| Draw/discard/claims, self-draw win, score ledger, recovery, next hand and restart | PASS |
| Illustrated rules dialog and printable route | PASS |
| External requests, configuration requests, browser errors | 0, 0, 0 |
| Permanent evidence archive | 16/16 checksums independently verified before and after archival |

The initial runner failed on shallow checkout (run 50963952286); checkout correction allowed 17/17 tests to pass in run 50969556157. The shared publication assertion correctly detected unintended Go, Hearts and Crazy Eights preview-label replacements. The corrected candidate restores those labels exactly, retains all Mahjong gameplay and adjusts only exact MJ-4 publication byte accounting. Retained unit evidence is independently checksummed and reused; the tests were not restarted.

Qualified candidate `010b7bef6dce6dcc06bd42f5152386909be5c388`; final [run 50971930427](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50971930427), local job 157359151848 and archive job 157361169936. Permanent archive commit `c1d0418d4bde454c036e42d1db4c21f23fa1b617`. [Evidence](../../../qualification/mj4/).

Eight intervening DOOBR RM12 commits reconciled at main baseline `20cf9fec11d6478888ec67823bfa0955d9c5687e` without overlapping changes or unexpected Mahjong dependencies. Exact qualified implementation and archive blobs integrated; isolated workflow runner tree excluded. No new qualification for closure. Computer opponents remain MJ-5; production activation and authenticated multiplayer remain unqualified and outside this closure.
