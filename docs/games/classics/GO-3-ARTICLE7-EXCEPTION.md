# GO-3 authorized Article 7(1) qualification exception

**Decision:** 2026-12-20, owner-authorized revised release scope for PR #1728. Exhaustive automated life-and-death adjudication is not a mandatory GO-3 release criterion. The owner directs retention of all implementation and successful evidence, bilateral score agreement, hypothetical dispute resolution and resumption; further experimental solver work is discontinued for this milestone. No production activation is authorized.

## Immutable baseline

- Exact implementation: `82fdccf63cd0554fe13bc1f11969b0a714b67678`.
- [Retained reference verdicts](GO-3-evidence/local-82fdccf/reference-verdicts.json), Git blob `d0d848387cddea9dc71dbe7bfbc09f230245f2a2`, SHA-256 `d6d3a42b54142ff97511dbd0b1920529e319ef455d2c435677b6a41b39ffd076`.
- 112 executed in each local engine, 60 correct, 52 unknown (22 expected alive, 30 expected dead), zero contradictory verdicts. Complete local parity, not a new full service integration run.
- The exhaustive research gate **FAILS** and remains available using `GO3_STRICT_REFERENCE=1`. No unknown is recorded as passing.

## Exact authorized unknowns

| Example | Point | Expected | Actual |
|---|---:|---|---|
| 3 | 0 | alive | unknown — excepted |
| 3 | 5 | alive | unknown — excepted |
| 3 | 95 | alive | unknown — excepted |
| 4 | 4 | alive | unknown — excepted |
| 4 | 7 | alive | unknown — excepted |
| 4 | 39 | alive | unknown — excepted |
| 4 | 76 | alive | unknown — excepted |
| 6 | 3 | dead | unknown — excepted |
| 6 | 6 | dead | unknown — excepted |
| 6 | 19 | dead | unknown — excepted |
| 11B | 6 | dead | unknown — excepted |
| 11B | 43 | dead | unknown — excepted |
| 15 | 323 | alive | unknown — excepted |
| 15 | 228 | dead | unknown — excepted |
| 15 | 248 | dead | unknown — excepted |
| 15 | 266 | dead | unknown — excepted |
| 15 | 286 | dead | unknown — excepted |
| 16 | 228 | dead | unknown — excepted |
| 16 | 304 | dead | unknown — excepted |
| 16 | 343 | dead | unknown — excepted |
| 16 | 114 | dead | unknown — excepted |
| 16 | 192 | dead | unknown — excepted |
| 17 | 304 | alive | unknown — excepted |
| 17 | 266 | dead | unknown — excepted |
| 17 | 346 | dead | unknown — excepted |
| 17 | 152 | dead | unknown — excepted |
| 17 | 230 | dead | unknown — excepted |
| 19 | 0 | dead | unknown — excepted |
| 19 | 6 | dead | unknown — excepted |
| 19 | 2 | alive | unknown — excepted |
| 19 | 4 | alive | unknown — excepted |
| 19 | 42 | alive | unknown — excepted |
| 20 | 0 | alive | unknown — excepted |
| 20 | 2 | alive | unknown — excepted |
| 20 | 4 | alive | unknown — excepted |
| 20 | 6 | alive | unknown — excepted |
| 20 | 42 | alive | unknown — excepted |
| 21 | 0 | alive | unknown — excepted |
| 21 | 6 | alive | unknown — excepted |
| 21 | 2 | dead | unknown — excepted |
| 21 | 4 | dead | unknown — excepted |
| 21 | 42 | dead | unknown — excepted |
| 23 | 5 | alive | unknown — excepted |
| 23 | 20 | alive | unknown — excepted |
| 23 | 57 | alive | unknown — excepted |
| 23 | 1 | dead | unknown — excepted |
| 23 | 3 | dead | unknown — excepted |
| 23 | 7 | dead | unknown — excepted |
| 23 | 19 | dead | unknown — excepted |
| 23 | 21 | dead | unknown — excepted |
| 23 | 76 | dead | unknown — excepted |
| 25 | 38 | dead | unknown — excepted |

## Revised release gate

All 112 references remain in the existing tests. The identity, expectation and order of each reference must match the SHA-256-pinned baseline. All 60 proven verdicts must remain correct, and any new contradiction, lost proof, missing assertion, unapproved unknown or disagreement between engines is a failure. An excepted unknown may improve to its correct verdict. The release gate and exhaustive research gate are separately reported. Existing gameplay engine, proof safeguards, score agreement, ko-specific hypothetical confirmation, Article 9 resumption, scoring rules, clocks, persistence, and qualified evidence remain unchanged. No change to branch protection or other security gates is authorized.

Existing unknown groups are eligible for bilateral player agreement and resumption. Proven contradictory score proposals remain rejected by both seats. The milestone does not claim an exhaustive automated solver or deployment. Actual repository merge verified: PR #1728 merged to main at `f65e7586c5bd1d157f01d84e08652b6cf6bab7d9`. GO-3 formally closed on 2026-12-20; no production activation.
