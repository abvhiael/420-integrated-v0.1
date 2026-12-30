# RUM-10 — Security, concurrency and endurance qualification

**Status: CLOSED — internal scoped qualification.**

Entry gate: [RUM-09](RUM-09-BROWSER-ACCESSIBILITY.md) closed. No production activation or production migration authorized.

## Acceptance register

| Requirement | Disposition |
| --- | --- |
| Authentication, authorization, room and seat isolation, concealed-card confidentiality | PASS — actual authenticated HTTP and private seat projections |
| Stale/replayed/competing commands; settlement idempotency | PASS — independent PostgreSQL connection pools and simultaneous terminal retry |
| Malicious payload rejection | PASS — canonical nested configuration, duplicate/aliased properties, oversized payload, injected authority fields and concealed-card rejection |
| Stored/reflected XSS and chat moderation | PASS — actual Chromium tabletop; literal stored text, no injected DOM or execution, reflected payload rejection, blocked/outsider read and write denial |
| PostgreSQL integrity, restart and interrupted operation | PASS — durable terminal transaction, real fresh OS service process, identical retry, fail-closed corrupted journal, cleared terminal scheduling |
| Bounded resource consumption | PASS — verified cache cap 128, finite match/hand/command limits, observed maximum ledger 5,615 entries and serialized state 1,867,834 bytes; maximum observed AI decision 1,372 microseconds in this corpus |
| Dependency vulnerability scans | PASS — scoped reachable Go scan and locked npm publisher scan reported zero findings |
| 10,000-match endurance | PASS — ten nonoverlapping 1,000-match shards, 18 strata (Classic/Joker × 2/3/4 players × easy/medium/hard), all six multi-hand/points configurations sampled |
| Card conservation and scoring | PASS — independent physical inventory and scoring oracle after transitions; 659,766 accepted commands, 10,738 settled hands, 652 blocked hands, 49 rummy settlements, zero failures |
| Integration and evidence | PASS — 85 archive checksums, six qualified implementation blobs, zero mismatches, merge receipt independently verified |

## Implementation and evidence

The Rummy HTTP boundary now rejects ambiguous duplicate and case-aliased nested configuration properties. Dedicated Go wire, adversarial PostgreSQL, concurrency/restart, endurance and authenticated browser security tests are integrated. Existing local JavaScript/browser/engine parity evidence remains applicable; the 10,000-match corpus exercises the actual Go authority and service AI, not 10,000 physical browser sessions.

- [Qualification #52663967460](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52663967460) passed on `b93da12a181e3720c35145ee6a97eeedec320a54`; all 13 jobs succeeded. [Permanent archive](https://github.com/abvhiael/420-integrated-v0.1/tree/9d555afb84953b7ee08e2a703a5896ca2a0473e2/qualification/b93da12a181e3720c35145ee6a97eeedec320a54/rum10) includes original artifacts, corpus reports and 85 SHA-256 entries; independent readback passed.
- [Integration preflight #52664792068](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52664792068) passed: 1,144 workflows examined, 19 prospective redundant push/PR events, zero pull_request_target triggers, zero production dependency drift; seven test-only dependency paths changed in DT-R08 and reconciled compilation passed. [Preflight archive](https://github.com/abvhiael/420-integrated-v0.1/tree/b0d856f02f020b54ef13967015f6df3f0b2592cf/qualification/b93da12a181e3720c35145ee6a97eeedec320a54/rum10/integration-preflight).
- [PR #1915](https://github.com/abvhiael/420-integrated-v0.1/pull/1915) merged at [d36cbce](https://github.com/abvhiael/420-integrated-v0.1/commit/d36cbced1d955a900cc0278b3bf1e4c9e3603ff6); tree `c944c628b65f7705b475e382c0c7940e87d55dcb`, six exact source blobs independently verified, temporary workflow and request removed. No unrelated workflows initiated on cleanup, PR or merge. Five Cloudflare checks skipped; no mandatory branch protection bypassed.
- [Permanent integration receipt](https://github.com/abvhiael/420-integrated-v0.1/tree/02005bccf9ca65fe7cd38e832b97fe8ee93a8306/qualification/b93da12a181e3720c35145ee6a97eeedec320a54/rum10/integration); independent SHA-256 readback passed.

## Outstanding findings and release boundaries

RUM-01-F01 (inherited Backgammon static budget finding), artwork likeness rights disposition and inherited documentation warnings remain OPEN. RUM-05-F01 remains resolved. Scoped vulnerability scans do not certify absence of all possible vulnerabilities. Production remains locked; no production deployment or migrations occurred.

**Formal closure:** RUM-10 closed. RUM-11 — local production activation is the next milestone, subject to explicit release authorization and artwork rights disposition.
