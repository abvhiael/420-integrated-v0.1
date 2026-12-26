# 420Grow pre-testnet remediation programme

Baseline `915e829f3932f8e0a1c342cef2f2fb1eee4fbd6f` (initial inventory `df33444f6755b32fc1f38735eba42f1a20a0f787`; disjoint main reconciliation verified). GROW-R01 is authorized; subsequent milestones are proposed. This programme preserves GROW-01–10, GROW-V2-01–16 and consumer-only authority. GROW-V2-16 remains blocked; this document is not release approval.

| Step | Scope | State |
| --- | --- | --- |
| GROW-R01 | Canonical inventory and exact-source reconciliation | IN PROGRESS |
| GROW-R02 | Protocol contracts and authority isolation | PROPOSED |
| GROW-R03 | Identity, authentication and session security | PROPOSED |
| GROW-R04 | Database architecture, migrations and isolation | PROPOSED |
| GROW-R05 | Tenant, membership and facility administration | PROPOSED |
| GROW-R06 | Plant lifecycle, genetics and cultivation records | PROPOSED |
| GROW-R07 | Environmental telemetry and equipment observation | PROPOSED |
| GROW-R08 | Harvest, inventory, traceability and analytics | PROPOSED |
| GROW-R09 | Dashboard completeness, accessibility and scaling | PROPOSED |
| GROW-R10 | 420Location, Registry and public discovery | PROPOSED |
| GROW-R11 | 420AI, 420Compute and private media | PROPOSED |
| GROW-R12 | 420Notifications and durable event delivery | PROPOSED |
| GROW-R13 | Ecosystem-wide interaction and privacy qualification | PROPOSED |
| GROW-R14 | Security hardening and supply-chain qualification | PROPOSED |
| GROW-R15 | Reliability, concurrency and recovery | PROPOSED |
| GROW-R16 | Testnet deployment and infrastructure qualification | PROPOSED |
| GROW-R17 | Unified exact-source pre-testnet qualification | PROPOSED |
| GROW-R18 | Final freeze and formal remediation closeout | PROPOSED |

## Acceptance policy

Use exact-source, dependency-aware qualification, preserve applicable historical evidence, archive original receipts in the dedicated qualification-evidence branch and independently verify digests. Do not dispatch unrelated ResourceProtocol, Resource 8A8 or other app suites. No skipped gate is a pass. No merge before mandatory protections are verified. R01 must close only after complete dependency/reverse closure and evidence disposition, not by a roadmap update alone. See [inventory](420GROW-DEPENDENCY-INVENTORY.json) and [acceptance register](420GROW-ACCEPTANCE-REGISTER.json).

## GROW-R01 qualification result — December 26, 2026

GROW-R01-Q01–Q06 qualification executed against baseline `915e829f3932f8e0a1c342cef2f2fb1eee4fbd6f` using exact candidate `ad53ed493e5d5d59277df166822eaebeb26ea1ee`. [Run 51983811933](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51983811933) completed successfully; 2,256 of 2,260 tracked Go files parsed, four testdata probes explicitly excluded, 286 production package identities, 244 test package identities, four modules. All Grow files accounted for; zero manual production import graph discrepancies. Reverse closure contains no external imports of Grow-owned packages; shared reverse consumers are recorded in the exact AST evidence. Canonical inventory and register correspondence and Grow CI scope classifier passed. Historical six recorded passes retained without independent original receipts or current-source credit.

[Exact AST and scope evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/d2390defe1449027a768a26887b6fa72be4554e7/qualification/ad53ed493e5d5d59277df166822eaebeb26ea1ee/grow-r01-exact) (11 manifest entries independently verified) and [original run receipts and job logs](https://github.com/abvhiael/420-integrated-v0.1/tree/ae5b09d442d5f1e459b3b6bdc977a37e2f75a3b3/qualification/ad53ed493e5d5d59277df166822eaebeb26ea1ee/grow-r01-receipts) (six manifest entries independently verified) are permanently retained in the dedicated evidence branch. The qualified source remains immutable. R01 remains **IN PROGRESS — qualification passed; integration pending**; no PR, merge, release or testnet authorization is implied. Broad repository PR-trigger restrictions and mandatory protection checks must be resolved before integration. No unrelated application or global qualification was run.
