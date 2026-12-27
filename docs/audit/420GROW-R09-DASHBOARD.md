# GROW-R09 — Dashboard completeness, accessibility and scaling

Implementation candidate; local qualification pending. Release NO_GO. This coverage matrix enumerates the approved local service/API/UI workflows and distinguishes later network/provider gates.

| Domain / service | Private API / UI | Authority |
|---|---|---|
| Tenant and membership administration | administration list/audit; rename, invite, delegate, activate, suspend, revoke | tenant-wide owner, revision and live enrollment checks |
| Facility/room/zone hierarchy | overview/facilities paged lists; create/rename, scope-aware choices | owner/manager with applicable hierarchy scope |
| Plants and genetics | plants create/transition/clone/link; genetics register; search by ID/label/state; plant history and lineage navigation | scoped plant writer; tenant-wide cultivar registration; scoped view |
| Environment | sensor register/revoke, manual observation, chronological history and accessible page chart | scoped manager/owner for sensor administration; plant writer for manual data; scoped view |
| Equipment | registered sensor/status list; read-only device monitor | equipment-observe permission; no actuation |
| Cultivation | nutrient/irrigation/environment record; chronological, scoped history | scoped plant writer/view |
| Harvest | record/plan, calendar, immutable plan history, observed/estimated analytics, production by month/cultivar/plant, complete interval CSV | scoped plant writer/view; audit-export capability |
| Inventory | create/adjust/paired transfer, search, full ledger trace with reconciliation, complete full or interval CSV | owner/manager adjustments, scoped view, audit-export |
| Assistance | consent, withdrawal, scoped minimal-reference queue, request status and own consent history, provider/model/confidence/explanation/limitations, human review | scoped plant writer; existing source and consent triggers; no arbitrary prompt, provider result creation or execution |
| Notifications | own opt-in/opt-out, queue authorized existing reference, event status and attempts | scoped plant writer; existing opt-in/source trigger; no direct worker/dispatch |
| Session and public boundary | same-origin dual 420ID/TLS, logout/revocation, role and exact grant; public discovery remains separate | no public/financial/registry/device authority |

Migration 0020 preserves the nineteen-migration prefix, adds scoped transaction-only local operations with durable request IDs, retains forced RLS, explicitly permits only the new constrained function and read-only projection tables, and adds index paths for plant and local workflow lists. AI job execution, media/photo attachment, real provider credential delivery, external notification delivery, alarm worker/recovery and public discovery integrations remain separately governed by GROW-R10–R12/R16; the local UI neither asserts nor simulates those capabilities.

Page API: `pageSize` 1–100, stable keyset cursor bound to tenant, actor, role/scope, section and filter, literal substring search and exact status/type filter. Scoped filters are intersected with active grants; chronological history uses immutable UTC timestamp plus ID tie-breaker. Each page has a consistent repeatable-read snapshot, not a cross-page frozen snapshot. Concurrent changes may appear on later pages; no cache or unbounded offset. Complete report aggregates are computed by PostgreSQL, not from the current page. Exports contain at most 20,000 records and 16 MiB; exceeding a bound fails without partial CSV, use explicitly labelled half-open UTC intervals. Trace balance is the current reconciled balance even for interval exports.

The private workspace uses labeled forms, visible focus, 44px navigation targets, current section indication, accessible page chart and individual readings, explicit loading/empty/denied/unavailable states, no stale private records, retry and filter clear, keyboard-operable paging and contextual record navigation. No role inferred from public data. Qualification targets actual PostgreSQL 12,000 plants / 20,000 observations in two zones, 650 harvests and a 701-event ledger, real dual-session authorization fixtures and Chromium desktop/tablet/mobile viewports. No live data or production latency claim.
