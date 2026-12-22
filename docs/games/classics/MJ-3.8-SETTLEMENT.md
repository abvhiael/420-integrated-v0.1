# MJ-3.8 — Scoring and settlement

**CLOSED — scoring and settlement qualification, permanent archival and repository integration (2026-12-21 Saskatchewan local date).**

Normative authority: frozen hong-kong-mahjong-bonggoggles-v1 revision 1.0.0, blob d93a159a74e08ced2f2595b3838f1f449df022a3. Existing qualified wall, hand and scoring sources are unchanged. Minimum 3 faan; maximum 13; fixed-limit/exclusive/ordinary precedence and exclusions remain as frozen. Discard and added-Kong robbery charge only the payer; self-draw and Great Flowers charge each opponent half base points. Dealer multiplier is exactly one. Draws exchange zero; all balances sum to 100,000 virtual points, negative balances permitted.

New authoritative match controllers own private state and accept only hand commands, never caller-supplied scores, balances or result snapshots. The strict JSON command ingress in Go and the JavaScript field allowlist reject unknown fields including score/points. Match hand numbers reject stale operations across hands; a terminal result is appended and accumulated once. The Go controller serializes operations with a mutex; both return detached snapshots. Full snapshots contain hidden tiles and are trusted engine data only, not client projections. Authentication, persistence and network projection are later integration scope. Secure production constructors randomize initial dealer and shuffle every hand; deterministic fixture constructors are test-only. Dealer retains on win/draw, rotates on nondealer win, prevailing wind advances every four rotations, match ends after sixteen rotations with tied placements and no bankruptcy cutoff. Fresh hands retain accumulated points but no old tiles.

Each ledger record includes human-readable award labels and faan values, uncapped total, cap reduction, paid faan/base points, non-additive matched-limit identities, exact deltas and payment explanation. The match verifies the explanation and conserved totals before accepting the authoritative hand result. Existing scorer remains sole source of winning eligibility and awarded patterns.

Qualification: exhaustive 176 legal faan/seat/payer payment combinations (3–13), below-minimum and invalid points rejection, actual capped self-draw, discard and added-Kong robbery wins, explicit forged score/points/result rejection, detached snapshot protection, real exhausted draw and full 31-hand match (14 dealer retentions, 16 rotations, all four winds, negative balances and tied placement), exact JS/Go match-state parity. Reuse earlier scoring, wall and hand qualification pinned to unchanged blobs. New module budget 12 KiB; full publication/browser integration remains at applicable milestone. No unrelated CI or production activation.

## Final acceptance register

| Requirement | Result |
| --- | --- |
| Canonical scoring, minimum 3, maximum 13, special precedence and prohibited double counting | PASS — retained exact qualified scoring/hand/wall dependencies |
| Deterministic self-draw, discard and added-Kong robbery payments; dealer multiplier one | PASS |
| Draw zero settlement, conservation of 100,000 virtual points | PASS |
| Complete match accumulation, dealer retention and rotation, all four prevailing winds | PASS |
| Negative balances and tied final placements | PASS |
| Human-readable award breakdown, cap reduction, matched limits and payment explanations | PASS |
| Authoritative command ingress rejects client scores and balances; stale/duplicate commands rejected | PASS |
| JavaScript qualification | 7/7 PASS |
| Go qualification | 3 top-level tests; 7 total PASS entries including subtests |
| Exact payment comparisons | 176/176 |
| Actual match transitions | 4 scenarios, 310 identical states, 28 matching rejections |
| Settled hands | 34; complete 31-hand match with 16 rotations |
| Permanent evidence and independent checksums | 8/8 PASS before and after archival |

Candidate `6b6361c037fe942a2ccc8a5bb00faca9d69f1013` qualified in [run 50952713088](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50952713088). Archive job 157296610225 independently verified evidence and repository readback at `252fc6b2f568dd8cf6e04548e9eb995b30e89ffe`. [Permanent evidence](../../../qualification/mj3-8/).

Main baseline `a97131788fc6a1d351faa259571dbcdf32014da7` includes sixteen intervening DOOBR RM10 and SmokeSignals SS-06 commits; reconciliation found no overlapping changes or unexpected differences in the relevant frontend, Go service, Go module, frozen specification or retained Mahjong evidence. Exact qualified source and evidence blobs are integrated, excluding the isolated runner tree. Closure concerns the assigned match scoring and settlement rules-engine scope; authenticated integration, persistent recovery, client projection and deployment remain separate. No implementation tests restarted for closure.
