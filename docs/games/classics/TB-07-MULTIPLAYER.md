# TB-07 — Authoritative multiplayer and PostgreSQL

**Status:** QUALIFIED AND CLOSED — PR #1879 merged into main. Parent BC-18; depends on [TB-06 local single-player](TB-06-LOCAL.md). Production release remains locked until TB-11.

## Implementation boundary

Tarabish uses the existing authenticated wallet-independent ClassicRooms and ClassicSessions infrastructure, PostgreSQL genesis/move journal, sequence checks, idempotency keys, membership projections and row locks. Fixed partnerships are seats 0/2 and 1/3. The server supports public/private four-seat lobbies with human and bot configurations; invitations are consent-based and expired private invitations cannot disclose room state or revision. Server-seeded deterministic decks and the retained Go engine are authoritative. The browser engine is not an authority for scoring or deals.

The adapter stores the active hand and reconstructible genesis/move history, projects only authorized information, and provides server-only hand advancement and deck generation. Server bots receive legal actions and authorized seat projections. The completed trick is held before advancement. Default timing is untimed; optional immutable room formats timed-120 and timed-300 allow transport-level expiration without a fabricated win or hand award. Idle abandonment uses the existing 24-hour absence-of-moves-and-presence policy. The authenticated participant may reconnect to the retained authoritative state. Live replacement of a disconnected human by a bot is not authorized by TB-02: the turn is held until reconnection or authorized abandonment. Lobby bot seats are allowed. Rematches use existing consent and roster authorization.

Activation requires restricted room, rule and communications modes plus SOCIAL420_TARABISH_MODE=restricted-acceptance. Disabled by default; production mode fails closed. No changes to qualified TB-03 engine or TB-06 local browser implementation.

## Qualification register

| Scope | Evidence/status |
| --- | --- |
| Retained engine, AI and single-player source identity | Passed exact-source check in run [52227842680](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52227842680) |
| Actual Go adapter replay, privacy and timing | Passed: 235 accepted commands; complete match |
| Independent JavaScript server-command replay | Passed: 235 commands, 940 matching seat projections; final team scores 355/535 |
| Initial fail-closed activation | PASS; corrected activation also passed |
| Five authenticated PostgreSQL table compositions, duplicates, stale/invalid/concurrent actions, persistence/restart, rematch and timeout | PASS: five complete matches, 1,150 authoritative actions, rematch, duplicate/stale/invalid action rejection, concurrency and cold process restart. |
| Idle abandonment, presence, expired invitations and updated activation | PASS: presence-preserved reconnect, idle abandonment, expired private invitation denial and fail-closed activation. |
| Permanent evidence archive and independent readback | PASS: two original archives; 12 member checksums and both Git blob identities independently verified |
| Documentation, exact-source PR scope and integration | PASS: full documentation qualification, 50 exact-source scope workflows, and all 83 merged path identities verified |

Adapter qualification source: `da29371ce00782736fe57429fa3017628198ac9b`. Corrected PostgreSQL qualification source: `d69c3c787d5061c8392cdc42c6994040d0c427fd`. The initial PostgreSQL/lifecycle runs were blocked by malformed migration 031; the corrected migration and all outstanding database and lifecycle tests passed in [run 52228741747](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52228741747). Original engine and parity results retained; no successful engine tests repeated. [Permanent evidence receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/ca73c478d95b5a21a063fcb555b5c3e2c967eccb/qualification/tb07/final/RECEIPT.json); [archival run 52229375727](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52229375727).

## Final integration and closure

[Final integration and closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/main/qualification/tb07/closeout/RECEIPT.json). [Documentation qualification #52238276876](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52238276876) and all 50 exact-source scope workflows passed; [PR #1879](https://github.com/abvhiael/420-integrated-v0.1/pull/1879) merged at [57730fe](https://github.com/abvhiael/420-integrated-v0.1/commit/57730fe04bd2699e390a7a118ce5e0d9e3a59d77). All 83 integration paths matched the qualified PR blobs. TB-08–TB-11 remain pending; BC-18 remains open. Production remains locked.

Five nonrequired Cloudflare checks for unrelated projects failed; no required check was bypassed. The three inherited TB-06 documentation links were corrected and full documentation qualification passed. No production activation or browser multiplayer UI publication is claimed.
