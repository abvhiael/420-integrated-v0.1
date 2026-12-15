# RS-8 — Rollin’ Stoned presentation and recovery qualification

Status: **QUALIFIED / CLOSED** for restricted repository acceptance. Production activation is not authorized.

- Tested HEAD: `5b62bf010334a0a6401a8fbce8e134075679370a`.
- Merged [PR #1683](https://github.com/abvhiael/420-integrated-v0.1/pull/1683), merge commit `290f28d685787d8d263084bd7d72cae7b1e6f0f6`.
- Exact-head workflow results: 42 successful, one failed (EU-9); no failed result is relabelled PASS.
- RS-6 and RS-7 each passed 12/12 authenticated Chromium scenarios across 2/3/4 seats and all four formats. RS-7 backend restart and variant statistics passed. RS-8 presentation passed including authoritative signature, reduced motion, persistent volume and mute; RS-6 logs verify five online bot pacing scenarios.
- The final correction preserves the verified My Games variant across asynchronous shell remounts, scopes it to the authenticated actor, and prevents stale selection callbacks. Earlier corrections preserve room interaction targets, bound transport waits, and reconcile acknowledged snapshots and persisted idempotent recovery.
- EU-9 reconciliation: [failed run 49424754870](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754870) reported a bot decision deadline and insufficient workload, not OOM. [Previous run 49403550207](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49403550207) passed four matches / 192 actions, peak cgroup memory 12,558,336 bytes. The intervening commit changes only `bong-goggles/web/core/rollin-stoned-history.js` and `bong-goggles/web/test/rollin-stoned-recovery-browser.mjs`; no EU-9 backend/test inputs changed. Prior evidence is accepted for this restricted closure; the newer failure remains recorded and is not proof of a fixed performance defect. No redundant rerun authorized.
- Localhost TLS warnings observed during prior browser qualification were not demonstrated to cause failure; no certificate security change or production TLS acceptance is asserted.

## Permanent evidence

Five original ZIP archives were uploaded to persistent user Library storage, independently retrieved, verified against original GitHub SHA-256, and ZIP CRC checked. All 76 internal manifest entries across the four manifest-bearing archives passed; the EU-9 failure archive has no manifest or head.txt and is bound by its run metadata and outer digest only. Current RS-6/7/8 head.txt matches the tested HEAD, and previous EU-9 head.txt matches `5bf20033534952e15fdd8667db98cfb91255b4a9`.

| Archive | Bytes | SHA-256 | Persistent Library path / identifier | Manifest entries |
|---|---:|---|---|---:|
| [16826282439](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754854/artifacts/16826282439) | 14941532 | `173b9c5abfde7711094dc30c203e4fcb97fca4f0dc5099d1adb3811a8c9f9eef` | `/RS8-16826282439.zip` / `libfile_af1e55ba9c6c819182337eca695b550b` | 27 |
| [16825916676](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754916/artifacts/16825916676) | 14943314 | `d46898f58412fbd687e0fa57ba4938100ba6a1fa9b655811c055865106826362` | `/RS8-16825916676.zip` / `libfile_a2ae4fa116348191bf3091a89675ac38` | 28 |
| [16827630442](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754851/artifacts/16827630442) | 909631 | `906e10c32e0994f419a2eaf1391ec7d14a7faf76ae36efc20660c5331ba7e068` | `/RS8-16827630442.zip` / `libfile_050dd5dfd4dc8191845ca5295d8dcfd0` | 5 |
| [16818250982](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49403550207/artifacts/16818250982) | 4441264 | `438fcfa32540b7de73b8e38af76fc154c0510e8118e677a55e6f0b625d107d3e` | `/RS8-16818250982.zip` / `libfile_f3406de0e9e481919c3e7a8c27c52ca8` | 16 |
| [16826577806](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754870/artifacts/16826577806) | 641 | `637d126399790b44cb1c637e1fd7a424c6790825764bbf5825dcef485f41c154` | `/RS8-16826577806.zip` / `libfile_e2f7ce93a9408191b13f4fdea118c5d4` | No manifest |

## Exact-HEAD workflow ledger

| Workflow | Run | Result |
|---|---|---|
| RS-3 Rollin Stoned rules qualification | [49424755092](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755092) | success |
| BC-0.12 Classics Test and Release Qualification | [49424755382](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755382) | success |
| BC-3.3 Chess Computer Opponents | [49424755215](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755215) | success |
| DM-2 Dominoes artwork qualification | [49424755159](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755159) | success |
| BC-2.6 Labyrinth History and Social Integration | [49424755361](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755361) | success |
| RS-4 Rollin Stoned computer opponents | [49424754993](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754993) | success |
| BC-4.2 Word Salad Backend Qualification | [49424755177](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755177) | success |
| CK-2.1 Checkers Standard Rules Qualification | [49424755107](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755107) | success |
| BC-1.4 Cribbage Player Frontend | [49424755205](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755205) | success |
| CK-4.1 Checkers Board Rendering | [49424755348](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755348) | success |
| BC-2.7 Labyrinth Final Repository Qualification | [49424755394](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755394) | success |
| BC-4.4.2-B Word Salad Browser Qualification | [49424755057](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755057) | success |
| EU-6 Euchre authenticated multiplayer qualification | [49424755228](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755228) | success |
| BC-1.5 Cribbage Authenticated Multiplayer and Recovery | [49424755275](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755275) | success |
| CK-4.2 Checkers Authenticated Player Interface | [49424755264](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755264) | success |
| BC-3.5 Chess Player Interface | [49424755226](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755226) | success |
| BC-3.7 Chess Automated and Adversarial Qualification | [49424755156](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755156) | success |
| BC-3.4 Chess Player Interface | [49424755336](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755336) | success |
| BG Backgammon dependency qualification | [49424755288](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755288) | success |
| AUTH-8/9/10/11 Wallet-Independent BongGoggles Social | [49424755293](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755293) | success |
| RS-5 Rollin Stoned browser-local qualification | [49424755037](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755037) | success |
| BC-2.4 Labyrinth 325-Point Interface and Source Art Gate | [49424755289](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755289) | success |
| BongGoggles 512 MiB Memory Qualification | [49424755138](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755138) | success |
| Resource 8A8 capacity and manifest qualification | [49424755354](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755354) | success |
| EU-5 Euchre local gameplay qualification | [49424755253](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755253) | success |
| EU-4 Euchre computer opponents | [49424754915](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754915) | success |
| CE-5 Crazy Eights authenticated multiplayer qualification | [49424754874](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754874) | success |
| EU-8 Euchre adversarial security qualification | [49424754880](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754880) | success |
| RS-6 Rollin Stoned authoritative qualification | [49424754854](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754854) | success |
| RS-7 Rollin Stoned lifecycle qualification | [49424754916](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754916) | success |
| RS-2 Rollin Stoned artwork integration | [49424754903](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754903) | success |
| RS-8 Rollin Stoned presentation qualification | [49424754851](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754851) | success |
| EU-9 Euchre performance and gameplay qualification | [49424754870](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754870) | failure |
| DM-6 Dominoes multiplayer qualification | [49424754923](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754923) | success |
| BC-0.5–0.10 Account Rooms, Sessions, Rules, Bots and Communications | [49424754938](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754938) | success |
| Bong Goggles Web Verification | [49424754973](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754973) | success |
| BC-3.6 Chess History and Social Integration | [49424754961](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754961) | success |
| 420ResourceProtocol Audit Qualification | [49424754872](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754872) | success |
| CE-6 Crazy Eights packaged release qualification | [49424754891](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754891) | success |
| DM-5 Dominoes interface qualification | [49424754846](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754846) | success |
| CK-5.1/5.2/6.1/6.2 Checkers Practice and Multiplayer | [49424755155](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424755155) | success |
| Bong Goggles CCC Account Multiplayer | [49424754974](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754974) | success |
| CK-4.3 Checkers Responsive Gameplay and Accessibility | [49424754911](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/49424754911) | success |

Existing 42 successful workflows at `5bf20033534952e15fdd8667db98cfb91255b4a9` remain at their original Actions run locations. This record does not claim that all dependency archives were copied to persistent storage.
