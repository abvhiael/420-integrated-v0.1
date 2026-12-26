# CA-04 — Differentiated Canasta computer opponents

Status: implementation candidate; tactical, publication, browser and simulation qualification pending.

## Strategy and trust boundary

The CA-02 engine remains the sole authority. The adapter constructs a whitelist observation: the actor's hand, current public melds/red threes, counts, current discard, public scores, turn/permission state, bounded legally observed discard/capture history, and legal witnesses whose card IDs belong to the actor. No stock order, other private hand identities, raw replay journal, or buried discard payload crosses into the strategy. Canonical validation happens outside the strategy. The bounded deterministic fallback uses an engine witness. Rejected internal candidate proposals are separately counted and never committed.

Easy uses simple card values, basic melds and opportunistic pile blocking. Medium uses developed multi-rank planning, strategic thresholds, moderate wild conservation, visible rank preferences, partnership and score-aware exit. Hard adds bounded beam search, estimated hidden-rank distributions and hypergeometric completion probability, opponent capture/discard evidence, defensive risk, natural-canasta preservation, partner burden, three-player solo/partnership evaluation, and risk-adjusted settlement. These are heuristics, not perfect information or a guarantee of monotonic win rates. Difficulty is configured separately per computer seat and persisted; legacy CA-03 saves migrate to Medium without changing the engine journal.

Candidate evaluation budgets are 32/72/128 for Easy/Medium/Hard; beam widths 2/5/9, up to 8 authority-validated proposals then deterministic fallback. The authority's frozen CA-02 witness search is separate; measured end-to-end decision latency is reported rather than represented as a strict wall-clock deadline.

## Qualification

Dedicated tactical corpus includes canonical rule-position transformations, forced legal choices, differentiated action checks, defensive discard preferences, hidden-order and hidden-identity perturbations, malicious decision fallback, and legacy save migration. Complete seeded games start at zero in each seat profile, cycle homogeneous and mixed difficulty configurations, retain every initial/next deck and committed command, and report per-level outcomes, rejected internal proposals, timing, illegal committed commands, privacy violations and deadlocks. Thirty independent 100-match shards target 1,000 complete games per profile. The compressed JSONL corpus and checksums are intended for CA-08 reuse. A separate browser/publication job qualifies only changed difficulty selection, persistence and real computer turns; prior CA-02 and unaffected CA-03 results are retained.

No public catalogue or authenticated production activation.

## Corrective qualification

Original run 51986655289 retained 2,999 completed games and one deadlock trace, 160 tactical cases and the publication checkout failure. The correction rejects captures leaving a hand without any legal continuation, in both authorities, with two shared regression fixtures. Successful original match journals are replayed against the corrected authority to verify unchanged terminal hashes; only seed 3389300608 is resimulated. Browser/publication qualification uses the full shared build dependency closure. No unrelated suites or repeated AI simulations are authorized.
