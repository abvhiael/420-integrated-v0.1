# MJ-3.5 — Traditional special hands

**CLOSED — traditional special-hand qualification, permanent archival and repository integration (2026-12-21 Saskatchewan local date).**

Normative authority: hong-kong-mahjong-bonggoggles-v1 revision 1.0.0, immutable blob d93a159a74e08ced2f2595b3838f1f449df022a3. The selected external reference was unavailable and the comparison-based frozen profile was expressly approved in MJ-3.1. No catalogue, faan, overlap or settlement rules are revised.

The existing exhaustive structural evaluator accepts standard hands, seven distinct pairs, and thirteen orphans; Great Flowers is an immediate nonstructural win. Both scoring implementations now retain all matched special-hand labels independently of the winning score interpretation, without changing the authoritative settlement result contract or paying twice. Opening limit eligibility requires East for Heavenly Hand, non-East for Earthly Hand, no declarations or Kong chain, and the corresponding trusted win event. Hidden Treasure requires self-draw or a discard completing the pair, not the separately classified added-Kong robbery event. All eight traditional bonuses end the hand immediately and cannot be scored as a subsequent ordinary win.

Qualification covers all eighteen frozen special hands, positive and negative predicates, exact award values/exclusions, overlapping limit precedence, all 27 Nine Gates suit/rank cases and all 13 Thirteen Orphans duplicate choices, and special-hand scoring parity across 101 fixed cases. Actual hand-engine transitions exercise immediate Great Flowers during initial deal and live draw plus post-opening Seven Pairs and Thirteen Orphans discard claims. The scoring change directly affects the previously qualified conventional scorer and hand reducer; run those dependent suites only. Existing 10 KiB JS scoring budget remains unchanged. MJ-3.2 wall-only evidence remains applicable. No UI, network service, production activation or deployment changes.

## Final acceptance register

| Requirement | Result |
| --- | --- |
| Seven Pairs; Little Three Dragons; Three Great Scholars; Little Four Winds; Great Four Winds | PASS |
| All Honours; All Terminals; Jade, Ruby and Pearl Dragon; Hidden Treasure | PASS |
| Nine Gates; Four Kongs; Thirteen Orphans; Heavenly Hand; Earthly Hand; Great Flowers; Green Goddess | PASS |
| Positive and negative recognition of every frozen catalogue entry | 18/18 PASS |
| JavaScript special-hand qualification | 105/105 PASS |
| Go special-hand qualification | 2 top-level tests, 107 total PASS entries including subtests |
| Exact JS/Go recognition and settlement | 101/101 PASS |
| Nine Gates combinations; Thirteen Orphans duplicate choices | 27/27 and 13/13 PASS |
| Actual special-hand wins; exact transition parity | 4 scenarios; 19 identical states PASS |
| Directly dependent conventional scoring regression | 50 JS tests, 355 Go PASS entries, 304 scoring parity and 294 oracle comparisons PASS |
| Directly dependent hand regression | 13 JS tests, 19 Go PASS entries, 16 replay scenarios, 842 identical states and 11 matching rejections PASS |
| Frozen ruleset, source budget and existing settlement contract | PASS |
| Permanent archive and independent checksums | 17/17 PASS before and after archival |

Candidate `74587fe6be80243a48ef7cc71beced6a3484e3d7` qualified in [run 50942440505](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50942440505). Archive job 157262319411 independently verified evidence and repository readback at `13c92a0f2706a1dd6668256413efdd15b5f6d433`. [Permanent evidence](../../../qualification/mj3-5/).

Main baseline `6b6cbdab14d5f3d3b920903ed61e2ac0ef38bc14` includes nine intervening DOOBR RM08 commits; reconciliation found no overlapping changes or unexpected differences in the relevant frontend, Go service, Go module or frozen specification. Exact qualified source and archived evidence blobs are integrated, excluding the isolated runner tree. Frozen ruleset and previously qualified wall and hand reducer source remain unchanged. Closure concerns the assigned special-hand catalogue and directly dependent scoring/hand qualification only; further rules-engine milestones and live integration remain separate. No implementation tests restarted for closure.
