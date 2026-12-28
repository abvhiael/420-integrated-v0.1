# TB-10 — Security, deterministic parity and endurance

Status: IN PROGRESS. Dependency TB-09 formally closed at 6b056a7a1f098e609a6b09ba87d4d46f05fb9c35. Production remains locked until TB-11.

## Qualification scope

- Retain TB-03 rule fixture, TB-04 JavaScript AI and TB-07/08 authenticated persistence, lifecycle, moderation and history evidence where implementation hashes remain unchanged.
- Focused real PostgreSQL adversarial security: guest, room, seat, cross-room, private cards and kitty, fraudulent moves/declarations, score injection, malformed inputs, stale and duplicate requests, concurrent action serialization, immutable journal and account rate limiting.
- Focused real Chromium stored chat XSS: send an inert test payload through the authenticated UI, verify literal storage and text-only DOM rendering, reload, and verify outsider denial.
- Reuse the frozen TB-02/TB-03 shared JSON specification vectors for rare rule boundaries, secure shuffling and actual-engine comparison; execute independent final parity against exact source.
- New deterministic compressed JSONL corpus: actual authoritative Go bot policies at all three difficulties generate legal commands; the Go and JavaScript engines independently execute the same commands and compare a SHA-256 chain of canonical state, all five projections and receipt events after every action.
- 10 disjoint shards, 1,000 full matches and 10,000 settled hands per shard, including the hands within those matches. Every hand verifies 36 distinct played cards, legal AI action membership, legal transition, one score award and 162 trick points. All public/private views and kitty isolation are checked after every command. The target is 100,000 settled hands and 10,000 completed matches, not 100,000 additional hands beyond those matches.
- Record difficulty, trump calls, passes, Bate/Half-bate/made, run and Bella points, hand-score distribution, simulated match length and wall-clock duration. Frequencies are diagnostic, not imposed distributions.
- Scan the affected frontend dependency lockfile and the actual Go Tarabish/social service dependency graph. Document all findings and remediate release blockers.

Acceptance remains pending until all focused security, actual-engine parity, endurance, persistence evidence, dependency scans, archival and integration checks pass. No production enablement in this milestone.
