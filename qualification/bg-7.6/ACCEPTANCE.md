# BG-7.6 acceptance certificate

Qualified HEAD: d92073824e7a0e83764e2219a0c9d9a0d92b148d
PR: #1553
Dedicated workflow: 47174073179 (success; 13/13 jobs).
All 15 registered PR workflows succeeded. No failures or cancellations.

All six lanes (art, rules, AI, frontend, backend, integration) were executed, as verified in the original consolidated qualification-summary.json. All seven original ZIP archives were independently SHA-256 checked against GitHub's published digests and passed ZIP integrity checks before upload to persistent ChatGPT Library storage, outside Actions artifact expiry. Storage: /BongGoggles/Qualification/BG-7.6, https://chatgpt.com/library/d/6b11bb5e42608191aaff8d26587e9a2b.

## Original artifact inventory

| Archive | Artifact ID | Bytes | GitHub SHA-256 | Persistent library ID |
|---|---:|---:|---|---|
| backgammon-art-qualification.zip | 15762060458 | 11254964 | sha256:0873cc9e191e66d8750c9c737fcee0261ac1a1849b748b0188c2a069e60ef34b | libfile_5e8119513c508191b93fbb94d6aa3de2 |
| backgammon-integration-qualification.zip | 15761031303 | 5160078 | sha256:3e95b51b55dc12152d84bc8b96d2cbb2bd4637ff56b9e5b3a56393aa83a72236 | libfile_52958f4478b48191907941771ea372cf |
| backgammon-qualification-summary.zip | 15760718856 | 235 | sha256:5fbb0b34168ff027e1696260a1a800944f715812acfe18644613dc65074a45d0 | libfile_0ee85c5b03f48191ae4ab7e576a8eaf4 |
| backgammon-backend-qualification.zip | 15760541724 | 19102 | sha256:b6ae54fda85bcf2c3de8131d4bd4dd5a79e1abf372e1db02a50c960f1b5442ad | libfile_7a7b207f67988191bc0457b662023826 |
| backgammon-frontend-qualification.zip | 15760521422 | 12976094 | sha256:4c1ccdf2e1ce90fe3279e463d557e4358f637754b5336d3010a4f1b10f2e0283 | libfile_e08f4eb6dbb88191a1480dc25a480598 |
| backgammon-rules-qualification.zip | 15759582906 | 19094 | sha256:5ffc9aa6885ee46d9d4ab0a488c1deceba6bd506535130f5295159db2530469c | libfile_756de3d3a4e08191b2da86860c7e4def |
| backgammon-ai-qualification.zip | 15759109911 | 19082 | sha256:1a420b2242b6a5ed70f9b6e40d3f8ce1ffb48ad42cbd1eff629ba1cce0b18965 | libfile_7a6e09147cf881918c5646dfb127f0d1 |

## Workflow results

- Dependency qualification policy tests: success (run 47174073294)
- Bong Goggles CCC Account Multiplayer: success (run 47174073171)
- BC-3.3 Chess Computer Opponents: success (run 47174073278)
- BC-3.6 Chess History and Social Integration: success (run 47174073291)
- CK-2.1 Checkers Standard Rules Qualification: success (run 47174073715)
- BongGoggles 512 MiB Memory Qualification: success (run 47174073984)
- BC-4.4.2-B Word Salad Browser Qualification: success (run 47174073277)
- BC-4.2 Word Salad Backend Qualification: success (run 47174073383)
- BC-3.7 Chess Automated and Adversarial Qualification: success (run 47174073367)
- BC-3.5 Chess Player Interface: success (run 47174073222)
- BG Backgammon dependency qualification: success (run 47174073179)
- Bong Goggles Web Verification: success (run 47174073296)
- BC-3.4 Chess Player Interface: success (run 47174073260)
- AUTH-8/9/10/11 Wallet-Independent BongGoggles Social: success (run 47174073210)
- BC-0.5–0.10 Account Rooms, Sessions, Rules, Bots and Communications: success (run 47174073311)

## Dedicated jobs and step results

### scope-integration / classify — success (job 144495019582)
- Set up job: success
- Run actions/checkout@v4: success
- Resolve affected dependency scope: success
- Post Run actions/checkout@v4: success
- Complete job: success

### scope-frontend / classify — success (job 144495019716)
- Set up job: success
- Run actions/checkout@v4: success
- Resolve affected dependency scope: success
- Post Run actions/checkout@v4: success
- Complete job: success

### scope-backend / classify — success (job 144495019827)
- Set up job: success
- Run actions/checkout@v4: success
- Resolve affected dependency scope: success
- Post Run actions/checkout@v4: success
- Complete job: success

### scope-ai / classify — success (job 144495019911)
- Set up job: success
- Run actions/checkout@v4: success
- Resolve affected dependency scope: success
- Post Run actions/checkout@v4: success
- Complete job: success

### scope-art / classify — success (job 144495020070)
- Set up job: success
- Run actions/checkout@v4: success
- Resolve affected dependency scope: success
- Post Run actions/checkout@v4: success
- Complete job: success

### scope-rules / classify — success (job 144495020387)
- Set up job: success
- Run actions/checkout@v4: success
- Resolve affected dependency scope: success
- Post Run actions/checkout@v4: success
- Complete job: success

### frontend — success (job 144495480629)
- Set up job: success
- Run actions/checkout@v4: success
- Record dependency fingerprint: success
- Locate successful identical qualification: success
- Run actions/setup-node@v4: success
- Run npm install --no-package-lock --no-audit --no-fund: success
- Run node --test bong-goggles/web/test/backgammon-gameplay.test.js bong-goggles/web/test/backgammon-interactive.test.js bong-goggles/web/test/backgammon-foundation.test.js bong-goggles/web/test/shared-game-ui.test.js bong-goggles/web/test/classic-rooms.test.js: success
- Run npm run check: success
- Real browser foundation qualification: success
- Record executed or reused qualification: success
- Run actions/upload-artifact@v4: success
- Post Run actions/setup-node@v4: success
- Post Run actions/checkout@v4: success
- Complete job: success

### backend — success (job 144495897829)
- Set up job: success
- Run actions/checkout@v4: success
- Record dependency fingerprint: success
- Locate successful identical qualification: success
- Run actions/setup-go@v5: success
- Run go test -race -count=1 ./services/bong-goggles-account-social -run '^(TestBackgammon|TestBC05RoomSeatLimitsAndTeams)' -v: success
- Run go vet ./services/bong-goggles-account-social: success
- Record executed or reused qualification: success
- Run actions/upload-artifact@v4: success
- Post Run actions/setup-go@v5: success
- Post Run actions/checkout@v4: success
- Complete job: success

### integration — success (job 144496186403)
- Set up job: success
- Initialize containers: success
- Run actions/checkout@v4: success
- Verify SHA and record dependency fingerprint: success
- Locate successful identical qualification: success
- Run actions/setup-go@v5: success
- PostgreSQL multiplayer, restart, TCP recovery and security (race): success
- Static analysis, restricted backend build and activation: success
- Run actions/setup-node@v4: success
- Actual authenticated Chromium multiplayer (desktop, tablet, mobile): success
- Published frontend modules, historical asset ceilings and activation: success
- Record executed or reused qualification: success
- Run actions/upload-artifact@v4: success
- Post Run actions/setup-node@v4: success
- Post Run actions/setup-go@v5: success
- Post Run actions/checkout@v4: success
- Stop containers: success
- Complete job: success

### art — success (job 144496668995)
- Set up job: success
- Run actions/checkout@v4: success
- Record dependency fingerprint: success
- Locate successful identical qualification: success
- Run actions/setup-node@v4: success
- Run npm install --no-package-lock --no-audit --no-fund: success
- Run node --test test/backgammon-art-preparation.test.js test/backgammon-art-atlas.test.js test/backgammon-frontend-budget.test.js: success
- Record executed or reused qualification: success
- Run actions/upload-artifact@v4: success
- Post Run actions/setup-node@v4: success
- Post Run actions/checkout@v4: success
- Complete job: success

### ai — success (job 144497240837)
- Set up job: success
- Run actions/checkout@v4: success
- Record dependency fingerprint: success
- Locate successful identical qualification: success
- Run actions/setup-go@v5: success
- AI admission guard and future dedicated tests: success
- Record executed or reused qualification: success
- Run actions/upload-artifact@v4: success
- Post Run actions/setup-go@v5: success
- Post Run actions/checkout@v4: success
- Complete job: success

### rules — success (job 144498494931)
- Set up job: success
- Run actions/checkout@v4: success
- Record dependency fingerprint: success
- Locate successful identical qualification: success
- Run actions/setup-go@v5: success
- Run go test -race -count=1 ./services/bong-goggles-account-social -run '^TestBackgammon' -v: success
- Record executed or reused qualification: success
- Run actions/upload-artifact@v4: success
- Post Run actions/setup-go@v5: success
- Post Run actions/checkout@v4: success
- Complete job: success

### qualification-summary — success (job 144505375717)
- Set up job: success
- Run actions/download-artifact@v4: success
- Distinguish executed, reused and skipped unaffected lanes: success
- Run actions/upload-artifact@v4: success
- Complete job: success

Technical acceptance: PASS. Qualification includes PostgreSQL multiplayer, restart, TCP recovery, security/race checks, static analysis, restricted backend build and activation, authenticated Chromium desktop/tablet/mobile, published frontend modules, historical asset ceilings and activation. No production activation or budget change authorized by this certificate. Original integration archive includes six live browser screenshots. Evidence-only branch preserves the qualified PR HEAD unchanged; no redundant qualification is required for this archival record.
