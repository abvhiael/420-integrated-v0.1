# RS-7 — Rollin’ Stoned lifecycle recovery and statistics qualification

Status: **QUALIFIED / CLOSED** (restricted repository acceptance). Production activation is not authorized by this record.

- Qualified HEAD: `288ca7c0d61ee855ac06aa4fb66668202b934e43`
- Merged PR: [#1680](https://github.com/abvhiael/420-integrated-v0.1/pull/1680)
- Merge commit: `6255f99a2d14a7a748acb3586f163ceec39fb445`
- Exact-HEAD workflows: 44/44 passed.
- Authenticated Chromium lifecycle matrix: 12/12, 2/3/4 seats across Classic, Double, Triple and Deluxe, human and mixed bot rosters.
- Dedicated backend process restart test passed; naturally completed PostgreSQL matches: 8/8, two per variant, aggregate statistics and cold-service history retrieval passed.
- Cold history retrieval took 16.610889578 seconds under race qualification, confirming the prior eight-second HTTP deadline was insufficient; corrected endpoint-specific 30-second deadline passed.
- Qualification covers the actual scenarios in the retained logs. The process restart test exercises one committed-action restart scenario, not an exhaustive OS-process restart at every lifecycle stage. Cold statistics retrieval reconstructs the service object and durable journals, not an OS restart. No deployed production acceptance or untested lifecycle scenario is asserted.

## Permanent evidence

Original Actions retention is temporary. All four archives were copied to persistent user Library storage, independently retrieved from that storage and checked against the original GitHub SHA-256 digest and ZIP CRC. All 32 entries covered by internal manifests were independently verified, including exact HEAD in the three manifest-bearing archives. The fourth archive has no internal manifest; its outer digest and ZIP CRC were verified.

| Archive | Bytes | SHA-256 | Persistent Library path / identifier | Verification |
|---|---:|---|---|---|
| [Lifecycle 16793098534](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995518/artifacts/16793098534) | 14939378 | `7a81538f0bb1d31e18cf2c0775d39dd908b4908ae6d18b1c41e323e5d85ebd37` | `/RS7-288ca7c-16793098534.zip` / `libfile_81b912328e6081918d8c806c69036b50` | 28 manifest entries, exact HEAD |
| [Completed statistics 16793103309](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995520/artifacts/16793103309) | 973 | `a07cc3d85aebd79fc6fc30da321a331365188753557ead1fac6f70377863315f` | `/RS7-288ca7c-16793103309.zip` / `libfile_ac9624e85a088191a760476c22cfd61b` | 2 manifest entries, exact HEAD |
| [Shared race 16797715676](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995634/artifacts/16797715676) | 14589 | `2575bb1cd95e04ea66bb3faf36eca5f1f6d6123ce725e4d20257d8b00518f5c5` | `/RS7-288ca7c-16797715676.zip` / `libfile_949b5d612d648191a030a61105bb5f18` | 2 manifest entries, exact HEAD |
| [Shared Backgammon browser 16797436512](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995634/artifacts/16797436512) | 15257533 | `b02cae397bc5f25033bdb104b45939586e92cbc59ad0df690e1ca0a4d3126ae5` | `/RS7-288ca7c-16797436512.zip` / `libfile_f0b49b8c49388191a3d8a0a9b229ef40` | outer digest and CRC only; no internal manifest |

Other workflow results are indexed below; this record does not assert permanent copies of every individual dependency artifact. Prior successful workflow records are retained at their original run locations.

## Exact-HEAD workflow ledger

| Workflow | Run | Result |
|---|---|---|
| Resource 8A8 capacity and manifest qualification | [49356995500](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995500) | success |
| BC-2.4 Labyrinth 325-Point Interface and Source Art Gate | [49356995626](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995626) | success |
| CE-6 Crazy Eights packaged release qualification | [49356995483](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995483) | success |
| CK-4.2 Checkers Authenticated Player Interface | [49356996076](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996076) | success |
| DM-6 Dominoes multiplayer qualification | [49356995731](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995731) | success |
| BC-2.7 Labyrinth Final Repository Qualification | [49356996194](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996194) | success |
| CK-2.1 Checkers Standard Rules Qualification | [49356996267](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996267) | success |
| Bong Goggles CCC Account Multiplayer | [49356995774](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995774) | success |
| EU-5 Euchre local gameplay qualification | [49356995658](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995658) | success |
| RS-2 Rollin Stoned artwork integration | [49356996248](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996248) | success |
| BC-2.6 Labyrinth History and Social Integration | [49356996245](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996245) | success |
| BC-1.5 Cribbage Authenticated Multiplayer and Recovery | [49356996342](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996342) | success |
| BC-4.2 Word Salad Backend Qualification | [49356996283](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996283) | success |
| BC-4.4.2-B Word Salad Browser Qualification | [49356995989](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995989) | success |
| DM-5 Dominoes interface qualification | [49356995699](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995699) | success |
| RS-5 Rollin Stoned browser-local qualification | [49356995722](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995722) | success |
| BC-0.12 Classics Test and Release Qualification | [49356995721](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995721) | success |
| CE-5 Crazy Eights authenticated multiplayer qualification | [49356996041](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996041) | success |
| CK-4.3 Checkers Responsive Gameplay and Accessibility | [49356996259](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996259) | success |
| BG Backgammon dependency qualification | [49356996304](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996304) | success |
| BC-3.7 Chess Automated and Adversarial Qualification | [49356996166](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996166) | success |
| BC-3.5 Chess Player Interface | [49356995869](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995869) | success |
| EU-9 Euchre performance and gameplay qualification | [49356995556](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995556) | success |
| RS-4 Rollin Stoned computer opponents | [49356995511](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995511) | success |
| Bong Goggles Web Verification | [49356995627](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995627) | success |
| RS-7 completed match statistics acceptance | [49356995520](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995520) | success |
| RS-3 Rollin Stoned rules qualification | [49356995787](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995787) | success |
| CK-5.1/5.2/6.1/6.2 Checkers Practice and Multiplayer | [49356995508](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995508) | success |
| EU-8 Euchre adversarial security qualification | [49356996204](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996204) | success |
| DM-8 Dominoes security and resource qualification | [49356995684](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995684) | success |
| RS-7 Rollin Stoned lifecycle qualification | [49356995518](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995518) | success |
| BC-3.3 Chess Computer Opponents | [49356995502](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995502) | success |
| BC-2.5 Labyrinth Authenticated Human Multiplayer | [49356996093](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996093) | success |
| BC-1.6 Authenticated Cribbage Challenges and Social | [49356995478](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995478) | success |
| RS-6 Rollin Stoned authoritative qualification | [49356995485](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995485) | success |
| DM-2 Dominoes artwork qualification | [49356995505](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995505) | success |
| BC-3.4 Chess Player Interface | [49356995974](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995974) | success |
| CK-4.1 Checkers Board Rendering | [49356996165](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996165) | success |
| EU-6 Euchre authenticated multiplayer qualification | [49356995560](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995560) | success |
| BongGoggles 512 MiB Memory Qualification | [49356996352](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996352) | success |
| 420ResourceProtocol Audit Qualification | [49356995506](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995506) | success |
| BC-3.6 Chess History and Social Integration | [49356996332](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996332) | success |
| BC-0.5–0.10 Account Rooms, Sessions, Rules, Bots and Communications | [49356995634](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356995634) | success |
| AUTH-8/9/10/11 Wallet-Independent BongGoggles Social | [49356996247](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49356996247) | success |

## Previous qualification ledger (superseded HEAD 955254db8696383dbb86c3949330870ce5312194)

| Workflow | Run | Result |
|---|---|---|
| EU-8 Euchre adversarial security qualification | [49346356019](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346356019) | success |
| DM-5 Dominoes interface qualification | [49346356413](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346356413) | success |
| BC-2.5 Labyrinth Authenticated Human Multiplayer | [49346356056](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346356056) | success |
| RS-7 completed match statistics acceptance | [49346357516](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357516) | failure |
| RS-7 Rollin Stoned lifecycle qualification | [49346357196](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357196) | success |
| RS-5 Rollin Stoned browser-local qualification | [49346356077](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346356077) | success |
| CE-5 Crazy Eights authenticated multiplayer qualification | [49346357269](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357269) | success |
| Bong Goggles CCC Account Multiplayer | [49346357256](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357256) | success |
| DM-2 Dominoes artwork qualification | [49346356159](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346356159) | success |
| BC-3.3 Chess Computer Opponents | [49346357223](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357223) | success |
| RS-6 Rollin Stoned authoritative qualification | [49346357489](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357489) | success |
| RS-3 Rollin Stoned rules qualification | [49346357534](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357534) | success |
| CK-5.1/5.2/6.1/6.2 Checkers Practice and Multiplayer | [49346356074](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346356074) | success |
| DM-8 Dominoes security and resource qualification | [49346357117](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357117) | success |
| CE-6 Crazy Eights packaged release qualification | [49346356190](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346356190) | success |
| RS-2 Rollin Stoned artwork integration | [49346356886](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346356886) | success |
| BC-2.4 Labyrinth 325-Point Interface and Source Art Gate | [49346357048](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357048) | success |
| BongGoggles 512 MiB Memory Qualification | [49346357131](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357131) | success |
| BC-0.12 Classics Test and Release Qualification | [49346357410](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357410) | success |
| BC-1.6 Authenticated Cribbage Challenges and Social | [49346357235](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357235) | success |
| BC-2.6 Labyrinth History and Social Integration | [49346357330](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357330) | success |
| CK-2.1 Checkers Standard Rules Qualification | [49346357477](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357477) | success |
| BC-2.7 Labyrinth Final Repository Qualification | [49346357189](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357189) | success |
| BC-1.5 Cribbage Authenticated Multiplayer and Recovery | [49346357518](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357518) | success |
| CK-4.1 Checkers Board Rendering | [49346357524](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357524) | success |
| BC-4.4.2-B Word Salad Browser Qualification | [49346357475](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357475) | success |
| EU-6 Euchre authenticated multiplayer qualification | [49346356088](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346356088) | success |
| RS-4 Rollin Stoned computer opponents | [49346357181](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357181) | success |
| BC-4.2 Word Salad Backend Qualification | [49346357542](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357542) | success |
| EU-5 Euchre local gameplay qualification | [49346356020](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346356020) | success |
| DM-6 Dominoes multiplayer qualification | [49346356840](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346356840) | success |
| Resource 8A8 capacity and manifest qualification | [49346357360](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357360) | success |
| BG Backgammon dependency qualification | [49346357179](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357179) | success |
| BC-3.6 Chess History and Social Integration | [49346357170](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357170) | success |
| BC-3.4 Chess Player Interface | [49346357225](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357225) | success |
| BC-3.7 Chess Automated and Adversarial Qualification | [49346357533](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357533) | success |
| Bong Goggles Web Verification | [49346356318](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346356318) | success |
| BC-0.5–0.10 Account Rooms, Sessions, Rules, Bots and Communications | [49346356055](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346356055) | failure |
| 420ResourceProtocol Audit Qualification | [49346357039](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357039) | success |
| BC-3.5 Chess Player Interface | [49346357481](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357481) | success |
| CK-4.2 Checkers Authenticated Player Interface | [49346357218](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357218) | success |
| CK-4.3 Checkers Responsive Gameplay and Accessibility | [49346357631](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357631) | success |
| EU-9 Euchre performance and gameplay qualification | [49346356041](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346356041) | success |
| AUTH-8/9/10/11 Wallet-Independent BongGoggles Social | [49346357311](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49346357311) | cancelled |
