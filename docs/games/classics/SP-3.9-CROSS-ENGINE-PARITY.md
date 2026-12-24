# SP-3.9 — JavaScript and Go canonical parity

Status: QUALIFIED and CLOSED — integrated into main, 2026-12-23 (Saskatchewan local date).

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

## Final acceptance register

| Criterion | Result |
|---|---|
| Deck identity, seeded shuffle, dealing and dealer rotation | PASS — 38 records |
| Bidding sequences and full seat projections | PASS — 120 states |
| Legal cards and trump restrictions | PASS — 6 explicit records and all trick-state projections |
| Trick winner and intermediate trick states | PASS — 4 winner vectors and 530 states |
| Partnership scoring, bag accumulation and Nil arithmetic | PASS — 33 explicit results and 2 exhaustive result digests |
| Completed-hand settlement ledgers and reviews | PASS — 24 records |
| Match winner and full lifecycle projections | PASS — 8 victory vectors and 912 match states |
| Invalid-state rejection | PASS — 37 shared cases |
| Deterministic complete matches | PASS — seed 42: 10 hands, 561–571 (continued from 501–501); seed 7: 6 hands, 300–580 |
| Strict complete JSON result comparison | PASS — 1,714/1,714 records; zero mismatches |
| Unchanged production engines and earlier fixture identity | PASS |
| Original artifact archival and independent repository readback | PASS |

Exact source `526fdb83a08af740c8f4fdc4f3594664a85a4e38`; [qualification run #51499687245](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51499687245), job 159154991911, SUCCESS. Both engines emitted 1,714 actual canonical records, all matched. Common canonical SHA-256 `ab4edc2fe2fe5f9766f83350ce0e3175e5e604b337b336e29d3cc89dd5aa2f21`. Ordinary scoring 177,450 tuples per engine, digest `302975cd09dc44df2d0932f4cd57b938f718c71ee2df6519648df7d2545b59b5`; Nil scoring 28,350 tuples per engine, digest `0b2308d06146346e61859a6e23a917e5816305121ad38a7919ecf3e1384cdaf3`. Both independently computed ordered digests agree. Complete matches exercised 16 hands and 832 legal card plays per engine. Prior engine and fixture sources preserved; prior publication and implementation qualification reused, not represented as rerun.

Artifact 17732824890, 500,419 bytes, SHA-256 `623fe4bd7cf50f454b80a9ac23c0103a0c9b7c830e42a987b241f94e8a699206`. Independent downloaded-artifact verification passed ZIP CRC, eight member-manifest checksums and direct full JSON comparison. [Archival workflow #51501042820](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51501042820), job 159159429094, SUCCESS. Permanent archive commit `6a685ebe7a3480681986aa630f097da4c75dc8ff` retains exact original ZIP with all nine members (both full engine output files retained inside ZIP to avoid duplicate 20 MB files), seven extracted small members, original run/job/artifact metadata, job log, archival SHA-256 manifest and verification script. Independent fetched Git readback rechecked all 12 manifest objects, ZIP and member checksums, source/fixture checksums at the qualified commit, strict canonical equality, scoring digests and negative/complete match outcomes. Evidence: [qualification/sp3.9](../../../qualification/sp3.9/).

Integration: main first parent `afc02e2eb79bf624992541f230265e9ccb41fb0a`, verified archive second parent `6a685ebe7a3480681986aa630f097da4c75dc8ff`. Main had not advanced beyond the qualification base at integration. Non-force merge with administrative CI skip; no mandatory status checks reported. Reconciliation changes only this register and both canonical roadmaps relative to the archived branch. The exact qualified original register remains available at the source commit. SP-3 rules-engine scope is closed. Full graphical gameplay, AI, authenticated multiplayer and durable persistence, and production activation remain gated; no production deployment claim.
