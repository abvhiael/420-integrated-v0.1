# RUM-08 — Multiplayer Frontend and Social Integration (ACTIVE)

Entry requirement: [RUM-07 backend qualification and closure](RUM-07-BACKEND.md), [frozen rules](rummy/v1/README.md), and [wallet-free local acceptance](RUM-06-LOCAL.md). RUM-07 is merged and its authoritative state, API, persistence, revision/idempotency and private seat projection contracts are qualified. RUM-08 does not authorize public production or alter the local release gate.

## Open acceptance

- Integrate the Rummy online tabletop with the existing authenticated account-social service and 420ID session, without adding a wallet dependency or changing wallet-free local play. Route only through restricted internal acceptance.
- Implement room discovery, private invitations and seat reservations, host configuration (classic/joker, fixed hands or points), avatar selection, roster/consent revision, readiness and authoritative start using the RUM-07 API.
- Wire authenticated draw, meld, layoff, discard, next-hand and leave actions; display only the authenticated seat projection. Render authoritative scores, hand history, opponents' counts, discard top, turn status, deadlines and settlement. Never use browser authority for online scores, random decks or actor identity.
- Implement revision-aware synchronization, retry with identical request IDs, stale-response rejection, reconnect, network-loss/presence signalling, interrupted action recovery, and fail-closed terminal/abandonment transitions. Preserve original countdowns and same-seat identity; no hidden card leakage.
- Integrate existing authorized social facilities (friend discovery, room invitations, supported presence/chat and moderation), verified participant match history/statistics and fresh rematch consent. No automatic seat substitution or implicit consent.
- Preserve 25 avatars, qualified card-back and table-colour settings; keep cosmetic selections local where appropriate and respect the public likeness rights restriction. Preserve the 1970s disco tabletop aesthetic.
- Qualify affected frontend/API contract, revision and privacy behavior, dual independently authenticated browser sessions, local-mode regression, responsive smoke and safe reconnect against isolated PostgreSQL. Full accessibility, security/endurance and production release remain subsequent milestones.
- Retain exact-source receipts, verify readback and merge eligibility, merge and formally close. Execute only affected suites; no production migrations or deployment activation.

RUM-01-F01 and artwork rights hold remain open; RUM-05-F01 was resolved in RUM-07.
