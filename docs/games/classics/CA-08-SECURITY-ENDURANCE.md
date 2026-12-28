# CA-08 — Canasta security, concurrency, endurance and release qualification

**Disposition: QUALIFIED AND CLOSED — effective on verified integration into main (2026-12-26).**

## Exact source and custody

- Qualified source: `0dc9d47a014764c12696682a6c40baabc3a50d11`.
- [Original qualification #52041230265](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52041230265): all 18 jobs successful, including repository archive readback.
- Permanent archive commit: `060f8bee6c30eddd7225e46cd64c8a2a92597c04`; [archive](../../../qualification/ca08/run-52041230265/).
- [Independent closeout #52045292765](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52045292765): all five steps successful; 119/119 independent SHA-256 comparisons, exact 132-path reconciliation, 151 concurrent paths preserved, eight local Go dependencies unchanged.
- Independently verified integration source: `233ec009627d78df29cc3620048176e4afa11f91`; current main baseline: `625ff65fa9aa12d47556e04723e20519cfd9a2d9`.
- Final delta: the 132 verified paths remain byte-identical, plus five acceptance and closeout records only. No application qualification repeated.

## Acceptance register

| Requirement | Result | Evidence |
|---|---|---|
| Canonical command boundary and hostile input rejection | PASS | security/security.log |
| Authentication, seat authorization, opponent and stock privacy, illegal-action atomicity | PASS | security/security.log |
| Score, bonus, wagering, wallet and card injection rejection | PASS | security/security.log |
| Concurrent independent PostgreSQL pools, idempotency, room isolation, reconnect and invitation races | PASS | security/security.log |
| Exactly-once settlement, immutable completed history, post-terminal denial | PASS | security/security.log; 523 commands, five hands |
| Chat literal rendering and malicious markup | PASS (retained) | retained/scope.log; CA-06 original browser evidence and identical literal renderer |
| Minimum 10,000 complete matches | PASS | ENDURANCE.json; 3,000 retained, 7,000 new; 4,135,362 commands |
| Required rule-condition coverage | PASS | ENDURANCE.json; no required unobserved counters |
| Runtime/artwork publication and dependency closure | PASS | release/RELEASE.json; 12 modules, 177 runtime images; 130,182 code bytes, 11,768,865 art bytes |
| Reproducible frontend and Go gateway builds | PASS | release/frontend-1.sha256, release/frontend-2.sha256, release/go-binaries.sha256 |
| Scoped vulnerability checks | PASS | release/npm-audit.json (zero findings); Go source and binary scans passed |
| Permanent evidence integrity | PASS | SHA256SUMS; 119 entries independently rehashed |

The CA-04 canonical engine/AI and simulation source pins match exactly. The 10,000 unique seeds comprise 3,000 two-player, 3,000 three-player and 4,000 four-player matches. All fourteen additional endurance shards passed without recorded illegal committed actions, privacy violations or deadlocks. Counters describe the newly executed corpus; rare rejection vectors retain previously qualified parity evidence.

## Integration and limitations

GROW-R10 and live PT-UX01 changes are retained; shared web CI configuration reconciled. The published Canasta inputs, build scripts, lockfiles and Go dependency graph remain unchanged; the newer Potopoly publication is independently qualified and its patch identities verified by the closeout check. No new combined package is claimed, and no production activation or live migration is authorized by this milestone.

Two unrelated Grow workflow runs (#52045292713 and #52045292785) triggered by the reconciliation push failed during scope classification; application jobs were skipped. Neither is represented as successful. The exact-source Canasta guard passed. Existing repository protections remain unchanged. The dedicated security-plugin environment was unavailable; actual scoped npm and Go vulnerability checks passed, not a comprehensive third-party penetration test. Broader CA-06 achievement/statistics qualification remains separately recorded. CA-09 next; CA-10 planned.

[Integration manifest](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/ca08/INTEGRATION.json) · [Independent verification receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/ca08/closeout/RECEIPT.json)
