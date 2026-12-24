# SP-3.7 — Hand completion and scoring explanation

Status: QUALIFIED and CLOSED — integrated into main, 2026-12-23 (Saskatchewan local date).

Canonical CompleteHand/completeHand invokes existing validated atomic SettleHand/settleHand and returns the new ledger plus a copied completed-hand review in the same result. No review is returned for partial or fabricated history or stale settlement ordinals. Both engines preserve the original four hands in deal order and all thirteen resolved tricks in chronological order, including seat, card, leader and winner. The public review contains the per-team breakdown, prior/new scores and bag balances, confirmed individual bids, individual trick counts and Nil outcomes. The trusted caller retains the committed ledger and publishes only the completed review. The UI additionally checks the full legal replay and settlement arithmetic before rendering; this check is not a substitute for authenticated server authority.

The tabletop settlement adapter updates the score display, removes legal bid/play actions, clears all remaining cards and automatically opens the hand-complete modal. Both partnerships are explained: bid, total and contract-eligible tricks, contract points, ordinary overtricks, individual Nil results, failed-Nil bag points, previous bags, penalty, hand score, previous/new match score and remaining bags. Two further tabs review all thirteen tricks (winning card/seat identified) and all four original thirteen-card hands. Closing and reopening is supported; repeated projections do not reopen a dismissed modal. Last settled review remains available in the same match while the next hand is active; match/room identity changes, ordinal reset and disposal clear it. Active projections cannot disclose a current unfinished hand. All player text is escaped and card images come from registered artwork.

The existing non-live tabletop preview now uses two actual deterministic legal hands to demonstrate scoring and a bag penalty, without authorizing live commands. The real completion adapter is exercised on a legal final-card command with the actual JS engine, not a mocked scoring response. Go and JS verify twelve complete shared Nil/ordinary hand transcripts, both scores, all 52 original cards, all 13 resolved tricks, prior scores, forged/partial/stale rejection and copy isolation. Chromium checks automatic opening, dynamic score rows, review navigation, 52 card images, close/reopen, repeated updates, next hand review and new-match clearing at desktop/tablet/mobile widths; separate published preview path. Previously qualified ordinary/Nil rules unchanged. The game remains a preview on the public route; full local gameplay, match lifecycle, authenticated persistence and deployment are separate milestones. The future match controller must call CompleteHand once on the active trusted hand and commit ledger/review atomically.

Dedicated publication cap 8 KiB settlement JS; existing 32 KiB tabletop JS and 20 KiB CSS caps unchanged. No artwork changes.

## Final acceptance register

| Criterion | Result |
|---|---|
| Atomic completed-hand ledger and copied review in JS and Go | PASS — twelve shared full-hand transcripts per engine |
| All four original hands, 52 cards and thirteen chronological tricks | PASS |
| Reject partial, forged and stale settlement; review copy isolation | PASS |
| Automatic hand-completion modal, score breakdown, review tabs, reopen and same-match retention | PASS — four Chromium viewports |
| Clear review on room/match changes and deterministic preview reset | PASS — final corrective run |
| Card-image loading and decoding | PASS — all 52 images in each review |
| Published settlement, tabletop and CSS identity | PASS — source and dist SHA-256 equality |
| Static web, initial build, publication/accessibility and secret scan | PASS — original run; skipped checks not represented as new passes |
| Original and both corrective artifacts retained; independent integrity and repository readback | PASS — 46 manifest entries |

## Qualification and permanent evidence

Original source `ae49fb37c502257fb9b358125d97cad77ebf0ce9`, [run #51472249044](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51472249044), job 159064079114: JS 12/12, Go 3/3, static/build/publication/accessibility/security and four Chromium viewports passed; overall run failed on deterministic preview reset. Artifact 17722890274, 4,819,456 bytes, SHA-256 `6a5259d9ac85eea726f40735e83edbbc1dfb89158490cc78735ac86bcdb52b37`.

First corrective source `7a1de51c3232d52e7afb4e00c72eb1ebfd68d85a`, [run #51474730509](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51474730509), job 159072446221: preview hand-complete to bidding transition clears stale review without changing real match retention. Browser failed on image readiness before reaching preview reset; JS/Go not repeated. Artifact 17723167775, 1,599,650 bytes, SHA-256 `a47b518443758eff4443015aecee0b9dfd94f0419772c92c7d84f60c948d9c1e`.

Final corrective source `5bee6e770ab1ab65e2af6b18d71505eea5771f0a`, [run #51478330396](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51478330396), job 159084448532: SUCCESS. Browser fixture waits for 52 loaded/decoded images with positive dimensions; no engine or application change in this retry. Chromium 141.0.7390.37 passed all five scenarios: 1440×900, 768×1024, 390×844, 320×640 and published deterministic preview/reset. Published source/dist identity passed. Artifact 17724346351, 3,100,103 bytes, SHA-256 `4f1c432f0d9abf16efacbede21c06d3fad6b7b28275dad4bf3c3d442a02ed1bd`. Original engine evidence retained; no redundant engine qualification.

Original archive commit `37e41fa14b1adfa99dc575deea760258e03e5af0`; first corrective failure archive `70860f33ee5c4926fa8301c609d23df98fab4623`; final archive `5becf668f208f94a94c08b42a6ac16ee0d054baf`. [Archival run #51478552342](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51478552342), job 159085180437, SUCCESS; first corrective failure extraction and readback PASS (28 files), final extraction and independent Git blob readback PASS (46 files). All three original ZIPs, logs, run/job/artifact metadata, extracted members, reports and source digests retained under [qualification/sp3.7](../../../qualification/sp3.7/). Historical failures retained without representing them as passes.

Integration: main first parent `2782e016690011a60641c4e223c79189beaaf763`, archive second parent `5becf668f208f94a94c08b42a6ac16ee0d054baf`. 22 intervening main commits (72 changed paths) compared against the common base; no overlapping SP-3.7 implementation/evidence paths. Preserve all intervening work. Administrative reconciliation changes only this register and the two canonical roadmaps; original qualified register digest remains available at the exact qualification source. Non-force direct integration with administrative CI skip; branch reports no required status checks. No claim of production activation. Match-winning enforcement, match controller, authenticated authority/persistence, AI, full gameplay and deployment remain gated.
