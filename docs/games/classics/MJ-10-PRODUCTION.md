# MJ-10 — Production publication and operational verification

**OPEN — local publication and authenticated multiplayer remain separate gates.**

Closed MJ-9: `a368cc580670a6e07aeea278cd52b435eb09bf9e`. Canonical rules blob `d93a159a74e08ced2f2595b3838f1f449df022a3`. Retain MJ-1 through MJ-9 evidence, including owner-approved reference exception. No economic or rules changes.

| Gate | Acceptance | Status |
| --- | --- | --- |
| Production local catalogue and deployment | Exact published frontend, all 218 PNG assets and 46 unique tile faces; direct routes, desktop/mobile, three computer difficulties, wallet-free, printable rules and complete local terminal progression | Pending |
| Render backend | Patched Go 1.26.12 build, verified production deployment identifier and healthy service | Blocked |
| PostgreSQL | Migrations 021/022 plus any required intervening canonical schema; exact least-privilege runtime grants, TLS certificate verification, canonical rule binding | Blocked |
| Authenticated online | Four-player and mixed games, admission, chat, history, rematches, authoritative scoring, restart and reconnection | Blocked |
| Evidence and rollback | Immutable release IDs, live evidence, independent archive readback and verified rollback procedure | Pending |

## Operational dependency

2026-12-22: Neon project `patient-night-81272367`, main branch `br-dark-cloud-becyw66f`, is archived. Actual read-only SQL returned HTTP 402: account/project quota exceeded. Project metadata quota reset 2027-01-01T00:00:00Z (not proof of restored service). Render service `srv-dc0iijm1egvs7382fkag` auto-deploy disabled; previous live deployment `dep-dcip4cmtlv9c738itf3g`. No migration, grants, backend deployment, restart or activation attempted against unavailable DB. No paid upgrade, quota change or operational deferral authorized. Existing games' configuration must remain unchanged.

## Release and rollback

Production gate: exact MJ-9 evidence token in `SOCIAL420_MAHJONG_RELEASE_AUTHORIZATION`; `SOCIAL420_MAHJONG_MODE=production` only after database owner applies canonical migrations and `deployments/bong-goggles-mahjong/runtime-grants.sql` for the established runtime role, validates secure connectivity and readiness. Existing account, room and communications dependencies required. Verify `/social-api/mahjong-readiness` returns the exact production ruleset/evidence and healthy worker. Never use restricted-acceptance as a production bypass. Wallet-free local route does not depend on backend.

Rollback frontend to recorded preceding Cloudflare Pages deployment via existing dashboard rollback (preserve production environment variables). Backend: disable Mahjong activation and restore preceding known-good Render deployment only after healthy DB and compatibility review; do not drop additive tables or delete match history. No destructive rollback or live restart rehearsal while DB unavailable. Verify local routes and backend health following any rollback.

MJ-10 and BC-14 remain open until all required live gates pass or explicit owner deferral is recorded.
