# CA-04 — Differentiated Canasta computer opponents

Status: QUALIFIED AND CLOSED, effective upon verified integration into main (2026-12-26). CA-05 is qualified in the [multiplayer acceptance register](CA-05-MULTIPLAYER.md). No production activation.

## Strategy and trust boundary

The CA-02 engine remains the sole authority. The adapter constructs a whitelist observation: the actor's hand, current public melds/red threes, counts, current discard, public scores, turn/permission state, bounded legally observed discard/capture history, and legal witnesses whose card IDs belong to the actor. No stock order, other private hand identities, raw replay journal, or buried discard payload crosses into the strategy. Canonical validation happens outside the strategy. The bounded deterministic fallback uses an engine witness. Rejected internal candidate proposals are separately counted and never committed.

Easy uses simple card values, basic melds and opportunistic pile blocking. Medium uses developed multi-rank planning, strategic thresholds, moderate wild conservation, visible rank preferences, partnership and score-aware exit. Hard adds bounded beam search, estimated hidden-rank distributions and hypergeometric completion probability, opponent capture/discard evidence, defensive risk, natural-canasta preservation, partner burden, three-player solo/partnership evaluation, and risk-adjusted settlement. These are heuristics, not perfect information or a guarantee of monotonic win rates. Difficulty is configured separately per computer seat and persisted; legacy CA-03 saves migrate to Medium without changing the engine journal.

Candidate evaluation budgets are 32/72/128 for Easy/Medium/Hard; beam widths 2/5/9, up to 8 authority-validated proposals then deterministic fallback. The authority's canonical CA-02 witness search (including the CA-04 capture correction) is separate; measured end-to-end decision latency is reported rather than represented as a strict wall-clock deadline.

## Qualification

Dedicated tactical corpus includes canonical rule-position transformations, forced legal choices, differentiated action checks, defensive discard preferences, hidden-order and hidden-identity perturbations, malicious decision fallback, and legacy save migration. Complete seeded games start at zero in each seat profile, cycle homogeneous and mixed difficulty configurations, retain every initial/next deck and committed command, and report per-level outcomes, rejected internal proposals, timing, illegal committed commands, privacy violations and deadlocks. Thirty independent 100-match shards target 1,000 complete games per profile. The compressed JSONL corpus and checksums are intended for CA-08 reuse. A separate browser/publication job qualifies only changed difficulty selection, persistence and real computer turns; prior CA-02 and unaffected CA-03 results are retained.

No public catalogue or authenticated production activation.

## Corrective qualification

Original run 51986655289 retained 2,999 completed games and one deadlock trace, 160 tactical cases and the publication checkout failure. The correction rejects captures leaving a hand without any legal continuation, in both authorities, with two shared regression fixtures. Successful original match journals are replayed against the corrected authority to verify unchanged terminal hashes; only seed 3389300608 is resimulated. Browser/publication qualification uses the full shared build dependency closure. No unrelated suites or repeated AI simulations are authorized.


## Final acceptance register

| Gate | Verified outcome |
| --- | --- |
| Easy / Medium / Hard | PASS — distinct strategies and per-seat persisted difficulty |
| Tactical and privacy | PASS — 160 positions, 480 decisions, 480 perturbations, 160 fallback checks, 19 differentiated positions; zero illegal actions or private-information violations |
| Seeded complete matches | PASS — 1,000 each for two, three and four seats |
| Corrective recovery | PASS — 2,999 unchanged terminal hashes, 1,225,906 retained/prefix commands replayed, failed seed 3389300608 recovered in 422 commands and seven hands |
| Authority parity | PASS — 51 shared vectors, 204 transitions, 172 accepts, 32 atomic rejections, 830 projections, three complete matches; exact JS/Go bytes |
| Browser and publication | PASS — 3/3 difficulties, nine computer commands, retained selection, zero browser errors or external requests; 2,114 published files, 15,784/36,864 AI bytes |
| Evidence custody | PASS — original 157 member checksums; corrective 22 member checksums and all 26 archive entries independently rehashed from Git bytes |

- Original run [51986655289](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51986655289) and [evidence](../../../qualification/ca04/run-51986655289/).
- Corrective run [51988135566](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51988135566) and [evidence](../../../qualification/ca04/corrective-51988135566/).
- Exact qualified correction: `6b19cdcaef7aee507c0d63e0e6d06f06cdca93c3`; archive commit: `4b8000387f7d61961803dfcd5131dc652c74ff06`.
- Exact cross-engine SHA-256: `f88de70665a473d8d180098596a997beee43b60a034f9c58f708050a127d8661`.
- Integration against `daa9e02727738a9dbd824f2553b0b1bfcd52f1c8` retains 21 nonoverlapping concurrent 420Grow/HSM changes; no change to qualified Canasta runtime, test inputs or archived evidence.
- Original failed results remain permanently retained, not overwritten. No additional simulation or application tests are necessary for this integration. Strategy differentiation is established; monotonic difficulty win-rate superiority is not claimed.

CA-05 has qualified authenticated authoritative multiplayer, seat-bound commands, private projections, persistent match state and trusted permission deadlines. See [CA-05](CA-05-MULTIPLAYER.md). CA-06–CA-10 remain gated. BC-17 remains open.
