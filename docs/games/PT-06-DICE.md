# PT-06 — Physical dice animation

**Status: QUALIFIED AND CLOSED, effective on merge into main (2026-12-25).**

## Scope and implementation

Wallet-free isolated tabletop preview only. Potopoly remains planned; no live game, wallet, monetary transfers, multiplayer, chat or production activation. The existing PT-03–05 authoritative rules and ledger are unchanged. The preview commits a fair local dice result through the canonical rules engine before rendering; the animation is presentation-only and cannot choose the result. Seeded independent starts and trajectories, projected quaternion cube geometry, correct opposite faces/pip counts, tabletop contact, conservative collision bounds and separation, controlled 204-step settling, dynamic shadows, optional sound and reduced-motion support. The collision solver uses a conservative circular approximation, not a general-purpose 3D rigid-body engine.

## Acceptance register

| Requirement | Evidence | Result |
|---|---|---|
| PT-06.1 Geometry and face textures | Correct face/pip mapping and quaternion orientation | PASS |
| PT-06.2 Randomized starts and independent paths | 3,600 unique seeded starts across all 36 ordered face pairs | PASS |
| PT-06.3 Collision, boundaries and finite settling | 738,000 evaluated frames; 28,849 impact events; zero overlap, escape or unsettled outcomes | PASS |
| PT-06.4 Authoritative result synchronization | Zero face mismatches; invalid snapshots rejected, presenter lifecycle qualified | PASS |
| PT-06.5 Visual presentation and control separation | Desktop/tablet/mobile/reduced-motion browser runs, no control overlap or browser errors | PASS |
| PT-06.6 Sound and reduced motion | Opt-in sound toggle and reduced-motion settlement exercised | PASS |
| PT-06.7 Security and publication contract | Both route aliases; actual source publication header and HTML meta CSP enforced together; both local JSON imports succeed; external connection denied | PASS |
| PT-06.8 Retained qualification and archive integrity | Three run archives and exact source manifests independently verified; no trajectory rerun | PASS |

## Exact qualification and evidence

- Original source `8b23da41434087c2d4a40c3e8afaa1ba06a5762d`, [run 51891962303](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51891962303): four passing test groups, 3,600 trajectories, 738,000 frames, 28,849 impacts. Browser initialization failed; original evidence preserved.
- First correction `d9789e6946f3d20a9141aa1fb8d5560e7f5e7bd0`, [run 51892584594](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51892584594): readiness diagnostics identified HTML CSP blocking canonical same-origin JSON imports; preserved failure archive.
- Qualified source `e72360792f4767d09eb1f8e97a078e00841c59dc`, [run 51893755426](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51893755426): all dedicated qualification and archive jobs passed. Four viewport configurations (1440×900, 768×1024, 390×844, 320×640 reduced motion), five roll exercises each; zero browser errors and control overlap. Both route aliases tested with the actual configured publication header reproduced by the local fixture; no live production publication asserted.
- HTML CSP changed only from `connect-src 'none'` to `connect-src 'self'`; global publication headers unchanged. Both same-origin rule/card JSON imports succeed, and external fetch is denied under the combined policies.
- Permanent repository evidence: [original](../../qualification/pt06/run-51891962303/), [first correction](../../qualification/pt06/run-51892584594/), [successful correction](../../qualification/pt06/run-51893755426/). Independent recalculation: 7+6+7=20 archive checksums; 10+10+12=32 source checksums, all matched. See [integration reconciliation](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/pt06/INTEGRATION.json).
- Qualified runtime and publication dependencies unchanged through final archive commit `27cf64f63f017d82b3c1144f6c8544e49b37c799`; comparison with main `216901efe73ee2e1df65fb29bc4bd670b43cbd45` showed 238 intervening changed files, no overlap with the 32 PT-06 changed files or qualified Potopoly/publication dependencies.
- General web verification run [51891962288](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51891962288) was unnecessarily triggered on the original implementation push: 1,129 pass, 10 fail in broader account/catalogue/configuration/shared-route checks. Not represented as passing or fixed; separate reconciliation outside PT-06 dedicated qualification. Dedicated branch push exclusion verified by corrective runs. Evidence and integration commits use skip-CI and CF-Pages-Skip; no unrelated suite rerun or production deployment.

PT-07 and subsequent work remain outside this acceptance scope.
