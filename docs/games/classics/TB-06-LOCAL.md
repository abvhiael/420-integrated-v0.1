# TB-06 — Wallet-free single-player Tarabish

**Status:** QUALIFIED AND CLOSED (PR #1876 merged); not deployed. Parent BC-18. Dependencies: [TB-02 rules](TB-02-RULES.md), [TB-03 engine](TB-03-ENGINE.md), [TB-04 AI](TB-04-AI.md), [TB-05 tabletop](TB-05-TABLETOP.md).

## Implementation acceptance

The existing rules engine, difficulty policies and approved tabletop artwork are retained. The local session host journals accepted commands, reconstructs authoritative state on resume, persists preferences and completed match history, and restores pending revelations. Saves remain on the local device; no account or wallet is required.

The tabletop provides configurable AI difficulty and avatar selection, a new match, explicit resume, restart, rematch, practice hints, an expanded rules popup and printable rules. The human sits South with the North AI as partner. Local match progression uses the existing authoritative engine.

The restricted catalogue candidate publishes the actual Tarabish tabletop and assets when `BG_TARABISH_ACTIVATION=restricted-acceptance`. The default remains disabled; production activation is not authorized in TB-06. The isolated publication helper and actual catalogue renderers were exercised; a full shared web build and live deployment were not performed.

## Qualification register

| Scope | Result |
| --- | --- |
| Human calls trump, passes, or is forced as dealer; partner and opponent calls | PASS |
| Kitty revelation, valid/invalid card selection, mandatory overtrumping | PASS |
| Twenty, fifty, competing and cancelled runs; Bella | PASS |
| Made contract, bate, half-bate | PASS |
| Full match completion and rematch | PASS |
| Local settings, save/reload/resume and interruption recovery | PASS |
| Guest catalogue navigation, practice, restart, rules and print flow | PASS |
| Default production catalogue lock | PASS |

Exact qualified source: `4675eaa6eb76db83bf45f3a16147a0eaee3b5e72`.

[Single-player qualification #52218096330](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52218096330): 1,184 local assertions, 785 accepted commands, 27 recovery checks; Chromium 114 assertions, five-hand match 331–539, 45 human card plays, 242 accepted commands, zero browser errors and zero external requests. Ninety published artwork assets verified. Three browser screenshots retained.

[Permanent evidence archival #52218395664](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52218395664) independently downloaded the original qualification ZIP, checked its SHA-256 against the recorded digest, verified all 11 internal member checksums and committed the original evidence. The archived ZIP blob was independently reconciled against the downloaded artifact.

- [Permanent acceptance receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/a7cf20c64fe01ec6c9c23cd6d0a6218c851c7431/qualification/tb06/final/RECEIPT.json)
- [Original evidence ZIP](https://github.com/abvhiael/420-integrated-v0.1/blob/a7cf20c64fe01ec6c9c23cd6d0a6218c851c7431/qualification/tb06/final/original.zip)
- [Qualified source](https://github.com/abvhiael/420-integrated-v0.1/commit/4675eaa6eb76db83bf45f3a16147a0eaee3b5e72)

## Integration boundary

Functional qualification is complete for this restricted single-player candidate. Exact-source PR CI gates require the exact retained qualification and administrative integration delta. Main integration and documentation qualification passed; TB-06 is formally closed. Temporary qualification and archival workflow files are excluded from the integration diff; their historical runs remain available. Multiplayer, broader release work and production activation remain subsequent milestones. No unrelated game, resource or authentication test suite was requested by these scoped qualification and archival runs.

## Final closeout

[PR #1876](https://github.com/abvhiael/420-integrated-v0.1/pull/1876) merged into `main` at [`78924aa0e739ec58696b50a65c39f0cea6431d63`](https://github.com/abvhiael/420-integrated-v0.1/commit/78924aa0e739ec58696b50a65c39f0cea6431d63). [Documentation qualification #52219751861](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52219751861) passed all 18 job steps; all 49 PR Actions workflows passed, including 48 exact-source scope workflows. [Final pre-merge disposition](https://github.com/abvhiael/420-integrated-v0.1/pull/1876#issuecomment-8139381015) records five unrelated external Cloudflare Workers build failures and the `unstable` status; no repository protection settings were changed. [Permanent closeout receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/ec7eec5056350ed5dba20b59f50b9a4e20ebd6e5/qualification/tb06/closeout/RECEIPT.json) records the successful documentation steps, all PR workflow results and all 248 check runs. The original qualification evidence is unchanged. TB-07–TB-11 remain pending, BC-18 remains open, and production activation remains locked.
