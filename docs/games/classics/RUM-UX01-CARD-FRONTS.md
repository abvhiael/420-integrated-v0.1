# RUM-UX01 — Card fronts and return navigation

**Status: CLOSED — live production delivery, browser qualification, archival and integration verified.**

## Findings and disposition

The initial live diagnostics returned HTML instead of PNG images for all 54 front URLs on both origins. The first corrective publication (run 52680405391) preserved all approved artwork and qualified the image retry, readable fallback and navigation in local desktop/tablet/mobile browsers, but immediate live verification found 56 PNG discrepancies (20 card faces) and a stale classics-ui.js. These were delivery discrepancies, not missing or defective source artwork. The new workflow recovered the exact 2,457-file qualified package and preserved the existing 203 runtime artwork assets, then checked both immutable and canonical origins independently. Every affected file and actual versioned card URL matched. The conditional upload-cache bypass was not necessary and was skipped; the cause of the transient delivery inconsistency within Cloudflare was not independently established. No global purge or unrelated rebuild was performed.

| Acceptance | Result |
| --- | --- |
| Previously failing PNG files | 56/56 recovered |
| classics-ui.js | Exact live identity verified |
| Full affected inventory | 226/226 files; 560/560 exact HTTP checks |
| Live desktop, tablet, mobile card fronts | 54/54 each; no browser errors |
| Return to Games | Actual navigation and saved-game return passed in all three viewports |
| Continuous player hand | Passed |
| Approved artwork | Unchanged, 203 assets |
| Permanent archive | Independent readback passed |
| Merge | PR #1917, 3/3 exact source matches; temporary execution files removed |

## Evidence

- [Original qualification and delivery discrepancy](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52680405391).
- [Corrective qualification run 52682990988](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52682990988) — SUCCESS. [Permanent archive](https://github.com/abvhiael/420-integrated-v0.1/tree/19c8aff7155bf509ee302ca6b965e7e76c572d95/qualification/1907d3ac83a821c637f5e1d7796f8ed09fb024b2/rum-ux01).
- Canonical deployment `6c635c36-0925-40fb-b803-e6d1e29cc270`, published source `574e44015b50eba9cd6ec348c5aed1a1f42ceacd`; immutable deployment and public domain verified. No redeployment was necessary in corrective run.
- [PR #1917](https://github.com/abvhiael/420-integrated-v0.1/pull/1917), merge `5e6d4fc28fba4008d964c80dad68b4f7adb2b2a7`, [independent merge receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/d4ee305e464027c50c7225af1408921fd1a6ff99/qualification/1907d3ac83a821c637f5e1d7796f8ed09fb024b2/rum-ux01/integration/MERGE-RECEIPT.json). No PR or merge push Actions runs; 1,144 workflow definitions examined, zero applicable pull_request_target triggers.

## Scope boundary

RUM-11-F01 canonical overlay source and live artwork/navigation evidence are reconciled. This targeted UX qualification does not rerun final full completed-match qualification, which remains separately recorded under RUM-11-F01. No multiplayer activation, database change or unrelated testing. RUM-12 deferral unchanged.
