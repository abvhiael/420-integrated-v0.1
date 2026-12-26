# CA-05 — Authenticated authoritative Canasta multiplayer

Status: QUALIFIED AND CLOSED, effective upon verified integration into main (2026-12-26). Restricted acceptance only; CA-06 next.

Original baseline: `5d7a7ab8d1e194c88b191693ee7a158d1f823386`; integrated against PT-11 baseline `2c6a3287412458ae10e22c0a0665337200e5943d`. CA-01–CA-04 closed. The corrected Go Canasta engine is the authority for network gameplay; CA-04's local JavaScript strategies and original/corrective simulation evidence are retained. Do not expose a live public route or deploy production. Wallet-free local mode remains independent and 420ID is required for authenticated network play, not a wallet.

## Verified integration boundaries

- `services/bong-goggles-account-social/classic_rooms.go` already recognizes the 2–4 seat Canasta room profile.
- `classic_sessions_actions.go` resolves authenticated participants, locks room/session rows, checks idempotency and expected sequence, and restricts commands to the active seat.
- `classic_rules_framework.go` has an exact legal-list admission path with separately gated special cases, a bounded action size, single-turn and single-winner framework fields.
- `classic_rules_replay.go` already provides authoritative genesis, journal and exact replay verification for registered adapters.
- `packages/canasta/engine.go` exposes typed command decoding, secure initialization, deterministic fixture construction, private seat projections, atomic Apply, journal replay, and version-bound ExpirePermission.
- No Canasta-specific session adapter or multiplayer implementation file exists on this baseline. Generic room availability does not establish authoritative game readiness.

## Implementation checkpoints

1. Register a versioned Canasta-specific authoritative adapter under the canonical session resolver. Preserve 2/3/4-player rule profiles and frozen rules identity; derive secure private deck entropy server-side with deterministic replay inputs.
2. Bind command actor to authenticated room seat and state version, enforce room authorization and expected sequence, reject duplicate/unknown command fields and malformed or stale payloads. Admit legal multi-card meld and exit submissions through a concrete Canasta-scoped validation path, rather than equating a witness list with every legal command. Keep other games' limits intact.
3. Return only the caller's projection; public event envelopes and logs must not contain hidden hands, stock order, buried discards or secret replay inputs. No direct client state writes.
4. Persist authoritative state, request idempotency, journal integrity and recovery atomically. Establish bounded size/replay design for long multi-hand matches without weakening other games' persistence constraints.
5. Support temporary three-player partnerships, four-player teams and all canonical joint winners. Explicitly preserve all winner seats in the game result even where the existing framework exposes only a single optional winner.
6. Route partner permission to the correct acting seat, persist version-bound deadline, and make trusted timeout refusal and reconnect races deterministic. Confirm server timing semantics before adopting any new deadline value; do not silently treat partner permission expiry as match forfeiture.
7. Wire authenticated Canasta gameplay and computer-seat behavior through server authority; preserve local mode and keep release visibility gated. Use existing 420ID session authority; no wallet, wagers, or reward paths.
8. Qualify room/session creation for each profile, actor and privacy isolation, stale/duplicate/racing requests, rejected atomic transitions, partnership and permission outcomes, timeout/reconnect, persisted cold restart, complete games, projection and journal integrity, and affected browser integration. Use scoped PostgreSQL-backed qualification rather than broad unrelated suites. Retain CA-04 corpus for CA-08.

CA-06 remains responsible for additional social/history/rematch scope; CA-09/10 publication and production activation remain gated. The preceding inventory is the historical initiation baseline; final qualification is recorded below.


## Qualified implementation

- Reuses the established 420ID-authenticated same-origin HTTP handler, public/private classic room discovery, invitations and roster operations, PostgreSQL room locks and restricted Render service. Canasta has its own typed match adapter and additive migration 028 in the existing service, as Spades/Mahjong do; migrations 026 and 027 remain Potopoly's.
- Endpoints: `/v1/canasta-matches`, `/v1/canasta-matches/rooms`, `/v1/canasta-matches/rooms/{room}/ready`, `/v1/canasta-matches/{match}`, and `/v1/canasta-matches/{match}/action`. Human consent is bound to the exact room revision; selectable avatar and immutable authenticated seat roster are copied into the match.
- Canonical commands use the existing engine's draw, capture, meld (opening/creating/extending), discard, ask, respond, out and next variants. Commands bind request UUID, match revision, engine version and authenticated seat, reject duplicate fields, malformed/mismatched payloads and illegal actions; arbitrary legal multi-card submissions go through the canonical Go authority rather than witness membership.
- Snapshots, append-only command/digest journal, settlement and all-winner terminal result commit in one transaction. Boundaries: 12,000 committed transitions, 200 hands, 8 MiB snapshot. A fresh service verifies the entire journal and each historical replay digest before trusting the snapshot, with a bounded 128-match verified-tip cache.
- Trusted work scheduler advances a computer seat after 500 ms and refuses an unanswered human partner permission after 30 seconds. The latter is a candidate server policy choice, not a new canonical game rule or match forfeiture. SQL row locking and version checks serialize timeout/response/duplicate races.
- Server computer policy receives only a private seat projection and canonical legal witnesses; it distinguishes easy/medium/hard discard/meld preferences. This Go policy is not asserted to be byte-for-byte equivalent to CA-04's more elaborate JavaScript heuristic. Local CA-04 remains unchanged; extended comparative AI/endurance qualification belongs to CA-08.
- Restricted client preview at `/core/canasta-online.html` supports discovery, setup, private invitations, ready/avatars, private cards, arbitrary selected melds and exit construction, partner responses, scores and revision-monotonic polling. The exact in-flight request is retained per authenticated subject and match in session storage for idempotent retry after refresh/network loss. No client sends a deck or full state; the public catalogue is not activated.
- The only startup mode accepted is empty (disabled) or restricted-acceptance with authenticated classic rooms and least-privilege schema grants. Production is explicitly rejected. No live database migration, credential changes or deployment performed.

## Focused qualification

The dedicated workflow compiles only the affected authority/service and startup boundary, checks exact retained CA-04 engine/AI source, qualifies mixed complete PostgreSQL matches for each seat count, private room consent, authenticated seat isolation, concurrent expected-revision commands, permission response/timeout and between-hand recovery, actual PostgreSQL/container and backend-process restart, least-privilege grants, static publication, and Chromium capture-lost-response/refresh and partner reconnection. Existing engine, local tabletop, other games and unrelated authentication suites are not repeated. Original CA-04 journals are reused for deterministic capture recovery.


## Retained successful CA-05 qualification

[Run 52001622111](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52001622111) qualified the exact source `fc301f1a0540a40fe238bf4222e4168681b6692c`: three mixed complete matches (17 hands, 1,531 commands, 963 human and 568 computer commands), private room consent, concurrent command admission, permission timeout, cold database/backend restart, restricted grants, three authenticated browser recovery/isolation scenarios and 2,120 published files. All 14 archived evidence files plus original ZIP independently rehashed successfully from commit `22684e9ac8723d97e054b25a6eefc362e33698b0`. Original failed run evidence also retained. [Successful archive](../../../qualification/ca05/run-52001622111/).

Final main baseline `00d95a97c6ad55747a5a00b39631c641151876ef` contains PT-12 changes to the shared HTTP handler, migration registry and publication verifier. Preserved PT-12, renumbered the unchanged Canasta migration bytes to 028, combined the independent publication allocations, and qualified the combined database/HTTP/publication boundary without repeating complete match simulations. Live 420ID production smoke remains outside restricted-acceptance scope; its main and manual triggers are preserved.


## Final acceptance register

| Checkpoint | Verified outcome |
| --- | --- |
| CA-05.1 — Server authority | PASS — restricted activation and canonical Go authority, 2/3/4 seat profiles |
| CA-05.2 — Command authorization | PASS — authenticated seat binding, stale/duplicate rejection and concurrent expected-revision serialization |
| CA-05.3 — Privacy | PASS — private projections and outsider isolation |
| CA-05.4 — Persistence | PASS — append-only journal, settlement and exact cold process/database recovery |
| CA-05.5 — Complete games | PASS — three mixed complete games, 17 hands, 1,531 commands, canonical terminal results |
| CA-05.6 — Permission and reconnection | PASS — acceptance, trusted timeout refusal and between-hand recovery |
| CA-05.7 — Browser and publication | PASS — three authenticated Chromium recovery/isolation scenarios on each qualified baseline; final 2,121 files, 3 exact assets, 18,305/40,960 bytes |
| CA-05.8 — Combined integration | PASS — migration 028, private consent, restricted grants, both applications' retained routes and budgets, exact-source scope |
| Evidence custody | PASS — 15 original successful and 13 integration independent digest comparisons; failed-run archive retained |

- [Combined qualification run 52004032616](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52004032616).
- [Permanent integration evidence](../../../qualification/ca05/run-52004032616/), artifact 17934251197; original ZIP SHA-256 `6caf506e6268805bb42b5bcbf10461e9d315985320565b1eb02e9676d8cdadce`.
- Exact integration source `2734f1751db05fa4d0b68cb12e6536e773320d61`; archive commit `d4314cb9996d4706cc7fa921ff4e38ee5cd17280`; main baseline `00d95a97c6ad55747a5a00b39631c641151876ef`.
- Independently recalculated all 12 integration artifact-member SHA-256 digests and the original ZIP digest from committed repository bytes. No mismatches.
- Previous complete matches and CA-04 simulation evidence retained. No repeat full-match simulations, no production deployment, no live database migration. The 30-second human permission deadline and bounded server persistence are restricted-acceptance policy; server AI policy is not claimed identical to the qualified local JavaScript policy.

CA-06 (social integration, history and rematches) is next. CA-07–CA-10 remain planned; BC-17 remains open.
