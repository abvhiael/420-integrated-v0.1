# HZ-R01 — canonical inventory and audit reconciliation

**Static inventory qualification PASS; closure effective upon integration of this reconciliation into main.** No testnet or production readiness is inferred.

Baseline: `a071c4a301e40c8a0506c4b7e7d4d675aa18c842` (tree `15cdfa11a5b3cf8ee7e06a5299b11b24e0151c68`). Qualified implementation candidate: `d8959f29decf89a79247f170c4f04c85e489a406`. The original passing run [52170240936](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52170240936) is retained at the [immutable evidence commit](https://github.com/abvhiael/420-integrated-v0.1/tree/26f91596e49ad3057085c8793f6deaec367982a7/qualification/d8959f29decf89a79247f170c4f04c85e489a406). The downloaded ZIP matched GitHub's SHA-256; ten internal checksums and all 18 archived files were independently verified.

## Reconciled inventory

- 234 owned files plus two shared files; 236 exact baseline blob identities; 161 owned literal edges, zero unresolved relative imports.
- Full checkout: 25,889 tracked blobs and 11,700 candidate sources. Forward literal closure 236; reverse literal closure 1,049 including shared consumers. Of the reverse expansion, 815 consumers beyond owned roots arise through shared infrastructure; this is not an app-to-app dependency or authority relationship.
- 69 external import occurrences: 57 owned (Node built-ins and declared pg); 12 from unrelated shared reverse consumers (Forge and LayerZero packages). No independent requirement to rerun those unrelated suites.
- 1,670 candidate reference lines in 236 files; 178 inventoried, 58 outside inventory. The findings register pins all 58 additional reference paths and classifies historical/documentation, CI, catalogue, navigation, 420ID fixture and network-symbol matches.
- All 13 canonical dependency service IDs match the Solidity identifier definitions; 12 logical interfaces match the canonical logical names/operations. Actual authority-bearing adapter, ABI, API/schema, dynamic service and deployment compatibility is not established by lexical/static discovery and remains explicitly assigned to the respective HZ-R02–R17 milestones.

## Canonical roadmap reconciliation

The acceptance register is authoritative for the new pre-testnet remediation sequence HZ-R01–HZ-R18; the findings register identifies responsible milestones for all recorded findings. HZ-GCA numbering remains unchanged in `docs/420HZ-GENERATE-COMMUNITY-AWARDS-ROADMAP.md`; `docs/audit/420HZ-TESTNET-DEFERRED-INTEGRATION-ROADMAP.md` retains HZ-GCA-18 and HZ-TN-01–12 as live gates, HZ-GCA-19 remains deferred. HZ-AUDIT-7 is legacy web activation wording, not a separate completed qualification. The Genesis Decision 2 catalogue inclusion is release-gated. No current live, deployed or production eligibility is inferred.

## Historical evidence disposition

PR #565 head/merge independently verified. Original runs 37960659496, 37960449378 and 37869728517 and corresponding exact-SHA archive directories returned 404. Preserve original documentary results without claiming independently verified historical artifacts. HZ-R18 requires current applicable proof and must not rely on missing historical artifacts.

## Scope

The full-checkout scanner is a lexical source-reference tool, not a compiler or complete dynamic call-graph proof. All observed reference classes and known unresolved semantic/deployment/compatibility boundaries have explicit ownership. Inventory, dependency graph and scanner source remain unchanged from the successful run; this reconciliation updates the findings, interface status and acceptance register, not executable application code. Seven audit-directory paths only; no workflow files in the PR. The original PR preflight enumerated 1,126 workflows with no unknown parse result, selecting only 420Docs Qualification; current target workflow changes were reviewed, and ResourceProtocol/8A8 exclude audit documentation. Historical evidence stays separate from implementation. Main integration is the final closure condition, and no runtime qualification is implied.
