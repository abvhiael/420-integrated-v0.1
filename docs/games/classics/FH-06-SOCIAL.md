# FH-06 — Social features and competitive lifecycle

Status: QUALIFIED AND CLOSED (2026-12-25, effective on main merge); restricted acceptance only.

Existing authenticated room chat, invitations, rematches, verified journal-derived recent-match history and competitive statistics are integrated. History is an explicitly bounded 20-match authorized sample; contracts are counted for the viewer's partnership in naturally completed matches, abandonment is separate, opposing difficulties may overlap. Rematches retain original partnership composition and bot difficulty and require new human consent. Wallet-free catalogue entry is restricted to loopback until FH-08. No wallet, wagering, rewards or production activation.

## Acceptance register and closure

| Acceptance gate | Result |
|---|---|
| Persistent authenticated room chat, deduplication, outsider/guest rejection and block enforcement | PASS — PostgreSQL lifecycle and authenticated Chromium |
| Verified match history and competitive win/loss, partnership, contract and opposing-difficulty statistics | PASS — complete match, 689 accepted commands and 15 completed hands |
| Abandonment separate from competitive results | PASS — backend and browser |
| Consent-bound rematch, immutable original roster and preserved bot difficulty | PASS — authorization, idempotent retry, new lobby and fresh match |
| Invitation inbox and nonfriend former-participant consent | PASS — authenticated backend and browser |
| Wallet-free local navigation and release boundary | PASS — four scoped frontend regressions |
| Concurrent lobby synchronization | PASS — corrective Chromium seat configuration response and roster readback |
| Chat draft preservation and inert stored markup | PASS — desktop and mobile authenticated browser contexts, zero browser errors |
| Permanent evidence and independent readback | PASS — 20/20 internal checksums, ZIP CRC, SHA-256, Git blob and exact source/run identities |

[Original qualification #51849042584](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51849042584) passed all four frontend regressions and the authenticated PostgreSQL lifecycle (689 accepted commands, 15 completed hands). Chromium timed out waiting for a computer-seat update. Corrective commit `cef60b9d0ea9ca9ee29b85550071af5ba198b05b` serializes lobby/lifecycle intent against polling and refreshes authoritative room revisions before mutations, with target-seat identity checks. The browser fixture explicitly verifies successful seat mutation responses and captures failure diagnostics. [Corrective qualification and archive #51851180619](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51851180619) passed both jobs. Only the outstanding Chromium qualification was executed; all four frontend tests and the original PostgreSQL logs were retained byte-for-byte. Exact qualified implementation: `1cd53b6e3fb443413cc16680e96ccf911a7c96be`.

The complete competitive match was qualified by authenticated PostgreSQL integration with deterministic test inputs and accelerated eligible turn timestamps. Chromium exercised two authenticated desktop/mobile contexts, lobby synchronization, room and in-game chat, stored-XSS inertness, preserved chat drafts, abandonment, invitation acceptance and fresh rematch creation; it did not play a full browser match. Recent authorized 20-match statistics are not lifetime totals or a global leaderboard. Chat reuses existing participant authorization, bounded message validation, rate limits and block enforcement; no new moderation service is claimed. No live production database, live identity broker, wallet or wagering integration was qualified. FH-07 endurance/security and FH-08 production activation remain open.

Permanent [evidence](../../../qualification/fh06/):

- Original artifact 17872974546, 3,974 bytes, SHA-256 `09d6400991ce0987ab035a7635fac709e7baa4cbbc436f169391a849c5e0c80c`, Git blob `69e252bed39254dc2391c4492e2e5c6d531fdd6f`; 8/8 internal checksums.
- Corrective artifact 17873729472, 340,336 bytes, SHA-256 `6bc61386612c4a4e507a2330a48fb051613a848540e20932a28a8c082d472de8`, Git blob `99a4e80be697b38270667cbf22475db29abebb30`; 12/12 internal checksums.

Independent download verification established both ZIP CRCs, complete member inventories, 20 internal checksums, source/run identities, retained log byte identity, browser acceptance flags and repository Git tree blob/size readback. Only evidence and administrative records follow the qualified candidate. Closure takes effect on main merge.
