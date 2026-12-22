# MJ-5 — Computer opponents

**OPEN — implementation committed; qualification pending.**

Three difficulty levels use the same frozen legal actions. Easy prioritizes connected tiles, matching and available melds. Medium evaluates standard and special hand distance, effective draws, minimum-faan scoring draws, bonuses, suit concentration and basic defense. Hard adds stronger visible-discard and exposed-meld defense, estimates of available copies and bounded two-draw sampling of the public unseen face pool (three close discard candidates, six trials each). All take engine-qualified wins; no strategy can bypass the three-faan minimum. Green Goddess and traditional special-hand wins are recognized through the frozen scoring engine, with bonus and Bamboo concentration considered by strategy.

The trusted projection includes only acting-seat physical holdings and legal actions, public discard/meld/bonus faces, seat and round winds, visible concealed counts and remaining wall count. The worker never receives wall order, other seats' concealed holdings, replacement order, or other players' claim options. Hard simulations use weighted hypothetical face counts, not the actual wall. Worker requests are cancellable and bounded to 1.5 seconds; invalid replies, crashes and timeouts select a legal fallback. A worker is terminated after each decision. No worker can directly mutate engine state; every command is revalidated against the current hand, revision and seat.

The local route offers Easy, Medium, Hard and four-human modes, with independent browser saves. Existing four-human journals remain recoverable. Only human seat zero is rendered in computer mode. No wallet, 420ID or backend requests are required.

Qualification: focused computer strategy, seat projection, actual legal wins, minimum-faan, deterministic full matches (scripted human seat and three computer opponents), tile and point integrity, bounded execution and memory, recovery, affected MJ-4 local/tabletop regressions, publication and actual browser worker paths. No production activation or multiplayer is authorized here.
