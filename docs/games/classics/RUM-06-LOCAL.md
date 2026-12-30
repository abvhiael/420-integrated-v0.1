# RUM-06 — Local gameplay and persistence (CLOSED)

RUM-05 is closed. [AI acceptance](RUM-05-AI.md), [closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/3b2945c6f93eac1ea011a8b6f9da72dfbd3c461d/qualification/rum05/CLOSURE.json), [tabletop acceptance](RUM-04-TABLETOP.md), [engine acceptance](RUM-03-ENGINES.md), [frozen v1 rules](rummy/v1/README.md). Preserve wallet-free local play, human hotseat and all three computer levels, avatar/card-back/table choices and animation pacing. No public release in this milestone.

## Open acceptance

- Implement versioned durable local match saves and validated restoration, including the complete authoritative transcript, configuration, rules version, seat metadata, per-seat presentation preferences, current hand/turn, scores and settlement history. Never expose concealed hands in public views or logs. Validate replay, conservation and source/schema compatibility before restoration.
- Provide functional resume, new game, save/reset, confirmation and interrupted-session recovery flows. Define storage quota, unavailable/corrupt data and incompatible version handling; avoid destructive overwrite of last good save and duplicate commands/awards.
- Reconcile AI scheduling on save, pause, resume, reload and cancellation; discard stale worker results and avoid duplicate moves. Keep hotseat privacy at restoration and preserve protected-discard continuation safeguards. Support human/AI and all-human configurations without wallet or account.
- Qualify affected persistence and recovery boundaries, deterministic replay, invalid/corrupt saves, scoring and lifecycle, real browser reload/resume, AI interruption, desktop/tablet/mobile and local-only functionality. Reuse unchanged RUM-03/04/05 results; do not run unrelated tests.
- Archive exact-source qualification evidence, merge and reconcile acceptance. RUM-05-F01 requires resolution at the direct engine authority boundary before RUM-07; RUM-01-F01 and artwork rights release hold remain unchanged.

Closure requires actual saved match restoration, safe local lifecycle, scoped qualification and verified integration. Production activation remains RUM-11.

## Implementation

Local play includes explicit single-player and shared-device setup, configurable computer opponents, legal practice hints, autosave and manual save, private resume, corrupted/obsolete save recovery, history, human-seat wins/losses/ties and points, rematch and printable rules. Gameplay has no account, wallet, backend, blockchain or database dependency.

Version 1 uses alternating browser-local journal slots, accidental-corruption checksum, frozen rules version, sequence and authoritative transcript replay. Reset writes a durable tombstone. Restore reconstructs public AI memory, preserves cosmetics and hand order, uses fresh secure entropy for subsequent recycling, and does not reveal private hands automatically. AI pause survives reload and stale workers are cancelled. History retains 250 completed matches, deduplicates match IDs and reconciles scores against rounds. Saves are private to the browser origin, not encrypted against the device owner. The 3.5-million-character per-save ceiling and browser quota are enforced; failed writes retain the last valid save and display a warning. Concurrent-tab changes are checked before writes; this is not an authenticated cross-tab locking mechanism. Public release and existing artwork restrictions remain unchanged.

Qualification passed: local model and actual browser recovery, history, practice, rematch, printing, AI interruption and affected tabletop regressions. Unchanged engine and AI policy evidence is reused.

## Final qualification

[Run #52572030181](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52572030181) passed on exact source `2162d07cc125373ccae29745b560594affdbf88f`. Eleven focused model/controller tests passed, including versioned replay, corrupted/obsolete save handling, quota and concurrent-tab protection, durable reset, fresh recycle entropy, score/history deduplication and private practice hints. Actual Chromium local recovery, AI worker and human tabletop reports all passed (14 screenshots, zero page errors); actual tab close/reopen, 2–4 seats, pause/reload/resume, print controls, history, rematch and no external requests verified. The internal bundle contains 12 code files and 203 unchanged runtime artworks. Both release-lock denials passed. Twenty-seven archive checksums and independent repository readback passed. All 22 source and 11 dependency pins matched. [Exact-source manifest](https://github.com/abvhiael/420-integrated-v0.1/blob/3b2945c6f93eac1ea011a8b6f9da72dfbd3c461d/qualification/rum06/FINAL.json). Temporary workflow archived inactive. Local browser storage limits and device-owner access apply; RUM-05-F01 remains required before direct multiplayer authority integration. No public activation or backend deployment.

## Formal closure

PR #1909 merged into main at `d15445834a5d200c5be328f876cc5d40c9a33d82`; all 41 integration paths independently matched without missing, unexpected or mismatched blobs. GitHub reported clean mergeability and accepted the ordinary merge. No separate PR documentation qualification was observed. [Closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/3b2945c6f93eac1ea011a8b6f9da72dfbd3c461d/qualification/rum06/CLOSURE.json). RUM-07 is active; RUM-05-F01 is its direct authority entry requirement.


**RUM-05-F01 disposition (RUM-07): RESOLVED.** Both JavaScript and Go direct authorities now reject stranded protected-discard meld/layoff actions and allow ordinary final discards after the protected card is consumed. The corrected 33-scenario/3,790-command parity suite and authenticated service qualification passed. [RUM-07 closure](RUM-07-BACKEND.md). Historical RUM-05 and RUM-06 receipts remain unchanged.
