# GO-3 acceptance register

Status: **IN PROGRESS — mandatory Article 7 reference gate FAILS.** PR #1728 remains open. Latest exact tested implementation: `249ef7cce1251500a5c6b853856b10da5a031515`.

| Acceptance area | Result | Evidence and boundary |
|---|---|---|
| Canonical JS/Go engine, rule hash and replay | PASS | 25/25 byte-identical states; prior 21 preserved. |
| Article 7(2) confirmation, ko-specific passes, replacement witnesses | PASS for tested sequences | Four official source-derived legal histories: example 1 both colors, simultaneous 7-2 and 11; original board/prisoners unchanged. |
| Article 7(1) recursive and interdependent adjudication | PARTIAL / FAIL | Conservative unconditional life, bounded fixed-point replacement and finite adversarial reading; 6 proved, 106 unresolved, zero contradictions. |
| Official Japanese references | FAIL | 26 examples, 28 panels, 112 assertions. Both engines agree on coverage; unknown is failure, never a pass. |
| Article 8/10 classification | PASS for tested examples | Seven official scoring fixtures (diagrams 12–17 plus filled-point variant); conditional on agreed marks, not proof of Article 7 verdicts. |
| Exceptional cycles, ladders and capturing races | PASS for retained cases | Snapback, triple-ko, three official Article 12 examples, forcing ladder and mutual-atari race. |
| Journal capacity | PASS | 4096th legal action terminates without winner if still active; natural resignation, score and trusted timeout take precedence. Technical capacity termination is not Article 12 bilateral no-result. |
| Trusted main-time clock and timeout | PASS for tested cases | Previously qualified clock and PostgreSQL recovery; final-slot trusted timeout passes latest focused Go run. |
| PostgreSQL untimed/handicap and timed recovery | PASS retained | Exact previous candidate, run 50553148603; not restarted for unrelated changes. |
| Evidence/source integrity | PASS for retained files | Four original earlier qualification ZIPs retained; latest ZIP independently verified, all 8 internal checks and exact extracted Git blob identities verified; all 193 acquired source files verified. |
| Full acceptance / merge / formal close | OPEN | 106 mandatory reference assertions unresolved. Do not merge or close. |

## Qualification
- [Latest focused run 50568448656](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50568448656): JS 4/5, Go 10/11; both fail solely on unresolved mandatory reference assertions. Exact diagnostics retained in [run evidence](GO-3-evidence/run-50568448656/SHA256SUMS).
- Prior focused run 50567829843: seven JS tests pass; Go not executed because strict failure and checksum transcription error. Corrected in subsequent candidate.
- [Qualification manifest](GO-3-evidence/qualification.json), [source provenance](GO-3-evidence/latest-retained-provenance.json), [checksums](GO-3-evidence/SHA256SUMS).

No production activation. Evidence-only updates do not trigger qualification. Sources: https://www.nihonkiin.or.jp/match/kiyaku/shikatsu-00.html and https://swissgo.org/jap_rules.html.
