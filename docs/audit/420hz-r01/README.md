# HZ-R01 — exact-source inventory and audit reconciliation

**State: partial implementation, qualification OPEN.** Baseline: `a071c4a301e40c8a0506c4b7e7d4d675aa18c842` (tree `15cdfa11a5b3cf8ee7e06a5299b11b24e0151c68`).

The five JSON registers pin 234 directly inventoried files and 2 shared entries, 161 literal source import edges, and 85 source/configuration reads. All inventoried Solidity, JavaScript and TypeScript source files were read against baseline blob identities. No unresolved relative literal import or source-read error was recorded. External Node built-ins and the declared PostgreSQL package are dispositioned in the graph. This is not evidence of compile/runtime success or exhaustive reverse closure.

- inventory.json: exact baseline blob identities.
- dependency-graph.json: forward literal edges, inverse edges, bounded reverse-search evidence and limitations.
- interface-matrix.json: twelve canonical logical interfaces; actual compatibility remains open.
- findings.json: audit intake and explicit milestone ownership.
- acceptance-register.json: HZ-R01–18, existing HZ-GCA-18/HZ-TN-01–12 live gates, historical PR #565 and qualification lineage. No historical evidence was modified.

The included scanner is an executable standard-library static closure helper for a full checkout: `python3 docs/audit/420hz-r01/scan_literal_closure.py --baseline a071c4a301e40c8a0506c4b7e7d4d675aa18c842 --inventory docs/audit/420hz-r01/inventory.json`. It has not been executed on the repository. The current environment could not resolve github.com for a local Git checkout; bounded connector searches cannot establish exhaustive reverse closure. Do not close HZ-R01 until the remaining obligations in acceptance-register.json are evidenced. No runtime, test, deployment or workflow files were changed.

## Historical evidence recovery

PR #565 merge and head were independently confirmed. Original workflow runs 37960659496, 37960449378 and 37869728517 returned HTTP 404; exact-SHA directories were absent in the inspected qualification-evidence tree. The acceptance register records the recovery attempts. The historical documentary PASS is retained, not promoted to independently verified original evidence. The interface matrix now pins candidate owner paths and corrects Wallet/SmartAccounts responsibility to HZ-R08; candidate presence is not interface compatibility.
