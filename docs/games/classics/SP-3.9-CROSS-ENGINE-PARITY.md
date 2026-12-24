# SP-3.9 — JavaScript and Go canonical parity

Status: qualification candidate — exact-checkout direct comparison pending.

SP-3.2 through SP-3.8 implemented and independently qualified the frozen partnership Spades rules in both engines. SP-3.9 uses those production implementations directly rather than duplicating rules in a test-only engine. The prior normative JSON corpus is retained byte-for-byte and the new versioned `spades-v1-parity-vectors.json` declares it, adds explicit shared invalid-state cases, and adds a second deterministic complete match (seed 7, independently calculated exact-contract bids, final score 300–580). The prior seed 42 complete match retains the 501–501 tie and 561–571 victory. Exact-contract bids in the new fixture are deterministic test input only, not AI strategy.

The JavaScript emitter and focused Go test run the same cases and emit actual full canonical state, legal commands and all four seat projections for every bidding and trick state; complete settlement ledgers and reviews, all match-command projections, deterministic decks/deals, legal-card and winner cases, scoring/Nil arithmetic, and rejection outcomes. Explicit independent reference results remain assertions, not substitutes for actual outputs. The ordinary and Nil exhaustive streams cover all 177,450 and 28,350 attainable input tuples respectively; every complete ordered result tuple contributes to an independently computed SHA-256 digest in each engine. Both counts and digests must agree. Error text is not normative: rejection outcome and no match mutation are checked. Random production creation, clocks, application authentication, persistence and UI are outside this deterministic comparison.

The strict comparator requires the complete expected record inventory from all eight vector files; duplicate keys, missing/unexpected records, numeric/boolean/null differences, array order changes, differing state or projection fields, score and review discrepancies, and mismatched exhaustive digests are failures. Only object key ordering is ignored. It retains raw independently generated JSON, category counts, both canonical digests, fixture digests, mismatch paths, source identity and test logs. No previous implementation qualification is represented as a newly executed pass. Previous publication evidence applies only if the production source modules and prior corpus are byte-identical. No full web build, browser, unrelated game, deployment, or ResourceProtocol qualification is required for a parity-only change. Production activation remains gated.

## Reproduction

From repository root (Node 22, Go version declared in go.mod, Python 3):

```sh
mkdir -p qualification/sp3.9
node bong-goggles/web/scripts/qualify-sp39-parity.mjs qualification/sp3.9/javascript.json
SP39_OUT="$PWD/qualification/sp3.9/go.json" go test -count=1 -v -run '^TestCanonicalCrossEngineParity$' ./packages/spadesdeck
python3 bong-goggles/web/scripts/compare-sp39-parity.py docs/games/classics/spades qualification/sp3.9/javascript.json qualification/sp3.9/go.json qualification/sp3.9/report.json
```
