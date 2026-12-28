# TB-10 — Security, deterministic parity and endurance

Status: QUALIFIED AND CLOSED — PR #1889 merged; exact-source integration and permanent evidence verified. Dependency TB-09 formally closed at 6b056a7a1f098e609a6b09ba87d4d46f05fb9c35. Production remains locked until TB-11.

## Qualification scope

- Retain TB-03 rule fixture, TB-04 JavaScript AI and TB-07/08 authenticated persistence, lifecycle, moderation and history evidence where implementation hashes remain unchanged.
- Focused real PostgreSQL adversarial security: guest, room, seat, cross-room, private cards and kitty, fraudulent moves/declarations, score injection, malformed inputs, stale and duplicate requests, concurrent action serialization, immutable journal and account rate limiting.
- Focused real Chromium stored chat XSS: send an inert test payload through the authenticated UI, verify literal storage and text-only DOM rendering, reload, and verify outsider denial.
- Reuse the frozen TB-02/TB-03 shared JSON specification vectors for rare rule boundaries, secure shuffling and actual-engine comparison; execute independent final parity against exact source.
- New deterministic compressed JSONL corpus: actual authoritative Go bot policies at all three difficulties generate legal commands; the Go and JavaScript engines independently execute the same commands and compare a SHA-256 chain of canonical state, all five projections and receipt events after every action.
- 10 disjoint shards, 1,000 full matches and 10,000 settled hands per shard, including the hands within those matches. Every hand verifies 36 distinct played cards, legal AI action membership, legal transition, one score award and 162 trick points. All public/private views and kitty isolation are checked after every command. The target is 100,000 settled hands and 10,000 completed matches, not 100,000 additional hands beyond those matches.
- Record difficulty, trump calls, passes, Bate/Half-bate/made, run and Bella points, hand-score distribution, simulated match length and wall-clock duration. Frequencies are diagnostic, not imposed distributions.
- Scan the affected frontend dependency lockfile and the actual Go Tarabish/social service dependency graph. Document all findings and remediate release blockers.

Acceptance requires permanent archival and exact-source integration in addition to successful focused security, parity, endurance, retained persistence evidence and dependency scans. No production enablement in this milestone.

## Retained and corrective qualification evidence

[Original qualification #52375532448](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52375532448): frozen corpus, cryptographic shuffling, 20-hand/2-match pilot, npm and Go vulnerability scans passed. The security test did not compile because its Go `else` was incorrectly placed; the test syntax was corrected without modifying production code. [Retained archive receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/1de2b86e39d72143c42094e54a7954f7f1332f94/qualification/tb10/retained/RECEIPT.json): two original ZIPs and 16 member checksums verified from Git objects. [Corrective run #52379156716](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52379156716): authenticated PostgreSQL adversarial security and Chromium stored chat XSS passed. All ten endurance shards and the independent aggregate job passed. The complete permanent archive passed independent Git readback; final integration and closure receipts are retained.

## Final functional qualification — PASS

Exact corrective source: `f44a3b6d4a8a038f66328f5202ece27ef0026774`. [Aggregate job 162026885816](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52379156716/job/162026885816), artifact 18085709645, SHA-256 `2f5645e20aad260583b56488603aaa48c34e694c1d5b2281c32e8eafa39bc1bc`. Every shard passed Go and independent JavaScript actual-engine replay, and aggregate verification independently checked 60 internal member digests, all exact sources, unique fixture identifiers and exact coverage totals.

| Mandatory acceptance criterion | Verified result |
| --- | --- |
| Settled hands (including match hands) | 100,000 |
| Completed matches | 10,000 |
| Legal AI card plays | 3,600,000 |
| Deterministic commands | 4,745,290 |
| State and seat/spectator projections | 24,031,625 |
| Unique deterministic fixtures | 61,035 |
| Illegal AI plays | 0 |
| Duplicate or missing cards | 0 |
| Invalid transitions | 0 |
| Duplicate scoring awards | 0 |
| JavaScript/Go parity failures | 0 |
| Unauthorized disclosures | 0 |
| Unhandled exceptions | 0 |
| Authenticated PostgreSQL boundary and replay/concurrency | PASS; 15 adversarial command rejections, no rate-limit substitution |
| Stored chat XSS | PASS; literal database and DOM text, reload and outsider isolation |
| Secure shuffling | PASS; 128 distinct valid cryptographically seeded decks and deterministic recovery/domain separation |
| Dependency security | PASS; npm high-severity threshold and reachable Go vulnerability scan |

Diagnostic outcomes: 74,407 made, 24,672 bate and 921 half-bate. Bot decisions by difficulty: easy 1,262,521, medium 1,279,836, hard 1,263,968. These observed distributions are not acceptance thresholds. Detailed trump, declaration, points, match-length and duration distributions are in the aggregate JSON receipt; all are retained without rounding.

### Retained-source compatibility

TB-04 corrective source `7326c9af681aeb600d0c1f601c11e5337afcb029` and TB-10 exact source have identical Git blobs for JavaScript engine `82c658e25a92e33842510aa1d2e76f7c7b723e1b`, Go engine `9a309c15395c4c96c915f35e727e0d91bcdd8855`, and JavaScript AI `907d2169f647a832e83546fcee0a10fbcf6fa40c`. Retain TB-04's 10,000-hand JavaScript AI benchmark and corrective match evidence rather than rerun. TB-07 final PostgreSQL source `d69c3c787d5061c8392cdc42c6994040d0c427fd` retains identical Tarabish adapter, bot adapter, session state/action, rule framework, replay and random sources. TB-08 permanent archive source `fd3938784ebc97b5403c69dc738ef82845c74406` retains identical blobs for all those files and the Tarabish chat/history, session HTTP and room chat sources. TB-08 supersedes earlier social-specific changes; its moderation, history, room lifecycle and authenticated browser evidence is retained alongside the new adversarial tests. No production implementation change was needed in TB-10.

### Integration policy

The trigger inventory inspected 617 PR workflow events, identified 33 matching workflows and prepared branch-scoped guards for 155 unrelated jobs. Retain documentation qualification and independent exact-source gates, including the resource wrapper scope checks (not resource application suites). Temporary qualification/preparation workflows are excluded from the final candidate. Only evidence, tests, documentation and scheduler guards are integrated. Final closure requires successful PR qualification, permanent archive readback and verified merge into main; TB-11 remains locked until this is complete.

## Permanent qualification archive — PASS

[Final archive receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/77301bed30c7ce998aafb33bbbc07325fd6206b4/qualification/tb10/final/RECEIPT.json) at `77301bed30c7ce998aafb33bbbc07325fd6206b4`: all 12 final ZIPs (53,950,848 bytes), 66 member checksums and exact corrective source independently verified after the permanent Git push. The two original retained ZIPs and 16 internal checksums at `1de2b86e39d72143c42094e54a7954f7f1332f94` remain unchanged. Total: 14 permanent ZIP archives and 82 member checksums; all qualification evidence is sealed. No unrelated application tests are required to integrate this qualified source.

## Final integration and closure — PASS

[PR #1889](https://github.com/abvhiael/420-integrated-v0.1/pull/1889) merged at `4add3cf6b671cab0fed5dadc6281cecd8654f0af` on exact qualified PR head `5cb69d06c2bccc80d676fb8ced6ad80d11bf9ba1`. Final documentation qualification #52384188652 and the three exact-source checks (TB-10 #52384188194, ResourceProtocol scope #52384188978 and Resource 8A8 scope #52384188614) all passed. The dedicated scope gate's self-exclusion was corrected before merge; only documentation and integration checks ran on the final head. No application or resource suites were repeated. Of 33 final-head workflows, four passed and 29 skipped; 228 jobs skipped. GitHub reported overall `unstable` despite all applicable workflows succeeding; mergeability was confirmed, no protected source drift or overlap existed, and GitHub accepted the merge. Post-merge comparison verified all 63 pinned integration paths unchanged and preserved 16 disjoint concurrent A Bud's Life artwork paths. [Permanent closeout receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/main/qualification/tb10/closeout/RECEIPT.json). TB-10 is formally closed. BC-18 remains open and production stays locked until TB-11.
