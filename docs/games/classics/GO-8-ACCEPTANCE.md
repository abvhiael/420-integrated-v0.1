# GO-8 — Scoring agreement and game review

Status: CLOSED — merged to main; GO-8 technical qualification complete.

Candidate: `f4d77f19b3927c8189a59050e6cda124615c54d9`. Dedicated [run #50741456658](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50741456658), backend and Chromium jobs successful. No production activation.

## Acceptance register

| Requirement | Disposition / evidence |
|---|---|
| Two consecutive passes; frozen active board; disputed scoring, hypothetical Article 7 confirmation, ko-specific passes and Japanese resumption | PASS — canonical GO-3 transitions retained; GO8 scoring/replay and GO3 confirmation regression |
| Whole-group dead marking and restoration, seki exclusion, dame/neutral, territory boundaries, life/death | PASS — retained GO-3 rules qualification, GO3ScoringLegalProjection, GO3AuthoritativeScoreAcceptance, GO3DerivedSekiClassification, GO3Article8Classification |
| Colour-coded overlays; provisional/final totals, prisoners, komi and acceptance indicators | PASS — GO8ScoreProjection and authenticated Chromium scoring scenario |
| Mutual agreement, invalidation on changed proposals, rejection of unilateral/contradictory results | PASS — authoritative scoring regressions and GO8ScoringPostgres |
| Concurrent consent and scoring restart recovery | PASS — GO8ScoringPostgres, GO8ScoringProcessRestart (distinct OS PIDs, sequence 4→5); Chromium refresh |
| AI scoring proposals and agreement | Existing qualified GO-4 canonical AI policy retained; browser-local worker continues to use it. No new AI scoring-policy change claimed. |
| First/previous/next/final deterministic replay and captured coordinates | PASS — GO8 JavaScript tests and two authenticated Chromium scenarios |
| Optional post-game analysis | PASS — Chromium worker heuristic suggestion; advisory only |
| SGF FF[4] export, handicap, pass, resignation, timeout, scored result | PASS — GO8 JavaScript and Chromium export assertions |
| Completed-match immutability, participant-only review, outsider denial, bounded journal | PASS — GO8ScoringPostgres, compact journal rejection and Chromium review scenarios |

Eight focused Go tests, four JavaScript tests and two authenticated Chromium scenarios passed; actual service and frontend builds succeeded. Existing applicable GO-3/GO-4 evidence is retained. The independent archive check computed both ZIP SHA-256 digests, matched GitHub artifact metadata, verified all eight internal SHA256SUMS entries, confirmed both candidate files and checked test logs. Original ZIPs retained byte-for-byte; [manifest](GO-8-QUALIFICATION.json).

The review endpoint is separate from the bounded 4 KiB private projection; completed journal reads verify participant authority and persistent rules history. Review and heuristic analysis do not submit match actions. Production activation remains separately gated.

## CI accountability

Dedicated isolated qualification branch contained only GO-8's workflow. Reuse the successful run; evidence and closure commits are administrative and use `[skip ci]`. No additional qualification is required merely to archive evidence.

## Formal closure

2026-12-21: [PR #1737](https://github.com/abvhiael/420-integrated-v0.1/pull/1737) merged into `main` as `811ca88ca1452b1cf02a611494c0c980afded3d8`. Qualified candidate is an ancestor; evidence-only archive commit `1f370569dd2e3aef31d3ebb5fec98bd82e630fe0` retained. The twelve intervening main commits concerned LIFTd (41 paths, no GO-8 file overlap). No implementation requalification was triggered intentionally; production deployment/activation remains outside GO-8. GO-8 is formally closed.
