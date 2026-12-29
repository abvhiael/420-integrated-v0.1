# DT-R01 acceptance register

Baseline `aba59602b870803858769718884b5fa8c9713a80`. Status: static baseline qualified and archived; historical raw artifact recovery blocked; PR integration outstanding. No runtime or live qualification claimed.

| Requirement | Evidence | Status |
|---|---|---|
| Pin main | exact Git commit and app tree in baseline inventory | VERIFIED |
| Historical records | 12 Git blob identities, original run IDs | RECORDS VERIFIED; RAW ARTIFACTS BLOCKED (404) |
| Historical merge | PR #553 merged; qualified SHA ancestor of merge; merge ancestor of baseline | VERIFIED |
| File inventory | complete nontruncated app Git tree | VERIFIED |
| Function/import/reverse inventory | executable AST generator under scripts/doobtube | PASS: runs 52458771126 and 52460183906; 31 Go references plus Media API parsed; 148 AST references and 18 upstream routes |
| Orphan/redundancy/reachability | 15 no-incoming modules classified; incomplete wiring distinguished from dead code; dynamic reachability not proved | STATIC REVIEW COMPLETE; runtime proof deferred |
| Catalogue reconciliation | Decision 1, owner-authorized Decision 2, canonical Media consumer registry, 420ID account-only catalogue | VERIFIED |
| Findings and roadmap | companion registers | RECORDED |
| CI | path filters and Level 2 scheduling validated on exact candidate; shared Resource workflow self-change still matches PR trigger, no PR opened | PASS STATIC; PR INTEGRATION OPEN |
| Cloudflare | three independently verified failed check receipts, one skipped, separate register | VERIFIED HISTORICAL; current status unknown |

No repository-wide test or deployment was requested for this inventory milestone. Preserve historical success claims as historical, not current results.

Archive: `qualification/doobtube-dt-r01/`, commit `1693631f6761248a7542bafe3791cc60352218dd`; archive run 52459269410. Original ZIP and extracted file blob hashes independently match. No raw historical run artifacts were recovered.

Supplement: run 52460183906 passed on `86e27930eb640c857bc9b9291b59cfdd55d48533`; evidence commit `03a8e523cff7dfd254b9558ba30c3374441d7fb1`. All original archive checksum entries verified, including restored job.log. Go evidence digest 5217ceac5045929ceecfa2445697893ff68bba0ba097f91b83e69ac4d13c9655. No runtime suite was dispatched. No merge requested or performed. Scope preflight must account for the shared Resource workflows' own PR trigger before opening a PR; the branch is preserved without that trigger. Historical raw artifacts remain explicitly unavailable, not passed anew.
