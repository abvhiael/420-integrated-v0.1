# RUM-08 — Multiplayer Frontend and Social Integration (CLOSED — internal qualification)

Entry requirement: [RUM-07 backend qualification and closure](RUM-07-BACKEND.md), [frozen rules](rummy/v1/README.md), and [wallet-free local acceptance](RUM-06-LOCAL.md). RUM-07 is merged and its authoritative state, API, persistence, revision/idempotency and private seat projection contracts are qualified. RUM-08 does not authorize public production or alter the local release gate.

## Implemented acceptance scope

- Integrate the Rummy online tabletop with the existing authenticated account-social service and 420ID session, without adding a wallet dependency or changing wallet-free local play. Route only through restricted internal acceptance.
- Implement room discovery, private invitations and seat reservations, host configuration (classic/joker, fixed hands or points), avatar selection, roster/consent revision, readiness and authoritative start using the RUM-07 API.
- Wire authenticated draw, meld, layoff, discard, next-hand and leave actions; display only the authenticated seat projection. Render authoritative scores, hand history, opponents' counts, discard top, turn status, deadlines and settlement. Never use browser authority for online scores, random decks or actor identity.
- Implement revision-aware synchronization, retry with identical request IDs, stale-response rejection, reconnect, network-loss/presence signalling, interrupted action recovery, and fail-closed terminal/abandonment transitions. Preserve original countdowns and same-seat identity; no hidden card leakage.
- Integrate existing authorized social facilities (friend discovery, room invitations, supported presence/chat and moderation), verified participant match history/statistics and fresh rematch consent. No automatic seat substitution or implicit consent.
- Preserve 25 avatars, qualified card-back and table-colour settings; keep cosmetic selections local where appropriate and respect the public likeness rights restriction. Preserve the 1970s disco tabletop aesthetic.
- Qualify affected frontend/API contract, revision and privacy behavior, dual independently authenticated browser sessions, local-mode regression, responsive smoke and safe reconnect against isolated PostgreSQL. Full accessibility, security/endurance and production release remain subsequent milestones.
- Retain exact-source receipts, verify readback and merge eligibility, merge and formally close. Execute only affected suites; no production migrations or deployment activation.

RUM-01-F01 and artwork rights hold remain open; RUM-05-F01 was resolved in RUM-07.

## Qualification evidence

[Run 52645421168](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52645421168) passed on `a147eaa585be2fe4c925d778b367f6c20af3d6f3`; permanent archive `a3f37ff56d8230944b0857f28c83e40348981759`, [receipt manifest](https://github.com/abvhiael/420-integrated-v0.1/blob/main/qualification/rum08/receipts/SHA256SUMS).

- 14 affected model/local tests passed; actual wallet-free Chromium local persistence regression passed. Internal publication preserved all 203 approved runtime assets, and Cloudflare and repository dist publication remained denied.
- Isolated PostgreSQL 16, three independently authenticated browser contexts (two participants and an outsider), private invitation, consent, avatar synchronization, private hand isolation, identical request retry after lost response, stale rejection, reconnection and unchanged deadline, chat and abandonment passed. Desktop 1440×900, tablet 820×1180, mobile 390×844 had no horizontal overflow. Separate real rematch test verified original roster, fresh consent and idempotency; restricted grants passed with migration 034.
- Public discovery and authoritative gameplay action types use the existing qualified room and RUM-07 authority contracts. 25 avatars, six backs and four felt options remain selectable; online preferences are isolated from local mode. Account blocking uses the existing authorized social moderation boundary. Production deployment and rights disposition are unchanged.

All 16 original receipt checksums were verified by the successful archive/readback job. Integration and exact-source preflight passed; formal closure is recorded below.

## Formal closure

**RUM-08 closure:** [PR #1912](https://github.com/abvhiael/420-integrated-v0.1/pull/1912) merged at [4cad743](https://github.com/abvhiael/420-integrated-v0.1/commit/4cad74345ad4c436367a3e0ef959f6a471ce8fb4); [exact-source preflight #52647007759](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52647007759) passed, 44 non-documentation PR receipt checks passed, and all 90 integration paths and blobs independently matched. The 36 inherited strict MkDocs link warnings remain separately recorded; none introduced by RUM-08. [Closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/main/qualification/rum08/CLOSURE.json). Public production, production migrations and artwork rights remain gated.
