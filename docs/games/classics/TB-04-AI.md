# TB-04 — Artificial intelligence and partnership strategy

Status: implementation candidate; qualification pending. Dependency: [TB-03](TB-03-ENGINE.md).

## Implementation
The JavaScript module `packages/tarabish/ai.mjs` implements Easy, Medium and Hard as one observation-only policy interface. `chooseAction(seatProjection, seat, difficulty, memory, options)` returns a legal-action payload and updated per-seat public observation memory. The host constructs the normal TB-03 command and applies it through the authoritative engine. No direct authority-state input, opponent packet, hidden kitty or future deal is accepted. This module is used by future local and multiplayer hosts; Go host/service integration remains TB-07, not a second unqualified AI implementation. No UI, existing game, launch permission, engine or shared web package changes.

Easy evaluates the six visible cards, values trump Jack/Nine, trump length, runs and Bella, respects forced calls, plays a simple partnership-aware winning/discard policy and takes legal declaration opportunities. Easy adjusts its calling threshold by three points when leading near the target or trailing an opponent near the target. Medium adds match-score-dependent calling thresholds, trump distribution and run potential, tracks all observed plays and suit exhaustion, protects non-trump points, extracts trump, evaluates partnership danger and adjusts to contract position. Hard retains those policies and estimates unseen holdings by constrained randomized assignment using only observable plays and public revealed runs/Bella. It compares candidate plays by bounded common-sample legal rollouts, including expected contract settlement and terminal match utility. All hypotheses respect inferred voids, obligatory trumping and overtrumping, known public holdings and remaining seat counts. Incomplete history or infeasible samples falls back to Medium; no hidden state fallback. The production default is eight hypothetical holdings, at most four leading candidates early and all legal candidates late, bounded assignment search. Bot seed is separate from actual shuffle entropy; seeded replay is a test feature, never future-deck knowledge.

Every bot announces legitimate runs on its first turn, reveals all maximal claims at the second turn, and claims Bella through the engine's legal opportunities. All moves are selected from the current legal set. Seat memory resets at match/hand changes; public observations are accumulated from last completed trick, plus the live trick. Real-time deadlines and reconnect delivery of historical public observations belong to host integration.

## Qualification and acceptance
The scoped driver `packages/tarabish/testdata/verify-tb04.mjs` executes actual engine commands, never a mock scoring path. Qualification compares three difficulty pairs on 5,000 independently seeded deals, each replayed with partnerships swapped (10,000 hands, 360,000 plays). A paired-deal 95% confidence interval for stronger-tier point advantage controls for deck and seating effects; no win-rate claims without measured results. Additional complete matches, exact seeded reproducibility, forced calls, declaration legality, hidden-state invariance, explicit inference and sampled-holding consistency checks run independently. Execution-time budgets are measured on the qualification runner (mean under 5 ms for Easy/Medium and 30 ms for Hard); these are engine-policy timings, not UI/network latency. Report observed tail timings and no production throughput guarantee.

| Gate | Acceptance |
| --- | --- |
| TB04-01 | Legal play and complete match progression across three tiers |
| TB04-02 | Six-card valuation, compulsory call, strategy and match-score adjustments |
| TB04-03 | Correct manual run/Bella timing and independent declarations |
| TB04-04 | Hidden-information isolation, constrained inference and repeatable sampling |
| TB04-05 | Statistically differentiated paired performance; 10,000 hands |
| TB04-06 | Bounded execution time, exact-source evidence and integration |

TB-05 tabletop, TB-06 local sessions, TB-07 authoritative multiplayer, and later milestones remain separate. No release activation.
