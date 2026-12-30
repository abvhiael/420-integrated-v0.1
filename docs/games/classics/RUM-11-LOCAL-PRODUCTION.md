# RUM-11 — Local production activation

**Status: CLOSED — owner acceptance and verified source integration; residual production verification finding RUM-11-F01 OPEN.**

## Acceptance register

| Requirement | Disposition |
| --- | --- |
| Owner-authorized original artwork | PASS — 203 approved runtime assets unchanged; original court cards and jokers retained |
| Wallet-free local publication and catalogue | PASS on original deployment; owner reports gameplay working nicely |
| Continuous human hand through AI, save/resume and hotseat privacy | PASS — 12/12 model tests, local-browser and AI-browser checks |
| Exact production overlay | PASS — two modules and local manifest only, 2,454 other package files unchanged; artifact 18210197559 |
| Original live canonical and immutable readback | PASS — 226 files, 452 endpoint checks |
| Final overlay production identity and three automated live matches | OPEN — run 52678306934 stopped at an unbound shell variable before deployment, later steps skipped; do not represent as passed |
| Owner acceptance | ACCEPTED — owner confirmed gameplay working nicely and directed merge, formal closure and advancement |
| Source integration and permanent evidence | PASS — 22/22 pinned paths, temporary workflow and request removed, clean PR merge, independently verified receipt |
| Authenticated multiplayer and production DB | DEFERRED; no activation or migrations authorized |

## Qualification and integration

- [Initial production qualification](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52668388485): original production build and deploy succeeded; subsequent PNG byte-readback mismatch was corrected by the [live readback run](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52675494932), which passed all 226 affected files. Three matches reached completion and history, but the final lock-page assertion failed because Cloudflare injected its analytics script. The assertion was corrected, not waived as a test pass.
- [Continuous-hand qualification](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52676964841): all 12 affected model tests and local/browser AI checks passed. [Permanent evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/b84b866089688f49634882beb37b36d08240d83e/qualification/fff7f75856893df3d871716d78ffd5dc42cab0b7/rum11).
- [Reconciled release attempt](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52678306934): retained original package and passing tests, verified byte-identical overlay and artwork, verified preflight; final deploy did not run due to unbound shell variable. Archived artifact 18210197559 digest `e97a1974ab52f127f00ab3c79a1a332993cf7bae5d0f7e85a8e54f38cf9a8f49`. [Evidence archive](https://github.com/abvhiael/420-integrated-v0.1/tree/8e1ff55d35a9ca08fc68b53118c01ad62c93bbc6/qualification/a776633325c0081792bb3263a0621f7125f42421/rum11).
- [PR #1916](https://github.com/abvhiael/420-integrated-v0.1/pull/1916) merged at `11ec242913711e1c78ee7d7fe753947b7abdbcc1`. Tree `259b8c648b38529e257d12ca3dffdd85ff4ddd55`; 22/22 exact source matches. [Independent integration receipt](https://github.com/abvhiael/420-integrated-v0.1/tree/4c9477a1bf038dbc44fa7c33816b87359547881f/qualification/a776633325c0081792bb3263a0621f7125f42421/rum11/integration), SHA-256 `5fa7200a309b40b80c77dfa713fe7580bb7087d1256d4eaaf6bb2d3ea2ff3a8b`. Zero cleanup push, PR or merge push Actions runs; five Workers builds skipped.

## Remaining finding RUM-11-F01

Owner's acceptance closes the local implementation milestone, not the missing automated evidence. The final overlay deployment command failed before upload, and current public HTTP retrieval was unavailable during closeout. Do not claim exact canonical final overlay is independently confirmed, or the three final automated browser matches passed. Verify current canonical deployment/source and the qualified overlay; only publish if necessary and authorized, preserving current configuration and unrelated deployments. Run only outstanding live verification, archive the result, and reconcile before RUM-12 production activation. No redundant local model/browser reruns. RUM-01-F01 and inherited documentation warnings remain separate. The historical artwork release prerequisite was superseded by owner authorization, not independent legal certification.

**Formal disposition:** RUM-11 closed on owner acceptance and exact-source integration; RUM-11-F01 tracked separately. RUM-12 entry/reconciliation active; production multiplayer deferred.

**RUM-UX01 reconciliation:** canonical overlay delivery and actual card/navigation browser evidence are verified by [RUM-UX01](RUM-UX01-CARD-FRONTS.md) (560/560 HTTP checks; all 54 card faces on all three viewports). RUM-11-F01 is narrowed to the separate outstanding final complete-match automated qualification, not rerun in this UX correction. Owner acceptance remains recorded; production multiplayer remains deferred.

**Current owner disposition — 2026-12-30: DEFERRED TO TESTNET.** All remaining RUM-12 and RUM-11-F01 scope is transferred to [BG-TN-RUM-12](../../BONG-GOGGLES-TESTNET-ROADMAP.md#bg-tn-rum-12--rummy-deferred-release-and-programme-closeout). Supersedes earlier ACTIVE, blocked-entry and New Year scheduling language. Preserve the staged branch at `a37ddeb0fd8f56d1d07ca8f24c9f83e613567475` and all retained evidence; [final lock-only run](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52687694361) failed exact response identity and was independently archived ([evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/bd147b7b1169843f4491cf0da1567d57814d1ba1/qualification/a37ddeb0fd8f56d1d07ca8f24c9f83e613567475/rum12-lock)). No further Rummy qualification, integration, migrations or release activation in the current cycle. Local Rummy remains released, RUM-11 and RUM-UX01 remain closed in their accepted scopes; RUM-11-F01 and final RUM-12/programme closure remain deferred, not passed. Production release remains separately gated.
