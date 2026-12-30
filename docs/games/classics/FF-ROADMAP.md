# 45s implementation roadmap

Canadian Classics, game ID 45s. Free, ad-free, wallet-free single-player first; multiplayer only after independent qualification.

| Milestone | Scope | Status |
|---|---|---|
| FF-01 | Canonical rules, presets and deterministic fixtures | Closed — [integration receipt](45s/v1/integration-receipt.json) |
| FF-02 | Artwork reconciliation, complete 52 faces, avatars, frames, four backs and four table options, UI registry | Closed — [integration receipt](../../../qualification/ff02/integration-receipt.json) |
| FF-03 | Deterministic deck, seating, game state, tricks, score, replay and invariants | Closed — [integration receipt](../../../qualification/ff03/integration-receipt.json) |
| FF-04 | Effective suits, rank, robbing, reneging, legal actions and scoring scenarios | Closed — [integration receipt](../../../qualification/ff04/integration-receipt.json) |
| FF-05 | Three bot difficulties, public-information-only inference | Closed — [integration receipt](../../../qualification/ff05/integration-receipt.json) |
| FF-06 | Single-player setup, avatar/frame/back/table choice, gameplay, rules, 500 ms bot pace, 1000 ms trick retention, return navigation | Closed — [integration receipt](../../../qualification/ff06/integration-receipt.json) |
| FF-07 | Save/recover, JSON parity, Go runtime, single-player qualification | Closed — [integration receipt](../../../qualification/ff07/integration-receipt.json) |
| FF-08 | Authoritative multiplayer, rooms, hidden state, transactional persistence, reconnect | Open |
| FF-09 | Multiplayer UI, invitations, social, stats and achievements | Open |
| FF-10 | Responsive, accessibility, affected regression and endurance | Open |
| FF-11 | Integration, Cloudflare publication, live assets/gameplay, evidence and closure | Open |

Only affected qualification. Preserve passing evidence. No production availability claim before live verification. FF-02 must correct missing threes and pip counts; artwork is not a deck authority. Single-player publication requires applicable responsive and live checks before enablement, independent of later multiplayer.

FF-02 preliminary inventory: [pinned repository evidence](https://github.com/abvhiael/420-integrated-v0.1/blob/bff9aa04284d19599e14c800b64014182bfa9e51/qualification/ff02/preliminary-artwork-inventory.json). 398 PNG files; 48/52 card fronts present at preliminary inventory. Superseded by final qualification: 52/52 faces, 453 approved runtime assets, 88 corrective assets, zero quarantined, 18/18 original masters, 502/502 inventory path/size/blob matches, successful focused tests and publication build, Chromium desktop/tablet/mobile plus Firefox and WebKit. [PR #1928](https://github.com/abvhiael/420-integrated-v0.1/pull/1928) merged and independently verified. Gameplay remains locked pending implementation and later qualification.

FF-03 closure: [PR #1930](https://github.com/abvhiael/420-integrated-v0.1/pull/1930) merged; exact-source Node 22 qualification passed three test groups, 456 complete games, 75,239 commands, 403,933 checks, 38 seeded vectors and seven explicit replay traces. Original qualification evidence recovered byte-identically after the workflow's archival-only sparse-checkout failure. The standalone engine and frozen FF-01 profile/fixtures were independently matched to the merged tree. No gameplay activation; independent Go runtime parity remains FF-07.

FF-04 closure: [PR #1933](https://github.com/abvhiael/420-integrated-v0.1/pull/1933) merged; exact-source Node, standalone Go rules kernel and Chromium ES-module qualification passed with 1,256,924 matching matrix cases, 84 robbing classes, 280 exchanges, 272 house-rule configurations and 3,795 illegal-action rejection checks. The original qualification ZIP and all seven checksummed files are permanently retained; missing Go log restored and independently verified without rerunning tests. FF-03 engine source unchanged. Full Go state authority and persistence remain FF-07. Gameplay remains locked pending later milestones.

FF-05 closure: [PR #1934](https://github.com/abvhiael/420-integrated-v0.1/pull/1934) merged; exact-source Node qualification passed 96 full matches, 10,215 bot turns, 1,614 concealed-state isolation checks and 129,147 inference consistency checks. The three deterministic bot policies and reusable trick-taking utilities are integrated. Original evidence ZIP and four internal checksums independently verified. FF-03/04 source unchanged. Expert is differentiated by public-information inference and outcome modelling, not a demonstrated statistically superior win rate. FF-06 is active; gameplay remains unpublished pending later milestones.

FF-06 closure: [PR #1935](https://github.com/abvhiael/420-integrated-v0.1/pull/1935) merged. Exact-source qualification passed seven controller matches and four browser configurations, including complete matches and rematches in Chromium desktop/mobile and scoped Firefox/WebKit gameplay. Restricted candidate published 453 approved artwork assets and 464 files; no browser errors or failed requests. All 17 archive checksums and all 18 retained evidence blobs independently matched the original ZIP. No public route or catalogue activation; FF-07 persistence and Go state-runtime parity are now active.

FF-07 closure: [PR #1936](https://github.com/abvhiael/420-integrated-v0.1/pull/1936) merged and independently verified. Original Node and Go qualification retained: 38 deterministic matches, 7,161 commands, 178 restore checkpoints, 192 dealer rotations, and 82 interruption checks. Browser-only corrective qualification passed Chromium desktop/mobile, Firefox and WebKit; all 16 internal checksums and 17 extracted evidence blobs matched. No public activation.

### Release Checkpoint A — wallet-free single-player

**Eligible for separate production release qualification.** FF-01 through FF-07 are formally closed; the restricted candidate includes artwork, rules, bots, playable tabletop, persistent local saves and cross-runtime parity. The separate single-player release requires applicable responsive/publication/live checks, but does not depend on FF-08 multiplayer infrastructure or database provisioning. The catalogue and public activation remain locked until that release is qualified and authorized. Multiplayer stays unavailable pending its own gates. See [checkpoint record](../../../qualification/ff07/release-checkpoint-a.json).
