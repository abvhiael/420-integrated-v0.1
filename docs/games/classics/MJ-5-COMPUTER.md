# MJ-5 — Computer opponents

**CLOSED — computer strategy, local gameplay, publication, browser workers and permanent evidence (2026-12-21 America/Regina).**

Three difficulty levels use the same frozen legal actions. Easy prioritizes connected tiles, matching and available melds. Medium evaluates standard and special hand distance, effective draws, minimum-faan scoring draws, bonuses, suit concentration and basic defense. Hard adds stronger visible-discard and exposed-meld defense, estimates of available copies and bounded two-draw sampling of the public unseen face pool (three close discard candidates, six trials each). All take engine-qualified wins; no strategy can bypass the three-faan minimum. Green Goddess and traditional special-hand wins are recognized through the frozen scoring engine, with bonus and Bamboo concentration considered by strategy.

The trusted projection includes only acting-seat physical holdings and legal actions, public discard/meld/bonus faces, seat and round winds, visible concealed counts and remaining wall count. The worker never receives wall order, other seats' concealed holdings, replacement order, or other players' claim options. Hard simulations use weighted hypothetical face counts, not the actual wall. Worker requests are cancellable and bounded to 1.5 seconds; invalid replies, crashes and timeouts select a legal fallback. A worker is terminated after each decision. No worker can directly mutate engine state; every command is revalidated against the current hand, revision and seat.

The local route offers Easy, Medium, Hard and four-human modes, with independent browser saves. Existing four-human journals remain recoverable. Only human seat zero is rendered in computer mode. No wallet, 420ID or backend requests are required.

Qualification: focused computer strategy, seat projection, actual legal wins, minimum-faan, deterministic full matches (scripted human seat and three computer opponents), tile and point integrity, bounded execution and memory, recovery, affected MJ-4 local/tabletop regressions, publication and actual browser worker paths. No production activation or multiplayer is authorized here.


## Final acceptance register

| Requirement | Result |
| --- | --- |
| Immutable frozen MJ-3 rules engine and retained MJ-4 records | PASS — unchanged |
| Computer strategy and directly affected local regressions | 27/27 PASS; zero failures or skips |
| Three selectable levels and complete seeded matches | 3/3 PASS, 60 hands, 48 dealer rotations |
| Legal computer commands | 10,961 decisions, 2,244 discards, 331 claims; all engine validated |
| Strategic claim refusal | Medium 140, Hard 83 |
| Standard/special hand distance, scoring waits and minimum faan | PASS |
| Traditional winning-hand decisions / Green Goddess | 5 / 4 fixture decisions checked at all three levels |
| Fair-play privacy comparisons | 10/10 PASS |
| Wall exhaustion and draw settlement | Separate seeded exhaustion fixture PASS; the three complete strategy matches themselves contained no drawn hands |
| Bounded computation and memory | Observed maximum 21 ms per decision, maximum heap growth 8,636,216 bytes; 1,500 ms worker deadline |
| Worker recovery and legal fallback | 6/6 PASS |
| Actual published routes, worker recovery and human-only preservation | 5/5 Chromium scenarios PASS; 21 workers launched |
| Backend independence | Zero external/configuration requests and browser errors in qualification |
| Frontend build and publication budgets | PASS |
| Permanent evidence | 13/13 checksums independently verified before and after archival |

The deterministic match harness controls the human seat with a scripted policy; actual browser scenarios exercise human input against computer workers. These results establish the assigned functional acceptance and observed bounds, not a statistically validated ranking of difficulty or universal device performance.

Qualified candidate `3aa5c55fb892d9a922532021356c1b0ccd73e717`; [run 50978814958](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50978814958), strategy job 157381676077, browser job 157381676385, archive job 157383818504. Permanent archive commit `33dc4e32e2f100a74c9a6a18492bc182961ce4c2`. [Evidence](../../../qualification/mj5/).

Main baseline `8ce7671f71b9d8aa123b92e542aedeebb8a01227` is the qualified candidate's immediate parent. No intervening changes or conflicts. Exact qualified implementation and archived evidence blobs integrated; isolated runner excluded. No tests restarted for closure. Production status remains gated; authenticated multiplayer and persistence are MJ-6. Browser/device security and live production activation remain later milestones.
