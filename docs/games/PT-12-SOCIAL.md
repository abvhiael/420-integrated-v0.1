# PT-12 — Potopoly social features, achievements and statistics

**QUALIFIED AND CLOSED — effective on verified merge into main, 2026-12-26. Restricted acceptance only.**

## Acceptance register

| Requirement | Implementation and qualification |
|---|---|
| Public room chat | Occupied authenticated seats; idempotent messages, plain text rendering, bounded list; backend and Chromium passed |
| Private trade negotiations | Active-match sender/recipient visibility, outsider exclusion and block-aware access; backend and Chromium passed |
| Moderation controls | Immutable reports, scoped hiding, sender and public-room host moderation, existing platform-wide blocking; backend and Chromium report/hide passed |
| Completed match history | Transactional server-derived completed results; actual worker-driven Quick Hit match and rematch preservation passed |
| Player/economic statistics | Committed canonical transitions, duplicate trade prevention, cash transfers, completed results and private aggregate statistics; backend and browser passed |
| Leaderboards | Explicit opt-in, public all-human results, minimum five completed matches, block filter; consent and insufficient-sample exclusion passed |
| Achievements | Fifteen cosmetic rules; positive and empty cases plus five below-threshold checks passed |
| Authenticated Cannaseur progression | Explicit own-result sharing under existing capped contribution post XP policy; idempotent sharing and five-point canonical grant passed; no new gameplay XP policy, monetary reward or blockchain authority |

## Qualification evidence

Run [52000159470](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52000159470), job 160778266036, exact source `e389aa828e44667bfa92d4d4529119a4d7fe1d73`.

- TestPT12AchievementThresholds: PASS (0.00s).
- TestPT12SocialAuthorityAndHistory: PASS (22.84s; Go race detector).
- TestPT12ChromiumSocial: PASS (10.80s; three authenticated contexts, 1440/390/320 widths; zero browser errors or external requests).
- Backend build, exact source/scope, 22 source checksum checks, seven evidence-seal checks: PASS.
- Workflow conclusion failure solely because the upload path pointed to pt11 rather than pt12; archive job skipped. No artifact exists.

[Recovered evidence](../../qualification/pt12/recovered-52000159470/) retains the actual timestamped test/check lines, parsed logged browser result, job conclusions, exact source ID, scope and reconstructed SHA-256 source manifest. All ten recovered archive members and 22 source manifest entries were independently recalculated from permanent repository reads (32 matches). The original runner-side archive bytes and original manifest digests were not uploaded and cannot be compared; no claim of original artifact recovery. Corrective workflow commit `e719101d8a1726443e5f5cabaee2e812c5376e88` changes only the upload directory and prints non-secret checksums to the job log for future recovery. No application tests rerun.

## Integration and limitations

Main baseline `2c6a3287412458ae10e22c0a0665337200e5943d`; retained PT-11 runtime and canonical rules with intentional PT-12 transaction and social interface extensions. CI scope restricted to Potopoly; evidence and administrative commits skip CI and Pages. Migration 027 and restricted runtime grants must be applied before activation. Historical PT-11 activity is not retroactively invented. Private histories and rankings are based on server-observed activity from PT-12 forward. No production activation, live migration, publication or integrated production build asserted. Achievements are non-redeemable and confer no gameplay advantage. See [integration record](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt12/INTEGRATION.json).
