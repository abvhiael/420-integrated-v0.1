# RUM-06 — Local gameplay and persistence (ACTIVE)

RUM-05 is closed. [AI acceptance](RUM-05-AI.md), [closure receipt](../../../qualification/rum05/CLOSURE.json), [tabletop acceptance](RUM-04-TABLETOP.md), [engine acceptance](RUM-03-ENGINES.md), [frozen v1 rules](rummy/v1/README.md). Preserve wallet-free local play, human hotseat and all three computer levels, avatar/card-back/table choices and animation pacing. No public release in this milestone.

## Open acceptance

- Implement versioned durable local match saves and validated restoration, including the complete authoritative transcript, configuration, rules version, seat metadata, per-seat presentation preferences, current hand/turn, scores and settlement history. Never expose concealed hands in public views or logs. Validate replay, conservation and source/schema compatibility before restoration.
- Provide functional resume, new game, save/reset, confirmation and interrupted-session recovery flows. Define storage quota, unavailable/corrupt data and incompatible version handling; avoid destructive overwrite of last good save and duplicate commands/awards.
- Reconcile AI scheduling on save, pause, resume, reload and cancellation; discard stale worker results and avoid duplicate moves. Keep hotseat privacy at restoration and preserve protected-discard continuation safeguards. Support human/AI and all-human configurations without wallet or account.
- Qualify affected persistence and recovery boundaries, deterministic replay, invalid/corrupt saves, scoring and lifecycle, real browser reload/resume, AI interruption, desktop/tablet/mobile and local-only functionality. Reuse unchanged RUM-03/04/05 results; do not run unrelated tests.
- Archive exact-source qualification evidence, merge and reconcile acceptance. RUM-05-F01 requires resolution at the direct engine authority boundary before RUM-07; RUM-01-F01 and artwork rights release hold remain unchanged.

Closure requires actual saved match restoration, safe local lifecycle, scoped qualification and verified integration. Production activation remains RUM-11.
