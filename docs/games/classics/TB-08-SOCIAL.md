# TB-08 — Tarabish social and catalogue integration

Status: QUALIFIED AND CLOSED — PR #1883 merged into main. Production activation remains locked until TB-11.

The restricted catalogue exposes local play without an account and authenticated online tables using existing 420ID/passkey session infrastructure. The approved logo and art are reused. Public discovery, private friend invitations, fixed partnerships, AI seats, resume and rematch use Classic Rooms and Classic Sessions. No wallet, wager or reward authority is added.

Room chat is below the scorecard. Reports are durable, categorized moderation evidence, and mute/unmute preferences are scoped to a participant and room. Strategic signalling and card disclosure are prohibited. Chat never alters rules, awards or Bate outcomes. Migration 032 requires restricted serving-role SELECT/INSERT grants.

History and the fourteen player statistics are computed from verified private replay journals. The view explicitly covers the most recent twenty authorized matches, not lifetime statistics. Calls and awarded declarations are individual; wins, sweeps and highest awarded hand points are partnership measures. Completed matches determine win percentage; only settled hands count. Private cards and seeds are not exposed.

Acceptance: targeted PostgreSQL, restricted publication and real authenticated Chromium checks; retain TB-01 through TB-07 evidence. No production release.

## Qualification and acceptance

All three corrective tests passed: 190 authoritative match actions, four settled hands, social isolation and least privilege, authenticated Chromium and mobile layout. Prior compilation, statistics and restricted publication retained. [Corrective qualification #52336862871](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52336862871); [permanent evidence](https://github.com/abvhiael/420-integrated-v0.1/blob/fd3938784ebc97b5403c69dc738ef82845c74406/qualification/tb08/final/RECEIPT.json). All four ZIP digests and 13 member checksums verified. Production locked until TB-11.

The migration runner now includes migration 032. The shared CCC workflow was unintentionally triggered by the migration registration, passed, and is excluded from TB-08 acceptance. PR scope is limited to the exact-source gate and documentation; unrelated workflows are skipped. No production activation or TB-09 through TB-11 completion is claimed.

## Final integration and closure

[Final closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/main/qualification/tb08/closeout/RECEIPT.json). [PR #1883](https://github.com/abvhiael/420-integrated-v0.1/pull/1883) merged at [1a6f892](https://github.com/abvhiael/420-integrated-v0.1/commit/1a6f892cb759623fd2d0cec442ff308385c08fe0); all 91 integration paths independently matched the qualified PR blobs. [Documentation qualification #52345454093](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52345454093) and three exact-source scope jobs passed; 52 unrelated workflows and 293 jobs skipped. Four unrelated nonrequired Cloudflare failures excluded. TB-09–TB-11 remain pending; BC-18 remains open and production stays locked.
