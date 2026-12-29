# RUM-07 — Authoritative multiplayer backend (ACTIVE)

RUM-06 is closed. [Local acceptance](RUM-06-LOCAL.md), [engine acceptance](RUM-03-ENGINES.md), [AI acceptance](RUM-05-AI.md), [frozen v1 rules](rummy/v1/README.md). Preserve wallet-free local play and all qualified local persistence and presentation paths; do not introduce a backend dependency for local gameplay. Production multiplayer remains a later milestone.

## Open acceptance

- Reconcile the existing Go gameplay authority with the authenticated BongGoggles game service, following repository-standard authorization, routing, session identity, match configuration and persistence boundaries. Resolve RUM-05-F01 at the direct authority boundary with an explicit cross-language regression and preserve frozen rules/parity semantics.
- Implement authoritative match creation, joining, seating and start, validated gameplay commands, turn progression and hand/match settlement. Enforce participant and host authorization, revision/idempotency, legal commands, private seat projections and public-only information for other players. Never trust client deck, score, seat or time claims.
- Implement durable transactional match and command persistence, replay/restoration, safe concurrency and retry behavior, authoritative timeouts, disconnect/reconnect and abandonment according to the frozen rules. Reconcile schema/migrations and applicable match results/statistics with existing backend conventions.
- Qualify relevant Go authority, parity changes, authenticated API and persistence integration, private-information isolation, replay and race/concurrency behavior, malformed commands and lifecycle. Preserve unaffected RUM-01–06 evidence; run only affected suites. Real frontend multiplayer synchronization belongs to RUM-08; comprehensive browser and security/endurance scope follows.
- Permanently archive exact-source evidence, verify integration, merge and reconcile acceptance. No public release or live production database changes in this milestone. Retain RUM-01-F01 and artwork rights hold.

Closure requires a working authenticated backend on qualified local/test infrastructure, not production activation.
