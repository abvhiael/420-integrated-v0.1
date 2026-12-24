# SP-9 — Security, concurrency and endurance

Status: QUALIFIED and CLOSED — integrated into main, 2026-12-24 (Saskatchewan local date).

## Security corrections

Spades authenticated reads now use DB-backed per-principal budgets: 180 ordinary reads and 20 history/statistics/leaderboard reads per minute, separately from the shared 60 Spades mutation budget (including match creation). Existing 4,096-byte strict JSON, duplicate-property rejection, same-origin/session gates and eight-second deadlines remain. History and statistics reject oversized persisted records and stop processing on context cancellation; terminal summaries cannot exceed the canonical 200-hand limit. Statistics remain full-career; no silent truncation. Legacy generic room chat rejects Spades rooms so moderation cannot be bypassed through an alternate message stream. The bot worker uses row-level SKIP LOCKED for contended matches; human transitions retain exclusive locking and revision CAS. Computer choices require bounded, coherent seat-local card/count/bid/trick projections before parsing or rollout. Hard remains six sampled worlds, at most thirteen candidates and fifty-two cards per rollout. No canonical gameplay, scoring, UI, migration, wallet, wagering or dependency manifest changes.

## Qualification and acceptance

- Existing SP-6/SP-7 and SP-8 evidence retained for unchanged behavior. New focused authenticated PostgreSQL adversarial tests cover session and origin, seat identity, private card projections, bidding/turn/ownership/follow rules, strict body and replay controls, private invitation acceptance, chat moderation/alternate channel denial, result injection and post-completion rejection. Exact identical retries may return current state but cannot append another event.
- Actual DB-backed read/write budgets across paths and principals. Twelve simultaneous distinct commands at one revision yield exactly one transition; twelve identical retries return the same revision. Four concurrent complete four-human matches use verified real fixture sessions per action and direct service calls for accelerated commands, bypassing only the separately tested HTTP minute bucket. Compare revision, room isolation, canonical completed history, journal continuity and single terminal result; measure retained heap after GC.
- Two due computer rooms, one held locked; another must progress without waiting. Cancel a contended transaction, prove no partial event, commit/replay across actual isolated PostgreSQL restart and separate backend process. Apply exact deployment grants with a restricted role, deny history mutation and detect overprivileged grants.
- 10,000 distinct complete seeded matches (four disjoint shards of 2,500), actual trusted Go Match transitions compared to independent legal play/trick and scoring oracle. Bids selected around planned fixture outcomes, not a claim about computer skill. No seed/deal provided by untrusted online user. Observe Nil success/failure, sets, bags and penalties, terminal state, sampled restore and retained heap/goroutines. Separately qualify real bounded Hard decisions across a complete hand and malformed projection rejection. Shards use non-race Go for endurance, focused security/concurrency uses race detection.
- Build affected service with existing patched Go 1.26.12, verify Go module checksums, dependency graph and reachable vulnerability scan. Confirm Spades-specific source imports and APIs have no 420Bet, wagering, escrow, token transfers or mandatory wallet authentication. Existing ordinary feed XP behavior remains outside match scoring. No production activation, physical devices, external 420ID or Neon operational claim; owner-deferred live 420ID HTTP 503 remains separate.

No unrelated ResourceProtocol, Resource 8A8, authentication, runtime or application workflow dispatch; stage code using administrative skip, trigger only dedicated exact-scope qualification, retain all passing shards on correction. Qualification and closure require actual successful results and permanent evidence.

## Endurance corrective scope

Primary run #51660986450: exact scope, 56 Hard decisions (41.160 ms maximum), all four race-detected authenticated PostgreSQL tests, four concurrent full matches (50 hands, 2,845 accelerated commands plus one earlier exclusive winning command), request limits, cold recovery and grants passed. Dependency build and module integrity passed; original import verifier falsely matched explanatory wallet-free HTML. Corrective run #51661467041 verified 31 Spades-specific source files and no reachable vulnerabilities with Go 1.26.12. No production source changed after the primary run.

All four original endurance shards reached their final coverage assertion, after 10,000 matches, 90,933 hands and 4,728,516 legal card plays. Each failed only the aggregate scoring diversity assertion; no engine mismatch or retained memory threshold failure reported. An independent oracle-only reconstruction (not canonical gameplay replay) reproduced the exact per-shard hand/play totals and identifies zero bag-penalty events in all four shards, with successful Nil, failed Nil and contract sets present. Qualification now adds a legal seven-hand supplemental match with predetermined underbids and actual complete Match transitions, independent scoring, 9-to-10 bag crossing, failed Nil bags, carryover, double penalty, every settlement restored and terminal immutability. Original endurance assertions are retained; the fixture explicitly supplements missing bag coverage and logs counters. Historical failed runs remain failed; combined acceptance requires independently reconciled retained evidence and successful supplemental tests. No rerun of the 10,000 canonical matches or successful security/build/scan tests.

## Final acceptance register

| Criterion | Result |
|---|---|
| Exact scoped implementation and retained production-source identity | PASS |
| Bounded Hard AI and malformed projections | PASS — 56 decisions, maximum observed 41.160 ms |
| Authenticated adversarial security, private projections and moderation | PASS |
| Database-backed independent read/write rate limits | PASS — 180 ordinary reads, 20 expensive reads, 60 writes per principal/minute |
| Concurrent authority and idempotency | PASS — 12 distinct competing commands, 1 winning transition; 12 identical retries |
| Concurrent complete PostgreSQL matches | PASS — 4 matches, 50 hands, 2,845 accelerated commands after initial winning command |
| Locked room isolation, cancellation, restart and immutable runtime permissions | PASS |
| Patched Go service build and module integrity | PASS — Go 1.26.12 |
| Economic-boundary inspection | PASS — 31 Spades files; original false positive retained |
| Reachable dependency vulnerability scan | PASS — zero reported |
| Seeded endurance execution | RETAINED — 10,000 complete matches, 90,933 hands, 4,728,516 legal plays; all four historical final coverage assertions failed |
| Independent scoring-coverage diagnostic | PASS — exact four-shard totals reconstructed; zero original bag penalties |
| Supplemental scoring match | PASS — 7 hands, 364 plays, 3 penalty events, 4 penalty units, 7 settlement restores |
| Combined endurance acceptance | PASS — original transitions and supplemental coverage reconciled without rerunning original matches |
| Permanent archival and independently fetched Git readback | PASS — 9 ZIPs, 35 artifact members, 74 retained evidence objects, 16 source checksums |

### Exact qualification history

Primary source `2c9c53ce01f1b85301741fb70d8c39517ae9c3c0`, [run #51660986450](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51660986450), historically FAILED. Scope and security jobs succeeded; original dependency job failed only the economic-boundary verifier, after successful patched build and module integrity; each endurance shard failed its final aggregate scoring-diversity assertion after completing the entire assigned range. These historical conclusions remain unchanged. All raw ZIPs, job logs, metadata and extracted members are preserved.

| Seed indices | Complete matches | Hands | Plays | Successful Nil | Failed Nil | Sets | Penalty events |
|---|---:|---:|---:|---:|---:|---:|---:|
| 0–2,499 | 2,500 | 22,778 | 1,184,456 | 2,965 | 958 | 6,795 | 0 |
| 2,500–4,999 | 2,500 | 22,638 | 1,177,176 | 2,783 | 927 | 6,528 | 0 |
| 5,000–7,499 | 2,500 | 22,763 | 1,183,676 | 2,810 | 898 | 6,718 | 0 |
| 7,500–9,999 | 2,500 | 22,754 | 1,183,208 | 2,903 | 949 | 6,743 | 0 |
| Total | 10,000 | 90,933 | 4,728,516 | 11,461 | 3,732 | 26,784 | 0 |

Hand/play counts are from the original actual canonical execution; detailed scoring coverage counters are from the later independent oracle-only reconstruction, not newly observed canonical match logs. Original transitions, per-hand scoring comparison, terminal-state rejection, sampled durable restores and retained-memory thresholds passed before the terminal diversity assertions. Four concurrent complete matches finished in 57,183 ms; retained heap changed from 1,682,656 to 1,696,368 bytes. This is scoped observed fixture evidence, not a production capacity guarantee.

Dependency corrective source `cc050623b1bf846f8aa0ad35997194a5db2a19de`, [run #51661467041](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51661467041), job 159691483438, SUCCESS. Artifact 17799551235, 1,267 bytes, SHA-256 `171acefcb026d4c6938c449b2d4e1a6cfde6a1ed3eba49a0849dab9536384fe5`. Corrected import/API-path inspection excludes explanatory HTML; reachable vulnerability scan reported no vulnerabilities. No dependency manifest or production-source changes.

Scoring corrective source `1c5310e4ea5e2e711db09399edd40e84b56941ab`, [run #51662405770](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51662405770), job 159694604425, SUCCESS. Artifact 17799655842, 1,603 bytes, SHA-256 `03989ffe0d7260a1467d641c4d141248c7b49d7a018008df38e8b231223406b1`. Both targeted tests passed. The oracle-only diagnostic exactly reproduced all four original shard totals and demonstrated missing bag-penalty coverage. Actual supplemental match finished 632 to −140, with final bags 2 to 0; 9-to-10 crossing, excess bags, failed Nil bags, −200 double penalty, three penalty events totalling four 100-point units, seven durable restores, terminal mutation rejection and independent scoring comparisons passed. No original canonical endurance matches or previous successful qualification tests repeated. All six changed production source files were identical across primary and corrective runs.

[Archive #51662747018](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51662747018), job 159695735842, SUCCESS; archive commit `814c7c1c80f743038bfb60098b5812cf951613d4`. Nine exact ZIPs, all 35 members, all nine job logs and metadata, three workflow run records, 16 source checksums, and 74 independently verified repository evidence objects retained with archive SHA-256 manifest. [Permanent evidence and verifier](../../../qualification/sp9/). Original dependency and four endurance failures preserved without reclassifying failed CI jobs as passing. Combined acceptance is based on verified primary and corrective evidence.

Integration first parent `01af2cc91a5b5173e11fb5f164f9e8218117a7fb`, second parent `814c7c1c80f743038bfb60098b5812cf951613d4`; 16 intervening commits and 105 changed paths checked, no overlap with Spades engine, service, web, deployment, or roadmap paths. Administrative integration with CI skip. SP-9 is closed within its defined security, concurrency, and endurance scope; no production activation, production load certification, physical-device qualification, live external 420ID or Neon verification claimed. Existing deferred 420ID HTTP 503 investigation and production operational qualification remain separately gated.
