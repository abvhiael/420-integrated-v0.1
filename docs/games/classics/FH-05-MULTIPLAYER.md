# FH-05 — Authoritative multiplayer and persistence

Status: IMPLEMENTED — qualification pending, not released.

Canadian 500 registers a compiled RuleModule and three seat-limited Go bot policies with the existing authenticated Classic Rooms and Classic Sessions service. No parallel storage or transport. PostgreSQL room, seat, session, command, event, immutable genesis and move-journal tables remain the authority. Four seats only, opposite fixed partners, public admission or private invitation, existing 420ID cookie authentication and block checks. Each move binds the current authenticated seat, engine version and expected transport sequence; immutable request IDs prevent duplicate application. Seeded domain-separated secure shuffle is deterministic only inside trusted replay and never projected. Full snapshot restore is private; existing journal verifies deterministic replay. Generic 120-second timeout terminates abandoned sessions; existing worker enforces bot pacing and stale-sequence rejection. Production mode is rejected until FH-08.

Online loopback preview uses existing /social-api/v1/classic-rooms and /v1/classic-sessions, discovery and invitations, authenticated resume by URL, monotonic sequence and private view, retry of exact pending command across refresh, and approved artwork. Computer decisions use own seat projection and public history only. FH-06 social/history/rematch scope remains separate.

Qualification pending: focused Go adapter and authenticated PostgreSQL matrix, recovery and replay, browser integration and scoped publication. No deployment.
