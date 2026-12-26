# CA-05 — Authenticated authoritative Canasta multiplayer

Status: INITIATED — implementation and qualification pending, 2026-12-26.

Baseline: `5d7a7ab8d1e194c88b191693ee7a158d1f823386`. CA-01–CA-04 closed. The corrected Go Canasta engine is the authority for network gameplay; CA-04's local JavaScript strategies and original/corrective simulation evidence are retained. Do not expose a live public route or deploy production. Wallet-free local mode remains independent and 420ID is required for authenticated network play, not a wallet.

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

CA-06 remains responsible for additional social/history/rematch scope; CA-09/10 publication and production activation remain gated. This initiation record is not technical qualification or an implementation claim.
