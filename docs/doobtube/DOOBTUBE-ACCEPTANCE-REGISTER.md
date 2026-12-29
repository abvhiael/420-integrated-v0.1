# DT-R01 acceptance register

Baseline `aba59602b870803858769718884b5fa8c9713a80`. Status: PARTIAL; no runtime or live qualification claimed.

| Requirement | Evidence | Status |
|---|---|---|
| Pin main | exact Git commit and app tree in baseline inventory | VERIFIED |
| Historical records | 12 Git blob identities, original run IDs | RECORDS VERIFIED; RAW ARTIFACTS BLOCKED (404) |
| Historical merge | PR #553 merged; qualified SHA ancestor of merge; merge ancestor of baseline | VERIFIED |
| File inventory | complete nontruncated app Git tree | VERIFIED |
| Function/import/reverse inventory | executable AST generator under scripts/doobtube | EXECUTION PENDING |
| Orphan/redundancy/reachability | candidate classification, no removal without proof | PARTIAL |
| Catalogue reconciliation | Genesis applications/consumer services, 420ID catalogue | VERIFIED FOR INSPECTED CATALOGUES |
| Findings and roadmap | companion registers | RECORDED |
| CI | proposed scope filters, historical verifier updated | QUALIFICATION PENDING |
| Cloudflare | COMP-R09 historical check failure; no live Cloudflare access | RECORDED; current status unknown |

No repository-wide test or deployment was requested for this inventory milestone. Preserve historical success claims as historical, not current results.
