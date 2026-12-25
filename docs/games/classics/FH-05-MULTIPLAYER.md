# FH-05 — Authoritative multiplayer and persistence

Status: QUALIFIED AND CLOSED (effective on main merge, 2026-12-25); restricted acceptance only, not released.

Canadian 500 registers a compiled RuleModule and three seat-limited Go bot policies with the existing authenticated Classic Rooms and Classic Sessions service. No parallel storage or transport. PostgreSQL room, seat, session, command, event, immutable genesis and move-journal tables remain the authority. Four seats only, opposite fixed partners, public admission or private invitation, existing 420ID cookie authentication and block checks. Each move binds the current authenticated seat, engine version and expected transport sequence; immutable request IDs prevent duplicate application. Seeded domain-separated secure shuffle is deterministic only inside trusted replay and never projected. Full snapshot restore is private; existing journal verifies deterministic replay. Generic 120-second timeout terminates abandoned sessions; existing worker enforces bot pacing and stale-sequence rejection. Production mode is rejected until FH-08.

Online loopback preview uses existing /social-api/v1/classic-rooms and /v1/classic-sessions, discovery and invitations, authenticated resume by URL, monotonic sequence and private view, retry of exact pending command across refresh, and approved artwork. Computer decisions use own seat projection and public history only. FH-06 social/history/rematch scope remains separate.

Qualification complete; no production deployment.

## Acceptance register and closure

| Acceptance gate | Result |
|---|---|
| Authoritative Canadian 500 Go adapter, deterministic replay and information boundary | PASS — adapter replay, projection isolation and submitted discard validation |
| Four-seat fixed partnerships and activation guard | PASS — room seat limits, team assignments and fail-closed activation |
| PostgreSQL persistence, public/private admission and authenticated seat authority | PASS — existing Classic Rooms and Classic Sessions, eight full matches |
| All supported human/computer compositions | PASS — masks 1, 3, 5, 9, 7, 11, 13, 15; 5,084 accepted gameplay commands |
| Turn synchronization and duplicate-action protection | PASS — per-seat private views, sequence checks and idempotent receipts |
| Timeout and cold backend restart | PASS — persisted timeout and duplicate expiry; replaced backend process resumes journal sequence 2 to 3 |
| Chromium multiplayer interface and interruption recovery | PASS — four authenticated browser contexts, 18 accepted commands, lost-response retry, refresh and trick hold; zero browser errors |
| Retained FH-02–FH-04 and scoped frontend publication | PASS — unchanged engine, local AI and approved art; existing local tabletop receives online navigation only |
| Permanent archival and independent readback | PASS — all 12 internal checksums, ZIP CRC, SHA-256, exact Git blob and byte count |

### Full-match composition matrix

| Human seat mask (zero-based bits) | Visibility | Human commands | Computer commands | Final scores |
|---:|---|---:|---:|---|
| 1 | Public | 151 | 446 | 680–1,020 |
| 3 | Private | 334 | 346 | 760–1,360 |
| 5 | Public | 344 | 345 | 1,080–720 |
| 9 | Public | 209 | 208 | 1,060–260 |
| 7 | Private | 440 | 148 | 1,200–680 |
| 11 | Private | 618 | 209 | 1,040–920 |
| 13 | Public | 483 | 160 | 1,220–360 |
| 15 | Private | 643 | 0 | 500–1,160 |
| Total | Eight complete matches | 3,222 | 1,862 | — |

[Initial workflow #51827137247](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51827137247) failed before jobs started, with no test artifact. Runner-local environment context was corrected without altering multiplayer implementation. [Corrective qualification and archive #51827835002](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51827835002) passed both jobs. Exact qualified candidate: `9673c387ef2b14d5853b75e82821a11e2c323168`. The canonical rules engine and prior single-player AI were retained, with no broad frontend rebuild or redundant engine/AI qualification. Full matches were executed via authenticated PostgreSQL integration tests using deterministic human-seat test policies, not human usability testing. Browser qualification exercised a partial match (18 accepted commands) with four real browser contexts. The PostgreSQL integration matrix accelerates eligible turn timestamps to qualify full matches without unnecessary elapsed time; it is not a real-time endurance benchmark. Timeout uses the existing session termination semantics, not automatic human replacement. Restricted acceptance uses local PostgreSQL and test authentication fixtures, not a live production database or live identity broker. Production remains disabled until FH-08; social/history/rematch requirements remain FH-06.

Permanent [evidence](../../../qualification/fh05/run-51827835002/): artifact 17865067725, 288,668 bytes, SHA-256 `09862bb5a9ccb59df72448f86c55027102e1baf075839c9b93c68f8e30ba976f`, Git blob `565d825eff0e91f57954c0c0ead6b01fc9d7a01c`. Independently downloaded artifact verified against all 12 manifest checksums, member inventory, ZIP CRC, source/run identity, matrix results, browser summary and repository Git tree blob/size. Only evidence and administrative records follow qualification. FH-06 through FH-08 remain open; closure takes effect on main merge.
