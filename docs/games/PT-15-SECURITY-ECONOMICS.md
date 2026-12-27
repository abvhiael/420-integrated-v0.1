# PT-15 — Security, economic balance and endurance

**QUALIFIED AND CLOSED — effective upon verified integration into main, 2026-12-26; security and descriptive economic-study scope only.**

PT-15 is a final pre-release security and economic assessment, not production activation. No changes to approved property deeds, card amounts, canonical rules, AI strategy or jackpot accounting are authorized.

Security: targeted nested intent JSON validation, authenticated atomic rejection and replay, hidden projection, malformed state and jackpot replay, chat abuse; retain exact-source PT-11 auction race/authorization, PT-12 moderation/privacy, PT-13 settlement and PT-14 browser bounds evidence. New tests execute only the affected authority boundary.

Study: 5,000 deterministic paired Classic seeds, 10,000 games total, stratified into 1,000 pairs at each of 2–6 seats; equal-level and rotated mixed-level tables. Canonical policy and per-seat seeded dice streams. Comparison removes only jackpot cash credit in an isolated temporary engine copy; the journal tracks notional escrow and clears on landing, and policies see zero available jackpot. This is a study-only counterfactual, never a production variant. Right-censor at 6,000 commands, report completion and restricted duration explicitly, not invented winners. No wall-clock gameplay duration is inferred from CPU simulation. Report per-property acquisitions and auction prices, development, bankruptcy, jackpot sizes, win rates by seat and difficulty (with exposures), and wealth. No arbitrary balance thresholds or silent changes; report findings for review. PT-15 closure covers the specified security tests and economic study; it does not certify a monotonic AI strength hierarchy or unrestricted production readiness.

## Qualification and exact-source evidence

[Successful run 52018137729](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52018137729), qualified source `84579f77d4f738f49495a9e5cb099db528865c5a`, permanent archive `qualification/pt15/run-52018137729/`, archived commit `4bae422ae062f89e8061060ffee5dbada6f49c0e`. All seven jobs passed, including five simulation shards, targeted security and archival. Six workflow artifacts retained. All 42 archive members and all 11 original source SHA-256 checksums independently recalculated and matched. The qualification additionally verified 13 unchanged canonical dependency pins. No new application tests required for this administrative closeout.

Security: both canonical JavaScript attack groups, the Go nested-intent boundary test, and authenticated PostgreSQL security/race test passed. Sixteen atomic denial probes plus duplicate settlement, serialized auction bids, hidden projection, malformed snapshots, jackpot replay and chat rejection passed. The fix rejects duplicate/ambiguous nested intent fields before the transaction/Node boundary. Existing canonical economic parameters and bot strategy remain unchanged. Native independent security scanner unavailable; this is targeted qualification, not a comprehensive vulnerability certification.

## Economic findings

5,000 matched seed pairs, 1,000 pairs per 2–6-seat configuration, 10,000/10,000 matches completed (zero right-censored at 6,000 commands). 6,169,431 gameplay commands in total. Results are deterministic computer-only Classic observations, not real-time human playing durations, not a 7–8-seat or Quick Hit balance certification. Counterfactual removes the jackpot credit and associated policy anticipation while retaining notional clearing; it is study-only and not a production option.

| Metric | Approved jackpot | Penalty removal |
|---|---:|---:|
| Completed matches | 5,000 | 5,000 |
| Mean commands | 618.1514 | 615.7348 |
| Median commands | 598 | 600 |
| P95 commands | 981 | 925 |
| Maximum commands | 2,464 | 1,738 |
| Mean engine turns | 150.613 | 157.6698 |
| Average acquisitions | 28.8218 | 29.0664 |
| Auction sales | 32,360 | 35,890 |
| Average auction price | $146.68 | $138.38 |
| Mean developments | 58.9896 | 46.2288 |
| Mean winner wealth | $8,331.29 | $7,018.58 |
| Bankruptcies / seat exposures | 15,000 / 20,000 | 15,000 / 20,000 |

The paired mean difference is +2.4166 commands (+0.3925%); this is descriptive and not a statistical equivalence claim. Average engine turns decreased despite the small command increase, and the upper tail increased. By seat count:

| Seats | Jackpot mean commands | Removal mean commands | Change |
|---|---:|---:|---:|
| 2 | 448.995 | 493.073 | -8.94% |
| 3 | 555.597 | 580.936 | -4.36% |
| 4 | 636.907 | 620.134 | 2.70% |
| 5 | 692.733 | 666.208 | 3.98% |
| 6 | 756.525 | 718.323 | 5.32% |

Jackpot contributions $15,040,901; actual payout $12,093,979 across 20,047 positive collections; average positive collection $603.28, average match peak $1,348.45, maximum $5,162. The remaining $2,946,922 is aggregate terminal escrow. Control peak balances are notional, not real collectable money. PT-14 rendering stress at $168,000 remains valid. Development increased 27.60%, winner wealth 18.70%; property-level acquisitions, auction mean/max prices and development counts are retained in the complete [economic report](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt15/run-52018137729/ECONOMICS.json). Final wealth mean $2,082.82 vs $1,754.65 per seat; median zero in both. Classic ends with one solvent seat, so the 75% pooled bankruptcy frequency and 100% terminal top-wealth share follow the last-survivor ending and cannot independently establish economic punishment or runaway effects. Intermediate wealth trajectories were not measured. Recommendation: retain the approved Chill Zone mechanic and schedules; no silent balancing changes.

## Explicit limitations and findings

Mixed-difficulty jackpot games: Easy 932/3,328 seat exposures (28.00%), Medium 825/3,327 (24.80%), Hard 738/3,325 (22.20%). Homogeneous tables each yield 25% aggregate wins per exposure by construction; that does not establish policy strength. These results do not substantiate the intended Easy < Medium < Hard ordering. Difficulty-policy tuning and a seat-balanced comparative retest are separate potential remediation requiring an explicit decision; no AI strategy changes or strength guarantee are included in this closure.

Starting seat also matters. Canonical seat win shares in each 1,000-match cohort, listed in turn order:

| Seats | Seat win shares (%) |
|---|---|
| 2 | 38.1, 61.9 |
| 3 | 27.3, 35.1, 37.6 |
| 4 | 28.6, 27.7, 27.3, 16.4 |
| 5 | 31.0, 24.5, 21.5, 15.4, 7.6 |
| 6 | 29.2, 24.2, 17.0, 14.9, 9.3, 5.4 |

First seat wins 30.84% pooled vs 29.06% in control; pooled equal-opportunity benchmark is the mean of reciprocal seat counts, not 25%. Two-seat first mover is disadvantaged; five/six-seat early positions are advantaged. These descriptive results warrant investigation (including controlling seat/difficulty assignment) before claiming fair starting order. No starting-order changes authorized or made. Closing the requested security and economic-study scope records these limitations; production activation, unrestricted readiness and AI/seat fairness claims remain gated.

## Integration and CI disposition

Exact concurrent main baseline `6a246aa43fb0c2fe387f5030c01efeefe0771e3c`, 36 concurrent modified paths, no overlap with the 54 PT-15 paths or relevant Potopoly dependency changes. All 53 non-administrative PT-15 blobs (qualified implementation and archived evidence) preserved; only acceptance and roadmap records plus integration manifest added/updated. Evidence-only [skip ci] [CF-Pages-Skip] integration; no branch protection changes, no redundant test execution or deployment authorized. Closure effective only after verified main integration.
