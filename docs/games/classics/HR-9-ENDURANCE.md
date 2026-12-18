# HR-9 — Endurance, capacity and integrated acceptance

Qualification pending. No production activation or rules changes. Inherits HR-3 through HR-8 acceptance.

- Four concurrent four-seat authoritative matches, 1/2/3/3 human seats, all difficulty policies, 240 moves per lane (960 total), real PostgreSQL, durable action/event/command cardinality, repeated sessions, no remaining active rooms.
- Established GF-9 resource envelope: 512 MiB backend cgroup, no swap, 50% CPU quota, GOMEMLIMIT 358 MiB, GOMAXPROCS 2; heap peak <=128 MiB, retained growth <=32 MiB, pool occupancy <=9 of 12, goroutine growth <=32, human action p95 <500 ms, elapsed >=90 s. Backend-only cgroup excludes PostgreSQL and Chromium.
- Bounded paired bot decisions over four reproducible seeds, 115 actions each per difficulty; p95 <250 ms inclusive of authoritative preparation. Existing policy time and compute limits retained.
- Verify persisted timestamps enforce 1500 ms minimum bot pacing on every backend bot transition; local Chromium timer samples 1490–2500 ms, sustained wallet-free browser play >=180 s and >=40 moves, <=32 MiB retained browser heap growth.
- Twelve authenticated browser sessions across desktop/tablet/mobile, 1/2/3 humans with bots, four sessions per configuration, three idempotent rematches each, authoritative resignation and persisted journals. Observe online bot progress <3500 ms; polling is not exact pacing evidence (backend timestamps are).
- Published artwork transfer/decode budgets inherited from Hearts publisher. Exact-head logs, metrics, screenshots and SHA256SUMS uploaded separately for backend/browser.
- Existing HR-8 security evidence remains valid. No broad release or capacity suite requested.
