# RUM-03 — JavaScript and Go gameplay engines (CLOSED)

Production rules authorities implemented in `packages/rummy/engine.mjs` and `packages/rummy/engine.go`. Both consume an exact copy of the frozen v1 profile. Trusted host APIs separate seat identity, system commands and authority time from client payloads. The private replay ledger records accepted command fingerprints, authority time and actual recycle permutations; it is excluded from public and seat projections. Complete legal gameplay action enumeration includes longer melds and multi-card layoffs. Presentation commands remain independent of gameplay authority and belong to RUM-04.

Qualification passed: dedicated 81-vector tests and 30 full-state shared scenarios, including 24 deterministic randomized matches, secure production shuffle and replay, online timeout and atomic rejection, Go race detector. No runtime integration, UI or deployment in this milestone. Previous artwork and rules receipts preserved. No public activation.

## Final qualification

[Run #52458171025](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52458171025) passed all steps at `e35d90d29a1d03279a144252ad43fd57011a38fd`: 81 frozen vectors in each engine, 30 full-state scenarios, 3,763 command comparisons with identical state, projections and receipts; 24 randomized matches, 17 recycled scenarios, 25 completed matches, secure shuffle and deterministic replay. Go race detector passed. The original eight receipt checksums passed both archival and independent repository readback. All 13 source and dependency pins independently matched the branch and integration base. [Exact-source acceptance](https://github.com/abvhiael/420-integrated-v0.1/blob/3b2945c6f93eac1ea011a8b6f9da72dfbd3c461d/qualification/rum03/FINAL.json). The temporary qualification workflow is retained as inactive evidence, not installed on main. Roadmap bookkeeping is separated from the engine PR to avoid unrelated Classics jobs. No artwork or other game qualification was repeated. Existing release findings remain unchanged.

## Formal closure

PR #1906 merged into main at `fab3b2238cce92e1c62f1926da7784f48f53e087`; all 18 integration paths independently matched, with no missing or unexpected paths or blob mismatches. GitHub reported clean mergeability and accepted the ordinary merge. No additional engine qualification or separate PR documentation run was observed. [Closure receipt](https://github.com/abvhiael/420-integrated-v0.1/blob/3b2945c6f93eac1ea011a8b6f9da72dfbd3c461d/qualification/rum03/CLOSURE.json). RUM-04 is active.
