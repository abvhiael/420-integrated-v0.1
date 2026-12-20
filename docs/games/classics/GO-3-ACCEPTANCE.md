# GO-3 acceptance register

Status: **IN PROGRESS — mandatory Article 7 reference gate FAILS.** PR #1728 remains open. Latest exact tested implementation: `761d9bd6706e296fda230d486c84b399c6f86d48`.

| Acceptance area | Result | Evidence and boundary |
|---|---|---|
| Canonical JS/Go engine, rule hash and replay | PASS | 27/27 byte-identical states; all prior 26 preserved. |
| Article 7(2) confirmation, ko-specific passes, replacement witnesses | PASS for tested sequences | Five official source-derived legal histories: example 1 both colors, simultaneous 7-2 and 11, example 8 triple-ko non-ko capture at stale ban; original board/prisoners unchanged. |
| Article 7(1) recursive and interdependent adjudication | PARTIAL / FAIL | Conservative unconditional life, fixed-point replacement, compact local noncapture and recursive proof search, permanently connected boundary reduction and bounded proof-number search and forced permanent occupation; 57 proved, 55 unresolved (recursive replacement dependency closure, run 50660223390), zero contradictions. |
| Official Japanese references | FAIL | 26 examples, 28 panels, 112 assertions. Both engines agree on coverage; unknown is failure, never a pass. |
| Article 8/10 classification | PASS for tested examples | Seven official scoring fixtures (diagrams 12–17 plus filled-point variant); conditional on agreed marks, not proof of all Article 7 verdicts. New legal full-board replay verifies that proven death must be marked before either seat can accept; Article 8/10 removes the proved dead stone and produces the expected score. |
| Exceptional cycles, ladders and capturing races | PASS for retained cases | Snapback, triple-ko, three official Article 12 examples, forcing ladder and mutual-atari race. |
| Journal capacity | PASS | 4096th legal action terminates without winner if still active; natural resignation, score and trusted timeout take precedence. Technical capacity termination is not Article 12 bilateral no-result. |
| Trusted main-time clock and timeout | PASS for tested cases | Previously qualified clock and PostgreSQL recovery; final-slot trusted timeout passed prior focused Go run; retained. |
| PostgreSQL untimed/handicap and timed recovery | PASS retained | Exact previous candidate, run 50553148603; not restarted for unrelated changes. |
| Evidence/source integrity | PASS for retained files | Four original earlier qualification ZIPs retained; latest scoring ZIP independently verified, all 6 internal checks and 7 extracted Git blob identities verified; retained reference ZIP has 8 internal checks and 9 blob identities; all 193 acquired source files verified. Latest exact extracted files retained. |
| Full acceptance / merge / formal close | OPEN | 55 mandatory reference assertions unresolved. Do not merge or close. |

## Qualification
- [Latest recursive closure run 50660223390](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50660223390): JS 4/5, Go 5/6; 27/27 canonical states preserved, all 112 reference verdicts identical. The newly resolved double-ko assertion passes recursive closure. The strict gate fails on 55 unknowns; 57 correct, zero contradictions. [Exact extracted evidence](GO-3-evidence/run-50660223390/SHA256SUMS).
- [Retained affected scoring run 50654540328](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50654540328): JS 3/3, Go 6/6; 27/27 canonical states, all prior 26 retained. Authoritative acceptance, legal projection and proof-informed scoring pass. Reference adjudicator unchanged; retained strict gate still fails on 56 unknowns. [Exact extracted evidence](GO-3-evidence/run-50654540328/SHA256SUMS).
- [Retained reference run 50598970855](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50598970855): JS 3/4, Go 4/5; 26/26 canonical states preserved, 112 identical reference verdicts. Partitioned permanent occupation proves the corner group in example 18. Strict gate fails on 56 unknowns; 56 correct, no contradictions. [Exact extracted evidence](GO-3-evidence/run-50598970855/SHA256SUMS).
- [Prior focused run 50590144603](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50590144603): JS 3/4, Go 4/5; 26/26 canonical states preserved, 112 identical reference verdicts, eight new forced-death certificates pass. Strict gate fails on 57 unknowns; 55 correct, no contradictions. [Exact extracted evidence](GO-3-evidence/run-50590144603/SHA256SUMS).
- [Prior focused run 50586925855](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50586925855): JS 10/11, Go 11/12; 26/26 canonical states match, all prior 25 preserved, 112 identical reference verdicts. Official example 8 and server legal-action projection pass. Strict gate fails on 65 unknowns; 47 correct, no contradictions. [Exact extracted evidence](GO-3-evidence/run-50586925855/SHA256SUMS).
- [Prior focused run 50574227845](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50574227845): JS 8/9, Go 9/10; 25/25 prior states preserved, 112 identical reference verdicts, 12,984 compact/canonical move comparisons passed per engine. Strict gate fails on 72 unknowns. [Exact extracted evidence](GO-3-evidence/run-50574227845/SHA256SUMS).
- [Prior focused run 50568448656](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50568448656): JS 4/5, Go 10/11; both fail solely on unresolved mandatory reference assertions. Exact diagnostics retained in [run evidence](GO-3-evidence/run-50568448656/SHA256SUMS).
- Prior focused run 50567829843: seven JS tests pass; Go not executed because strict failure and checksum transcription error. Corrected in subsequent candidate.
- [Qualification manifest](GO-3-evidence/qualification.json), [source provenance](GO-3-evidence/latest-retained-provenance.json), [checksums](GO-3-evidence/SHA256SUMS).

No production activation. Evidence-only updates do not trigger qualification. Sources: https://www.nihonkiin.or.jp/match/kiyaku/shikatsu-00.html and https://swissgo.org/jap_rules.html.
