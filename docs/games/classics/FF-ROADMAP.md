# 45s implementation roadmap

Canadian Classics, game ID 45s. Free, ad-free, wallet-free single-player first; multiplayer only after independent qualification.

| Milestone | Scope | Status |
|---|---|---|
| FF-01 | Canonical rules, presets and deterministic fixtures | Closed — [integration receipt](45s/v1/integration-receipt.json) |
| FF-02 | Artwork reconciliation, complete 52 faces, avatars, frames, four backs and four table options, UI registry | Closed — [integration receipt](../../../qualification/ff02/integration-receipt.json) |
| FF-03 | Deterministic deck, seating, game state, tricks, score, replay and invariants | Closed — [integration receipt](../../../qualification/ff03/integration-receipt.json) |
| FF-04 | Effective suits, rank, robbing, reneging, legal actions and scoring scenarios | Active — scenario qualification and rules refinement |
| FF-05 | Three bot difficulties, public-information-only inference | Open |
| FF-06 | Single-player setup, avatar/frame/back/table choice, gameplay, rules, 500 ms bot pace, 1000 ms trick retention, return navigation | Open |
| FF-07 | Save/recover, JSON parity, Go runtime, single-player qualification | Open |
| FF-08 | Authoritative multiplayer, rooms, hidden state, transactional persistence, reconnect | Open |
| FF-09 | Multiplayer UI, invitations, social, stats and achievements | Open |
| FF-10 | Responsive, accessibility, affected regression and endurance | Open |
| FF-11 | Integration, Cloudflare publication, live assets/gameplay, evidence and closure | Open |

Only affected qualification. Preserve passing evidence. No production availability claim before live verification. FF-02 must correct missing threes and pip counts; artwork is not a deck authority. Single-player publication requires applicable responsive and live checks before enablement, independent of later multiplayer.

FF-02 preliminary inventory: [pinned repository evidence](https://github.com/abvhiael/420-integrated-v0.1/blob/bff9aa04284d19599e14c800b64014182bfa9e51/qualification/ff02/preliminary-artwork-inventory.json). 398 PNG files; 48/52 card fronts present at preliminary inventory. Superseded by final qualification: 52/52 faces, 453 approved runtime assets, 88 corrective assets, zero quarantined, 18/18 original masters, 502/502 inventory path/size/blob matches, successful focused tests and publication build, Chromium desktop/tablet/mobile plus Firefox and WebKit. [PR #1928](https://github.com/abvhiael/420-integrated-v0.1/pull/1928) merged and independently verified. Gameplay remains locked pending implementation and later qualification.

FF-03 closure: [PR #1930](https://github.com/abvhiael/420-integrated-v0.1/pull/1930) merged; exact-source Node 22 qualification passed three test groups, 456 complete games, 75,239 commands, 403,933 checks, 38 seeded vectors and seven explicit replay traces. Original qualification evidence recovered byte-identically after the workflow's archival-only sparse-checkout failure. The standalone engine and frozen FF-01 profile/fixtures were independently matched to the merged tree. No gameplay activation; independent Go runtime parity remains FF-07.
