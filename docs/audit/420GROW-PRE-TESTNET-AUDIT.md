# GROW-R01 — canonical inventory and exact-source reconciliation

**State: IN PROGRESS.** Inspected main `df33444f6755b32fc1f38735eba42f1a20a0f787`, tree `2115524939e9ac0c63334b3be9f9be4b0e3571bd`; previous V2-15 candidate `d949475124c6fa07f11ec47ac8b5604e99cbab56`. Complete recursive Git trees: 26669 current / 7939 historical entries, neither truncated. Grow has 97 tracked files (95 historical), 89 identical; 8 changed/added, no deletions. All 13 ordered SQL migrations and all Grow Go files are unchanged. The eight changed/added paths are:

- `grow/web/420id-client.mjs` — ADDED
- `grow/web/README.md` — CHANGED
- `grow/web/brand-logo.svg` — ADDED
- `grow/web/favicon.svg` — CHANGED
- `grow/web/index.html` — CHANGED
- `grow/web/scripts/build.mjs` — CHANGED
- `grow/web/styles.css` — CHANGED
- `grow/web/workspace.html` — CHANGED

The shared and integration inventory includes 112 tracked files. Shared Go manifests changed (current module Go 1.23, lib/pq v1.12.0, blst v0.3.16); the Location HTTP/deployment sources and new presence reader changed; public SDK and model/uikit source are included in the comparison. New 420ID browser handoff is not private Grow authorization. Historical V2-15 six mandatory workflows are recorded as passed in the canonical ledger; direct lookup of each original run returned HTTP 404. Preserve historical outcomes without certifying unavailable original receipts or current-source PASS. No current tests were dispatched.

Production non-standard-library imports were inspected across all 33 Grow production Go files and the imported shared packages, with reverse edges computed within that graph. The indexed import query returned 28 Grow-local matches and no external Go import matches; this is not an exhaustive AST-validated reverse inventory. Local checkout is unavailable (GitHub DNS resolution fails in the execution container). Exact repository tree metadata and the source inspection are retained in the inventory. Complete repository-level AST reverse scanning and independent historical evidence recovery/disposition remain open.

## CI and repository operation

Existing Grow path triggers include audit documents; V2 push omits plants, telemetry, equipment and cultivation paths; original Grow lacks explicit exact-SHA verification. ResourceProtocol and Resource 8A8 path filters include scripts/workflows, but exclude docs/audit. This inventory-only commit contains no executable changes or workflow changes; no application qualification is appropriate. Branch-protection GET returned HTTP 403; no PR, merge or deployment is represented as authorized/qualified. Do not treat a non-triggering preservation commit as a substitute for mandatory checks. Further CI correction must preserve required protections and be classified before triggering.

## Finding register

| Finding | Priority | Scope | Remediation |
| --- | --- | --- | --- |
| GROW-AUD-001 | P0 | Exact source divergence | R01/R17 |
| GROW-AUD-002 | P0 | Native TLS ingress incompatibility | R03/R16 |
| GROW-AUD-003 | P0 | 420ID/private identity reconciliation | R03/R13 |
| GROW-AUD-004 | P1 | Certificate-bound session enforcement discrepancy | R03/R14 |
| GROW-AUD-005 | P0 | Live database role/isolation/recovery | R04/R16 |
| GROW-AUD-006 | P1 | Tenant administration/provisioning | R05 |
| GROW-AUD-007 | P1 | Public directory live source/scaling | R10 |
| GROW-AUD-008 | P1 | Service/API/UI coverage | R05/R06/R09 |
| GROW-AUD-009 | P1 | Sensor and equipment observation integration | R07 |
| GROW-AUD-010 | P1 | Harvest and inventory reconciliation | R08 |
| GROW-AUD-011 | P1 | AI provider integration | R11 |
| GROW-AUD-012 | P1 | Notification delivery adapter | R12 |
| GROW-AUD-013 | P1 | Notification lease completion time | R12 |
| GROW-AUD-014 | P2 | Pagination and capacity | R09/R15 |
| GROW-AUD-015 | P1 | CI exact-source and path triggers | R01/R17 |
| GROW-AUD-016 | P1 | Current supply-chain and vulnerability scan | R14 |
| GROW-AUD-017 | P0 | Live operational acceptance | R15/R16/R18 |
| GROW-AUD-018 | P1 | Historical evidence retention and lineage | R01/R18 |

See [machine-readable inventory](420GROW-DEPENDENCY-INVENTORY.json), [register](420GROW-ACCEPTANCE-REGISTER.json) and [roadmap](420GROW-PRE-TESTNET-ROADMAP.md). This does not alter historical qualification or enable live release.
