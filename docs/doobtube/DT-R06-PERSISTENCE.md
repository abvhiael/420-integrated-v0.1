# DT-R06 persistence and durable execution

## Assessment and migration inventory

SQLite is retained only for development/isolated single-process installations. Distributed production uses PostgreSQL 16 or newer with a dedicated database and schema. The service configuration requires an explicit databaseMode, with PostgreSQL the deployment example default. Runtime reads DOOBTUBE_DATABASE_DSN from the secret provider; no DSN in browser config, logs or committed config. Bounded connections are individually owned by a transaction; statement/lock/connect deadlines and connection limits apply. SQLite uses a reentrant transaction/connection lock and WAL, not interprocess worker concurrency as a production claim.

| Table | Identity / integrity | Index and ownership |
|---|---|---|
| meta | k PK; exact schema version | owner DDL/update only; runtime SELECT |
| idempotency | (k,actor,operation) PK; payload fingerprint and response | runtime SELECT/INSERT; PostgreSQL transaction advisory lock per actor/action/key |
| preferences | actor PK | runtime SELECT/INSERT/UPDATE |
| jobs | job_id PK; allowed state, attempts/max attempts, lease tuple constraints | due and lease indexes; runtime SELECT/INSERT/UPDATE |
| projection_blocks | height PK, unique block hash | runtime read/write/delete; projection lock; finality semantics remain DT-R07 |
| feed_items | media_asset_id PK, FK height cascade | feed order index; runtime read/write/delete |
| media_sessions | session_id PK | runtime SELECT/INSERT/UPDATE; owner livestream semantics DT-R11 |
| job_effects | job_id PK/FK, unique effect key, PREPARED/CONFIRMED receipt consistency | runtime SELECT/INSERT/UPDATE |
| edge_nonces | hashed nonce PK, expiry constraint | shared replay ledger, expiry index, runtime SELECT/INSERT/DELETE |
| dead_letters | job_id PK/FK | runtime SELECT/INSERT; historical terminal incident retained |

Ordered v1 original tables, v2 media sessions, v3 leases/effect/dead-letter/indexes. All DDL and version update execute in one transaction; no SQLite executescript implicit commit. Existing v2 rows retained, timestamps normalized and existing terminal failures recorded; incompatible newer versions fail closed. PostgreSQL uses BIGINT block heights, schema-scoped SQL and owner-only migration. Application runtime does not migrate PostgreSQL and rejects owner/superuser/DDL-capable credentials. Backup role read-only; role SQL explicitly denies public access. Provision isolated owner/runtime/backup login roles and database outside the application; never share credentials.

## Worker guarantees

Claim atomically in transaction (PostgreSQL FOR UPDATE SKIP LOCKED; SQLite serialized), increment attempts on claim; DB clock for distributed leases; unique fencing token. Expired jobs reclaimed within retry budget. Old workers cannot renew or commit with expired/replaced leases. Local registered database-only handlers run inside the job completion transaction; exception/expiry rolls back effects. External handlers require authoritative lookup and stable owner idempotency. Journal PREPARED before any dispatch; reconcile on every attempt, dispatch only on authoritative absence, confirm exact effect key/verified receipt and DONE atomically. An uncertain outcome after the bounded retry budget becomes RECONCILE, not a claim of failure or success; operator may record an independently verified owner receipt. FAILED and RECONCILE retain dead-letter rows; no blind replay or stored exception secrets. Backoff capped at 300 s. Worker handler registrations are trusted application code, not request data; workers only claim registered kinds. A prepared external intent cannot be completed via a local handler or the generic completion method. Edge assertions use a shared expiry-bounded nonce ledger, preventing replay across replicas and process restarts. No ambient Pay/Compute or Wallet authority. The canonical projection source and rebuild worker registration are DT-R07, so no automatic rebuild or external owner handler is provisioned by this milestone.

## Operations

Use separate migration/backup credentials via DOOBTUBE_ADMIN_DSN:
- python -m doobtube.ops.database migrate
- python -m doobtube.ops.database grant
- python -m doobtube.ops.database verify
- python -m doobtube.ops.database backup --file /secure/backup.json
- python -m doobtube.ops.database restore --file /secure/backup.json

Restore only into a migrated empty isolated target with service stopped; never restore into an active database. Snapshot uses one repeatable-read transaction, includes all tables and exact schema, checksum verifies integrity (not origin/authentication); private file permissions, no overwrite. Encrypt backup at rest and independently authenticate provenance. Logical format bounded to 64 MiB/100,000 rows per table; for larger production datasets use operator-managed PostgreSQL physical/PITR backups and restore rehearsal. Recover running jobs through normal expiry and owner reconciliation, not by assuming no external effect occurred. SQLite-to-PostgreSQL logical export/restore supported for schema v3; migrate legacy SQLite before export. Do not start both restored and original workers against the same external owners. Live database credentials, physical backup infrastructure and deployment are not provisioned or claimed here.

## Qualification

Runs 52640762289 and 52641266144 retain 64 distinct passing tests. Initial missing launcher fixture corrected without rerunning unaffected tests; actual two-instance PostgreSQL HTTP persistence, shared nonce replay and external-completion fencing passed on `7dc733163a6380f00c16e1c23b9bb6c4482fb59e`. Original evidence, prior build source identity and exact checksums are archived in `qualification/doobtube-dt-r06/RECEIPT.json`. No live database deployed.
