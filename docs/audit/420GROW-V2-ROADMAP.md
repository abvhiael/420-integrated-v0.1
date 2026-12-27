# 420Grow V2 cultivation operations roadmap

**Status:** GROW-V2-01–14 COMPLETE at their required app-audit Level 1 (including verified private dashboard and targeted security/recovery); GROW-V2-15 COMPLETE / Level 3 on reconciled implementation `d949475124c6fa07f11ec47ac8b5604e99cbab56`. V2-16 remains testnet/deployment-gated. Accumulated V2-06–10 Level 2 qualified at V2-10. Does not overwrite GROW-01–GROW-10 and does not assert Genesis authority.

**Decision source:** [GROW-V2-01](420GROW-V2-01-EXPANDED-PRODUCT-DECISION.md), which explicitly defines tenant-private cultivation software for lawful home, licensed small-business and commercial users. The prior public read-only FARM/BUSINESS directory remains independent. Canonical original audit is [420Grow initial roadmap](420GROW-INITIAL-AUDIT-AND-REMEDIATION-ROADMAP.md). Remaining former release/qualification work remains in [the deferred testnet ledger](420GROW-TESTNET-AND-DEFERRED-QUALIFICATION-ROADMAP.md).

| Step | Name | State / boundary |
| --- | --- | --- |
| GROW-V2-01 | Expanded product decision, personas and approved scope | COMPLETE / Level 1 — SHA `fc00b78f442c20eac35669d411dbe8d8ac8f99df`; runs 37846815165, 37846815166 SUCCESS |
| GROW-V2-02 | Architecture, tenancy, roles and security model | COMPLETE / Level 1 — SHA `2533e22b501802eeb913d0b143a68f8d2637ce97`; V2 CI 37862864718/job 113602515673 SUCCESS; original Grow 37862864805/job 113602515723 SUCCESS; [evidence](420GROW-V2-02-LEVEL-1-QUALIFICATION.md) |
| GROW-V2-03 | Persistent storage, schemas and migrations | COMPLETE / Level 1 — SHA `b38fc6c52d430dcc9969f0084324920b47c7d83a`; V2 run 37863365384/job 113604158748 and Grow run 37863365351/job 113604158759 SUCCESS |
| GROW-V2-04 | Facility, room and zone management | COMPLETE / Level 1 — SHA `f80edd1c6bd7592e2009d353b850f6f091c3f2e0`; V2 run 37865044110/job 113609659718 and retained Grow run 37865044115/job 113609659505 SUCCESS; [evidence](420GROW-V2-04-LEVEL-1-QUALIFICATION.md) |
| GROW-V2-05 | Plant lifecycle, genetics and cloning records | COMPLETE / Level 1 and Level 2 (V2-02–05) — SHA `ef59b62c7c30251e0f0b4723d8e8335f77b104e9`; V2 run 37866330441/job 113613816069 and Grow run 37866330391/job 113613815845 SUCCESS; [evidence](420GROW-V2-05-LEVEL-1-AND-2-QUALIFICATION.md) |
| GROW-V2-06 | Sensor telemetry ingestion and historical charts | COMPLETE / Level 1 — SHA `0ec71e7af64116d8698bd15212d198511e6295f9`; V2 run 37868683106/job 113621431632 and retained Grow run 37868683071/job 113621431170 SUCCESS; [evidence](420GROW-V2-06-LEVEL-1-QUALIFICATION.md) |
| GROW-V2-07 | Equipment adapters, monitoring and safe controls | COMPLETE / Level 1 — SHA `d4bc7ca541bda9af942395ba066cd397d6812eea`; V2 run 37870067867/job 113625861105 and retained Grow run 37870067647/job 113625860693 SUCCESS; [evidence](420GROW-V2-07-LEVEL-1-QUALIFICATION.md) |
| GROW-V2-08 | Nutrients, irrigation and environmental history | COMPLETE / Level 1 — SHA `4918101a4dee85b4f8c8e8d287c1320c07ecd6d2`; V2 run 37872648633/job 113633987634 and retained Grow run 37872648630/job 113633987622 SUCCESS; [evidence](420GROW-V2-08-LEVEL-1-QUALIFICATION.md) |
| GROW-V2-09 | Harvest forecasting and production analytics | COMPLETE / Level 1 — SHA `802e5f5b34fe4ab7d086cf0bae47ed522a811ec8`; V2 run 37878130176/job 113651306866 and retained Grow 37878130127/job 113651306665 SUCCESS; [evidence](420GROW-V2-09-LEVEL-1-QUALIFICATION.md) |
| GROW-V2-10 | Inventory, traceability and compliance exports | COMPLETE / Level 1 and Level 2 accumulated V2-06–10 — implementation `5e05b171bf09edb011f6dd0f1ad8ee30f53f4fd1`; V2 run 37880126261 and Grow run 37880126176 SUCCESS; [evidence](420GROW-V2-10-LEVEL-1-AND-2-QUALIFICATION.md) |
| GROW-V2-11 | AI-assisted analysis and human-reviewed recommendations | COMPLETE / Level 1 — implementation `f93dc2faf76809f7ba20357ef945574edf4a1b39`; V2 run 37884405196/job 113671048798 and Grow run 37884404979/job 113671048803 SUCCESS; [evidence](420GROW-V2-11-LEVEL-1-QUALIFICATION.md). Live AI/media integration deferred to V2-12/16 |
| GROW-V2-12 | Ecosystem integrations and notifications | COMPLETE / Level 1 app-owned outbox and provider-neutral interface — SHA `2981ed17555835ff6b0a2f9b039baab50eaad1a1`; V2 run 37885267845/job 113673742153 and retained Grow 37885267818/job 113673741996 SUCCESS; [evidence](420GROW-V2-12-LEVEL-1-QUALIFICATION.md). Live provider delivery/testnet integration not claimed |
| GROW-V2-13 | Full cultivation dashboard and mobile UX | COMPLETE / Level 1 — implementation `d9ef0c17086d66df39d05349ec6829ff684c58b5`; V2 fast run 37891172433/job 113692221365, retained Grow run 37891172465/job 113692221230 SUCCESS. Certificate-backed TLS private server, tenant RLS and role-scoped HTTP CRUD/reviews/exports, real PostgreSQL tests, Chromium mobile/desktop accessibility/session recovery qualified. Live service not deployed (V2-16). [V2-14 retained integration evidence](420GROW-V2-14-LEVEL-1-QUALIFICATION.md) |
| GROW-V2-14 | Security, privacy, adversarial and recovery qualification | COMPLETE / Level 1 — exact implementation `e6049e4d3ef134afabcc43af1438ba9350c5a801`; V2 fast run 37892233748/job 113695496169 SUCCESS including dedicated V2-14 gate; retained Grow run 37892233870 SUCCESS. Fixed horizontal facility enumeration and SQL bind mismatch, added suspended-member, cross-facility, CSRF/origin, DB-outage and fail-closed tests; [evidence](420GROW-V2-14-LEVEL-1-QUALIFICATION.md). External testnet deferred V2-16 |
| GROW-V2-15 | Documentation, exact-SHA phase reconciliation and complete Level 3 | COMPLETE / Level 3: implementation `d949475124c6fa07f11ec47ac8b5604e99cbab56` reconciled with main `0ec695481fc84e6066aeae50baf6e0fd3c7f8731`; all six mandatory gates PASS, including complete Solidity run 37894345957 (four CI shards, inventory, fixture). Retained Grow direct-SHA run 37898098482 PASS. Optional coverage instrumentation limitation explicitly recorded. [V2-15 evidence and qualification record](420GROW-V2-15-LEVEL-3-GATE-AND-RECONCILIATION.md) |
| GROW-V2-16 | Live production-equivalent testnet deployment and acceptance | BLOCKED / Testnet |

**Required qualification policy:** Step-specific Level 1 on each exact implementation SHA; Level 2 only at V2-05 and V2-10 or material shared boundaries; Level 3 at V2-15 once on reconciled exact implementation SHA. Solidity Contracts owns canonical full Foundry inventory, Genesis owns address authority without duplicate full Foundry, Docs and 420 Integrated each keep distinct ownership. Do not treat skipped/failed CI as passed. Evidence-only commits inherit only when no requirements/tests/workflow/runtime/config changed. Release evidence must not be invented.

## Pre-testnet remediation reconciliation

See [GROW-R01–R18 programme](420GROW-PRE-TESTNET-ROADMAP.md) and [acceptance register](420GROW-ACCEPTANCE-REGISTER.json). GROW-R01 and GROW-R02 are closed; historical V2-15 qualification is preserved and V2-16 remains blocked.

GROW-R01 exact inventory qualification passed at `ad53ed493e5d5d59277df166822eaebeb26ea1ee`; integration completed through PR #1826. See [pre-testnet remediation programme](420GROW-PRE-TESTNET-ROADMAP.md). V2-16 remains blocked.

GROW-R01 formally closed following exact verified merge `ea0dc269fe662bdc985bc84cc7ff6828bbdae0e2`. The pre-testnet inventory closure is not a release qualification.

GROW-R02 formally closed through [PR #1830](https://github.com/abvhiael/420-integrated-v0.1/pull/1830) at `9875477c1005494b0a577339da7ca207fcb17f26`. Consumer-only authority isolation is qualified; V2-16 live acceptance remains blocked.

GROW-R04 formally closed through [PR #1834](https://github.com/abvhiael/420-integrated-v0.1/pull/1834) at `02de0d7dbf498ef98360d2a662446d3fda590afb`. The exact local PostgreSQL migration, role/isolation and restore qualification passed with 44 independently verified evidence entries including integration receipts. Live database provisioning and recovery remain GROW-R16 requirements; GROW-AUD-005 remains OPEN and GROW-V2-16 remains blocked. See [pre-testnet remediation programme](420GROW-PRE-TESTNET-ROADMAP.md).


### GROW-R05 local administration closeout — December 26, 2026

GROW-R05 is qualified, merged and formally CLOSED through [PR #1835](https://github.com/abvhiael/420-integrated-v0.1/pull/1835), merge `7954b15f46a0f7091c7024b550a06fe2de669b6b`; 52 independently verified manifest entries and eight passing scope checks. See [canonical acceptance register](420GROW-ACCEPTANCE-REGISTER.json), [pre-testnet roadmap](420GROW-PRE-TESTNET-ROADMAP.md) and [administration implementation and qualification](420GROW-R05-ADMINISTRATION.md). GROW-AUD-006 local implementation is closed; remaining coverage and live acceptance gates are unchanged. Release NO_GO.

**Subsequent R07 reconciliation:** [GROW-R07](420GROW-R07-OBSERVATION.md) closed the private authenticated telemetry and read-only equipment observation remediation after the historical V2-06/V2-07 qualification. Prior exact-source evidence remains historical; [physical hardware acceptance](420GROW-R07-REAL-HARDWARE-ACCEPTANCE.md) remains NOT EXECUTED. No physical control authority or live qualification is implied.

**Subsequent R08 reconciliation:** [GROW-R08](420GROW-R08-INVENTORY.md) closed local harvest and inventory conservation, traceability and analytics remediation. Historical qualifications remain exact-source evidence; no live inventory or release authorization is implied.

**Subsequent R09 reconciliation:** [GROW-R09](420GROW-R09-DASHBOARD.md) is CLOSED (PR #1845); all 14 private sections, representative commercial-scale pagination, exports, local consent and notifications, and three Chromium viewports qualified. Historical V2 qualifications remain exact-source evidence. R15 capacity/reliability and R16 live acceptance remain outstanding; V2-16 blocked, release NO_GO.

**Subsequent R10 reconciliation:** [GROW-R10](420GROW-R10-DISCOVERY.md) CLOSED (PR #1847); versioned public Location pagination, Registry reference provenance, withdrawal, source failure and isolation from private Grow qualified locally. Historical V2 qualifications remain exact-source evidence. Live R16 acceptance remains outstanding; V2-16 blocked, release NO_GO.


**Subsequent R11 reconciliation:** [GROW-R11](420GROW-R11-PROVIDER-BOUNDARIES.md) local qualification passed, exact-source integration merged (PR #1850); GROW-R11 closed. Local advice provenance, scoped consent, atomic result admission and read-only human review qualified; canonical provider and private media/Storage remain explicitly DEFERRED_FAIL_CLOSED. V2-16 blocked; release NO_GO.
