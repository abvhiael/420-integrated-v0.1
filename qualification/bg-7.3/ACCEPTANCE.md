# BG-7.3 acceptance certificate

Qualified HEAD: b7ae5d513f168312d9f11dc5dc03f3b6f1279d6d
PR: #1547
Dedicated workflow: 47046977204, job 144049055987, success.
Backgammon dependency workflow: 47046977198, success.
22 successful runs, zero failures, two unrelated cancellations (Labyrinth interface and Chess adversarial; both passed preceding HEAD). Auth/security passed.

Verified original artifact 15691247830, 5099232 bytes, six screenshots, SHA256 7e0bfb505b0646220da6e6c513841202ad926f372a64b4862ffc8a6e83c6b456. Persistent original ZIP retained in user's ChatGPT Library: /BongGoggles/Qualification/BG-7.3/bg73-live-browser-evidence.zip (library file libfile_44f10530465481918dea36d62afbb4e5). Archive hash independently verified against GitHub digest.

Acceptance: strict cube take/drop, Crawford/post-Crawford, authenticated point match, all three AI levels, private/public admission, concurrent replay, authorization, resignation, TCP recovery, process restart, real Chromium desktop/tablet/mobile, durable action acknowledgement, chat delivery/recovery/deduplication, revocation. Dedicated technical acceptance PASS. This record does not authorize production activation beyond the scope of BG-7.3.

## Retained qualification log excerpts

```
2026-12-03T06:15:05.3932611Z === RUN   TestBG73PointMatchCubeAndCrawford
2026-12-03T06:15:05.3933446Z     bg73_integrated_acceptance_integration_test.go:130: point match completed; cube taken=true dropped=true Crawford=true post-Crawford=true
2026-12-03T06:15:05.3933888Z --- PASS: TestBG73PointMatchCubeAndCrawford (54.91s)
2026-12-03T06:15:05.3934086Z === RUN   TestBG73AuthenticatedBots
2026-12-03T06:15:05.3936804Z === RUN   TestBG73AuthenticatedBots/easy
2026-12-03T06:15:05.3937084Z === RUN   TestBG73AuthenticatedBots/medium
2026-12-03T06:15:05.3937335Z === RUN   TestBG73AuthenticatedBots/hard
2026-12-03T06:15:05.3937507Z --- PASS: TestBG73AuthenticatedBots (38.13s)
2026-12-03T06:15:05.3937722Z     --- PASS: TestBG73AuthenticatedBots/easy (11.99s)
2026-12-03T06:15:05.3937955Z     --- PASS: TestBG73AuthenticatedBots/medium (15.03s)
2026-12-03T06:15:05.3938213Z     --- PASS: TestBG73AuthenticatedBots/hard (11.11s)
2026-12-03T06:15:05.3938624Z === RUN   TestBG73PrivateRoomAuthorizationConcurrentReplayResignationChat
2026-12-03T06:15:05.3938966Z --- PASS: TestBG73PrivateRoomAuthorizationConcurrentReplayResignationChat (0.32s)
2026-12-03T06:15:05.3939294Z === RUN   TestBackgammonAuthenticatedOnlineCompletionAndNetworkRecovery
2026-12-03T06:15:05.3941414Z --- PASS: TestBackgammonAuthenticatedOnlineCompletionAndNetworkRecovery (18.31s)
2026-12-03T06:15:05.3942637Z     bg7_process_restart_integration_test.go:113: authenticated process restart verified: old PID=3516 new PID=3524 sequence=2->3 journal=2
2026-12-03T06:15:05.3985783Z     ck9_process_restart_integration_test.go:112: authenticated process restart verified: old PID=3649 new PID=3657 sequence=2->3 journal=2
2026-12-03T06:15:05.4146373Z     classic_labyrinth_final_integration_test.go:69: BC-2.7 two-human 325-point match completed in 220 moves; scores=[359 297], winner seat=0
2026-12-03T06:15:18.2142434Z [36;1mgo test -v -race -tags account420_integration,bg73_browser -timeout=8m -count=1 ./services/bong-goggles-account-social -run '^TestBG73LiveBrowserMultiplayer$'[0m
2026-12-03T06:15:38.8659492Z === RUN   TestBG73LiveBrowserMultiplayer
2026-12-03T06:15:45.5242681Z     bg73_live_browser_integration_test.go:50: browser 1366: Live authenticated browser peers, durable original action, one chat record and revocation verified at 1366
2026-12-03T06:15:52.6974943Z     bg73_live_browser_integration_test.go:50: browser 768: Live authenticated browser peers, durable original action, one chat record and revocation verified at 768
2026-12-03T06:15:58.4922989Z     bg73_live_browser_integration_test.go:50: browser 390: Live authenticated browser peers, durable original action, one chat record and revocation verified at 390
2026-12-03T06:15:58.5705923Z --- PASS: TestBG73LiveBrowserMultiplayer (19.70s)
2026-12-03T06:16:00.6408075Z SHA256 digest of uploaded artifact zip is 7e0bfb505b0646220da6e6c513841202ad926f372a64b4862ffc8a6e83c6b456
2026-12-03T06:16:01.1045301Z Artifact bg73-live-browser-evidence.zip successfully finalized. Artifact ID 15691247830
2026-12-03T06:16:01.1046100Z Artifact bg73-live-browser-evidence has been successfully uploaded! Final size is 5099232 bytes. Artifact ID is 15691247830
```
