# TB-07 — Authoritative multiplayer and PostgreSQL

Status: IMPLEMENTATION COMMITTED; QUALIFICATION IN PROGRESS. Parent BC-18; depends on [TB-06 local single-player](TB-06-LOCAL.md). Production release remains locked until TB-11.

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
| Initial fail-closed activation | Passed; updated presence prerequisite separately under qualification |
| Five authenticated PostgreSQL table compositions, duplicates, stale/invalid/concurrent actions, persistence/restart, rematch and timeout | Initial attempt blocked at migration syntax; corrective source committed. [52227842680](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52227842680) |
| Idle abandonment, presence, expired invitations and updated activation | Initial attempt blocked at migration syntax; corrective source committed. [52228434240](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52228434240) |
| Permanent evidence archive, independent checksum verification, documentation/PR scope and merge | Pending |

Adapter qualification source: da29371ce00782736fe57429fa3017628198ac9b. Adapter artifact: 18023870139. Lifecycle candidate source: c40679e03cf80d27d0dd90fbfec1a11fbab6f675. The latter preserves the engine and adapter source and changes only the related room/session/activation boundaries and targeted tests.

No production activation, browser multiplayer UI publication, merge or final closure is claimed.
