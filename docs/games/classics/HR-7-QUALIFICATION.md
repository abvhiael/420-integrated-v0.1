# HR-7 — Persistence, recovery and social integration

Status: CLOSED (restricted repository acceptance; public release remains gated).

- PR #1720; qualified head `77eb62f826d79bf91b9c853248f86862e3aff42d`; merge commit `40184ac8250ed25f698ddfae0efb41ce4634ee49`.
- Lifecycle workflow 50227997742, job 154911027310: PASS. Display name retains cosmetic GF-7 prefix; exact Hearts-specific tests executed.
- TestHR7InterruptedActions: PASS (11.91 s). Durable private pass, exchange, card play, trick capture, round scoring and next-round sequences 2, 5, 6, 9, 57, 58; duplicate/stale/conflicting commands checked.
- TestHR7AuthenticatedBackendProcessRestart: PASS (0.89 s). Killed process PID 8105 replaced by PID 8113; authenticated HTTP recovery, persisted chat, same-request replay and next action sequence 2 to 3 with two journal entries.
- TestHR7AuthenticatedBrowser: PASS (11.89 s). Four seats, two humans/two bots; lost acknowledgement, offline recovery, multiple tabs, account switch, private projection isolation, chat, history, resignation and rematch/invitation recovery.
- HR-6 backend regression run 50227997656 job 154911026774: PASS; HR-6 PostgreSQL and authenticated Chromium regression run 50227997604 job 154911026525: PASS.
- Original artifacts 17196397252, 17196382262 and 17197130790 retained in [permanent qualification archive](https://chatgpt.com/library/d/6b24d73c5e4c8191871f22a7f093c763). Independently downloaded Library copies compared byte-for-byte with original downloads; GitHub ZIP SHA-256 digests, ZIP CRC, exact head.txt and all eleven internal SHA-256 entries verified. Full job logs and artifact metadata retained alongside this record.
- 22 unrelated workflows excluded. No qualification reruns requested for closure. Public release remains gated; HR-5 local gameplay preserved. Browser acceptance is restricted four-seat mixed configuration, not live production acceptance.
