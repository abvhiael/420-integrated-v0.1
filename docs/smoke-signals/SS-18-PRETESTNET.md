# SS-18 pre-testnet capacity, persistence and release runbook

## Boundaries and measured acceptance envelope

This is repository qualification using isolated PostgreSQL 16, the actual application, real 420ID HTTP, Chromium and isolated Anvil. It is not live testnet activation or a claim of production capacity. The source baseline includes qualified SS-17 (PR #1758, not yet merged); no Genesis or economic-authority change.

| Boundary | Target / configured limit |
| --- | --- |
| Backend public API / media / internal concurrent admissions | 16 / 4 / 4; fail fast HTTP 503 + Retry-After |
| PostgreSQL application pool | 12 active, 4 idle, connection lifetime 10 min |
| HTTP | 5s header read, 15s request read, 60s write, 45s idle, 16KiB headers; handler context 55s |
| Shutdown | Cancel background work, drain HTTP up to 60s, then close and await workers |
| Feed query context | 8s |
| Concurrent publication pair / feed p95 | <=5s each over the defined workload |
| Media | Four concurrent uploads and retrievals, two simultaneous sanitizers, batch retrieval <=5s and processing <=45s per pair; existing byte limits unchanged |
| Live feed / notifications | Five-second polling; bounded request timeout, stop/clear private data on offline/hidden, reconcile on reconnect |
| Persistence | No lost committed fixture rows, sequence or publication receipt after restart/restore; reject replay; pending uploads resume, scheduled work once, outbox/notice retained |
| Release | Package pinned to full source SHA, per-file manifest and package SHA-256, verified install, real previous/current process rollback and forward recovery |

Initial capacity job demonstrated two admission/drain tests, three feed regression tests, small-image concurrent media and successful load; the GIN EXPLAIN fixture failed because PostgreSQL legitimately chose a competing access path. Corrected selective fixture and VACUUM/ANALYZE verified both GIN access paths. Run [51409438154](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51409438154) passed 12 writers (96 actual create/publish pairs), four readers (24 feed reads), 1,000 historical rows, p95 413ms publication pair / 2,411ms feed, complete cursor pagination and exact literal search, eight authenticated accounts with 32 publications, 32 receipt reads and 32 search reads in 1,503ms. Initial browser and actual canonical reward recovery jobs passed in [51408736439](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51408736439); six viewport widths 320/360/390/768/1024/1440, two actual users, feed/notification refresh, read and offline privacy, block and pagination. Larger multi-chunk media, cold restart/restore and packaged-process upgrade/rollback remain subject to actual job evidence; this runbook does not record a premature freeze.

## Operator-only release procedure

1. Use the independently approved immutable package SHA-256 and manifest from the final acceptance archive. Do not deploy a mutable branch, CI fixture database dump, local fixture scanner database, or development credentials. Verify toolchain and source identity using `bin/smoke-signals version`. The build requires a clean full Git checkout, Go 1.26.12 and Pillow; package includes allowlisted frontend, actual binary, operator grants and per-file manifest. 
2. Provision dedicated operator/runtime PostgreSQL credentials, verified TLS, PostgreSQL 16 with approved pg_trgm extension, storage/capacity and backup retention. Maintain role separation. Run `bin/smoke-signals migrate` using `SS_OPERATOR_DATABASE_URL`, then apply packaged `operator/runtime_grants.sql` with psql `-v runtime_role=APP_RUNTIME_ROLE`. Do not grant table ownership, central identity rights or financial authority. Validate the runtime readiness checks.
3. On an operator-owned release directory, use `python3 smoke-signals/qualification/release.py install --root ROOT --package PACKAGE --sha256 APPROVED_DIGEST`. Inspect the returned content-addressed release ID. Stop/drain the previous supervised backend, activate with `release.py activate --root ROOT --release RELEASE_ID`, set SS_DIST to ROOT/current/dist and start ROOT/current/bin/smoke-signals. Secrets are outside package. Require exact approved host, verified TLS reverse proxy, loopback backend, `SS_MODE=restricted-acceptance`, approved central authority credentials and verified media tools. Confirm `release.py verify --root ROOT` matches the approved ID. Verify actual HTTP, guest visibility, authorization and application readiness before allowing traffic.
4. For rollback, stop/drain the failed process, `release.py rollback --root ROOT`, restart previous package and verify the pointer, durable rows, publication reads and applicable service bindings. SS-18 indexes are additive; never drop data or roll back schema blindly. For schema-incompatible future changes, use separately approved backup/restore and compatibility procedures. Recovery fixture `ss18_restore.py` is deliberately restricted to disposable CI containers; it must never run against production.
5. Retain immutable package and prior package, independent manifest verification, actual approved service configuration, migration/recovery logs and measured operational RPO/RTO. Enable optional providers, funding and registration only with the independent approvals in the [testnet roadmap](SMOKESIGNALS-TESTNET-ROADMAP.md).

## CI scope

Dedicated feature-branch path triggers only. The initial capacity, recovery, responsive browser and reward projection jobs were required by the affected application scope. Corrected capacity/HTTP workflow reuses the passing admission, existing feed, initial media, browser and reward evidence. A dedicated larger media workload verifies real multi-chunk persistence without re-running other suites. The package job exercises actual previous/current releases and migration interruption; archival runs must verify bytes only and execute no application qualification. No unrelated application, ResourceProtocol Audit or Resource 8a8 run requested. No deployment or spending performed.
