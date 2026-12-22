# MJ-6 — Authoritative multiplayer and PostgreSQL

**CLOSED — merged and repository-qualified (2026-12-22 America/Regina).**

The existing account-social service owns the authoritative Mahjong match. Use the existing authenticated four-seat Mahjong room (host starts only once all seats are human or bot); the separate Mahjong endpoints avoid changing shared single-turn session assumptions. Seat membership is copied once and immutable. The existing room state is locked and moved to in_game; other room changes cannot alter active seats. All four human/bot compositions are supported, with per-bot easy/medium/hard.

API (same-origin /social-api, existing 420ID session, no wallet):
- GET /v1/mahjong-matches: participant-only summaries.
- POST /v1/mahjong-matches {roomId}: host-only idempotent start.
- GET /v1/mahjong-matches/{id}: personalized projection.
- POST /v1/mahjong-matches/{id}/action: requestId UUID, expectedRevision (current), handNumber, action move or next, command (move only). Only exact current legal commands for the authenticated seat. Same request ID and payload returns current private view; altered requests conflict. Stale revisions reject without mutation.
- No raw engine state, wall, other concealed IDs, private journal or unfiltered result in responses. Concealed kongs of other seats use counts only. No websocket broadcast; authenticated polling delivers only the caller's projection.

PostgreSQL migration 021 stores immutable seat records, canonical private snapshot and digest, monotonic match revision, absolute claim deadline and durable worker schedule, append-only journal (including private genesis and next-hand walls), unique per-hand settlement and completed history. Snapshot, journal, settlement, and room completion are atomic. The scheduler selects due computer or expiry work, locks and rereads the current row; competing workers cannot double apply a move. A 30-second claim window is resolved by the frozen rules engine; expired responses pass. All accepted claims use the same fixed engine token; stale outer revision requires refetch. The server uses cryptographically secure walls and the frozen Go transitions. AI uses only its own restricted projection; server policies are separate implementations of the three levels, not asserted to be byte-identical to MJ-5 JS strategy.

Operator-only SOCIAL420_MAHJONG_MODE=restricted-acceptance requires existing account/room authority and verified least-privilege table/column grants. Migration and grant script must be applied by database owner; production remains gated. No new service. The browser uses /games/mahjong/play?mode=online and optional match UUID; no local authoritative state, retry pending command with unchanged request ID after network failure, reload retrieves durable match. Existing local routes remain unchanged. Room chat/rematch and broader lifecycle UI are MJ-7.

Qualification covers engine restoration and private projection, all four seating matrices, legal moves, competing claims, exactly-once settlements, restart, actual browser recovery and dedicated PostgreSQL cold restart. Retain frozen MJ-3 and earlier evidence.

## Final acceptance register

| Requirement | Result |
| --- | --- |
| Canonical restoration and seat-private projections | PASS — 310 states, 1,240 projections |
| Authenticated seating compositions | PASS — 4/4, 144 human/computer transitions exercised |
| Private state, authorized commands, replay and stale revisions | PASS — authenticated matrix |
| Interrupted claims, PostgreSQL restart and separate backend process | PASS |
| Durable settlement and computer recovery | PASS — 20 settlements, 16 rotations, 3,812 computer moves, 5,112 revisions |
| Least-privilege migration and journal/settlement protection | PASS |
| Affected frontend regressions and packaged build | PASS — 17/17 tests, zero skips/failures |
| Authenticated Chromium recovery and outsider denial | PASS — 4 scenarios |
| Original qualification evidence | 3 exact ZIP archives, 10 internal checksums verified |

Qualified candidate `3536477fe6af1d9ad91ed349dfcf823d5310bb9a`; [qualification run](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50991322019), [permanent archive](../../../qualification/mj6/). Existing MJ-3 rules freeze and previous milestones retained. Isolated PostgreSQL and authenticated test-session fixtures establish repository acceptance, not live production authorization. MJ-7 and later gates remain unchanged. No qualification reruns.

## Formal closure

Owner-authorized merge of the qualified MJ-6 implementation and original permanent evidence. Archive commit `2d2b7d0b9790c1f8b31175ff0ae4d28cb93db69c`; [archive and independent readback run](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50993250507) PASS. Three original ZIPs, ten internal checksums and 18 unchanged qualified source blobs verified. No qualification reruns. Production activation remains separately gated.
