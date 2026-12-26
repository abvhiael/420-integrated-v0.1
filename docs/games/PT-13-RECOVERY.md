# PT-13 — Potopoly durable persistence and recovery

**QUALIFIED AND CLOSED — effective upon verified integration into main, 2026-12-26. Restricted acceptance only.**

| Requirement | Corrective result |
|---|---|
| Exact committed state and financial receipts | PASS: 193 committed revisions, five observed canonical phases |
| Atomic settlement and idempotent replay | PASS: injected SQL failure, connection termination, duplicate request and subject checks |
| Snapshot recovery and bounds | PASS: digest, decompression bounds, corrupted mutable document, current-revision discovery and historic rematch state |
| Worker recovery | PASS: restored human deadline and worker-driven completion |
| Authenticated browser recovery | PASS: refresh, lost response, disconnect and device switch; balances 1450/1550, revision 7, zero browser errors or external requests |

Corrective source `3a5a3585562c9b5bb7a508f47fba575ce536cecf`, [run 52008553391](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52008553391), [permanent evidence](../../qualification/pt13/run-52008553391/). Original failed run [52004509208](../../qualification/pt13/run-52004509208/) retained. All 14 archived SHA-256 entries independently recalculated and matched from repository reads at `233dc03f641386458ee67a5c3535df904d62a34c`.

## Integration

Baseline `d70dc2572b464c86347cb223c8ba4525aa399a4e`. Concurrent CA-05 introduced migration 028; retain that exact file and register Potopoly's byte-identical SQL as migration 029 after it. Preserve existing main changes, original qualification archives and qualified gameplay and browser sources. Combined service compilation and PostgreSQL migration boundary qualification passed; migration registry applies Canasta 028 and Potopoly 029 in order, including repeated migration application. All ten required tables were present. No gameplay or browser tests were rerun after the corrective pass. Production activation, live Neon migration and live publication are not authorized.

## Final qualification and evidence

[Integration run 52009992197](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52009992197), qualified source `25774c23163a634b6c9eeda7a08fd9cc8b6b79bf`, permanent archive `1b5e9e06826ed2c70686997e578469262679ca9b`, [evidence](../../qualification/pt13/run-52009992197/). Exact-source scope: 34 changed paths and 26 retained blob pins. Combined service build and TestPT13CombinedMigration passed. Original, corrective and combined evidence archives independently verified: 6 + 8 + 10 = 24 SHA-256 members. Final integration receipt artifact 17936725214, SHA-256 cdd40f402098154cfd529a472b269818a599011445ff082b8ce20d7644bde8d4. The original failed run remains retained; corrective and integration runs passed. Administrative closeout preserves every qualified runtime and migration blob; established evidence-only CI convention ([skip ci], [CF-Pages-Skip]) prevents redundant and unrelated checks. Main has no required branch checks; no repository protections changed. Closure applies only upon verified integration into main. PT-14 remains outside this qualification. No production activation, live migration or deployment asserted.
