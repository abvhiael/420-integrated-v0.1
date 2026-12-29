# DT-R01 acceptance register

Baseline `aba59602b870803858769718884b5fa8c9713a80`. Status: PARTIAL; no runtime or live qualification claimed.

| Requirement | Evidence | Status |
|---|---|---|
| Pin main | exact Git commit and app tree in baseline inventory | VERIFIED |
| Historical records | 12 Git blob identities, original run IDs | RECORDS VERIFIED; RAW ARTIFACTS BLOCKED (404) |
| Historical merge | PR #553 merged; qualified SHA ancestor of merge; merge ancestor of baseline | VERIFIED |
| File inventory | complete nontruncated app Git tree | VERIFIED |
| Function/import/reverse inventory | executable AST generator under scripts/doobtube | PASS: run 52458771126; Go semantic review supplement pending |
| Orphan/redundancy/reachability | 15 no-incoming modules classified; incomplete wiring distinguished from dead code; dynamic reachability not proved | STATIC REVIEW COMPLETE; runtime proof deferred |
| Catalogue reconciliation | Decision 1, owner-authorized Decision 2, canonical Media consumer registry, 420ID account-only catalogue | VERIFIED |
| Findings and roadmap | companion registers | RECORDED |
| CI | path filters and Level 2 scheduling validated on exact candidate; self-trigger guard still pending integration | PARTIAL |
| Cloudflare | three independently verified failed check receipts, one skipped, separate register | VERIFIED HISTORICAL; current status unknown |

No repository-wide test or deployment was requested for this inventory milestone. Preserve historical success claims as historical, not current results.

Archive: `qualification/doobtube-dt-r01/`, commit `1693631f6761248a7542bafe3791cc60352218dd`; archive run 52459269410. Original ZIP and extracted file blob hashes independently match. No raw historical run artifacts were recovered.
