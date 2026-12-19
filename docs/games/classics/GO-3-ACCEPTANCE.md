# GO-3 acceptance register

Status: IN PROGRESS — qualified foundation, not full Japanese rules acceptance. PR #1728 remains open.

Exact implementation candidate: `6e354b902576b7a710917ff60ccb876eba387cd2`. Unit results at `4d89c523a7c7296e1314b6acd3f298e344422f2b`; subsequent commit changes only the parity test output and qualification workflow. PostgreSQL tests explicitly checked out the implementation candidate.

| Acceptance area | Status | Evidence / boundary |
|---|---|---|
| Canonical JavaScript and Go engine, rule hash, replay | PASS (retained) | 7 JS and 9 Go tests; 16 fixture states byte-identical. Original workflow failed after tests due to split TAP JSON output. |
| Article 7(2) hypothetical confirmation and ko-specific passes | PASS for tested transitions | Synthetic ko-specific pass and real-board isolation fixtures. |
| Article 7(1) living/dead determination | PARTIAL | Conservative unconditional-life proof; capturable-but-alive recursive cases and disputed life/death conclusions not completely adjudicated. |
| Official Japanese reference positions | OPEN | Full official diagrams not encoded or independently qualified. |
| Article 8/10 seki, dame, territory, nonremovable dead | PASS for synthetic fixtures only | Depends on agreed status; not proof of all official positions. |
| Snapback, triple-ko, repetition agreement | PASS for retained cases | Further exceptional cycles, ladders and capturing races OPEN. |
| Legal history and adapter capacity | PASS for 4096 legal actions | Maximum history tested; terminal resolution after exhausted capacity not established. |
| Trusted main-time clock and timeout | PASS for tested cases | Authoritative clock unit test and timed PostgreSQL recovery. No production activation or byo-yomi claim. |
| PostgreSQL migration, untimed/handicap and timed recovery | PASS for tested scenarios | Run 50553148603, two passing integration tests, exact candidate checkout. |
| Direct-file parity workflow | IMPLEMENTED, not yet run | Corrected producers and JSON comparison at candidate; original output independently recovered and verified. |
| Permanent original archives and decoded evidence | ARCHIVED | [Manifest](GO-3-evidence/qualification.json) and [SHA256SUMS](GO-3-evidence/SHA256SUMS); both original ZIPs independently verified and retained; PostgreSQL internal manifest verified. |
| Full acceptance / merge / formal close | OPEN | All unresolved rules criteria require implementation and qualification; do not mark GO-3 closed. |

See [rules specification](GO-3-RULESET.md) for constraints and [retained evidence](GO-3-evidence/qualification.json) for exact run identifiers. No unrelated CI is authorized by this evidence-only change.
