# SB-20 pre-testnet release and recovery runbook

## Boundary

Repository qualification is not operational activation. The manifest remains unregistered, launch-disabled, with all capabilities false and service origins null. The packaged Linux executable is the restricted account-service entry point; canonical Media/Storage composition was exercised using actual local providers and a local EVM fixture, not deployed provider credentials. The static web bundle remains inactive. Do not enable production, register the app, issue new rewards, change Wallet authority, or provision external endpoints under SB-20.

## Release artifact

Run `bash shutterbud/scripts/package-release.sh OUTPUT_DIRECTORY` from a clean pinned checkout with Go 1.26.12, Node 22, Python 3 and GNU tar/gzip. The package includes deterministic Linux amd64 binaries, migration SQL and grants, inactive manifest, static web publication and file checksums. Verify the outer SHA256SUMS, extract to an empty staging directory, verify the payload SHA256SUMS and web SHA256SUMS, and compare source.txt against the approved release-candidate record. The qualified previous backend rollback package uses the exact SB-19 source and the explicit `--backend-only` option. Keep the current inactive static web bundle during a backend rollback; it has no enabled services. Do not call that previous backend package a newly qualified prior static build.

## Migration and recovery

1. Stop or isolate writers and workers. Take an operator-controlled PostgreSQL custom-format backup and verify it in a separate disposable database. Record source version, schema ledger, checksums, backup time, database ACLs and pending publication/media/notice/reward reconciliation counts. Protect backup access and never commit real customer data.
2. With the dedicated migrator and TLS-verified database URL, apply the pinned schema migration through the packaged `shutterbud migrate` command. Apply the matching restricted grants as operator. Verify exact schema ledger and restricted runtime readiness before allowing any service traffic.
3. If migration or readiness fails, keep traffic stopped. Do not downgrade in place or delete a migration ledger row. Restore the pre-upgrade database backup into a fresh database, verify schema 14 and restricted ACLs, and use the exact prior backend package. Reconcile any writes accepted after the backup before allowing traffic; restoring a snapshot discards later writes. Rehearse migration 15 again before retrying.
4. For a service restart, preserve durable command IDs, publication retry state, media journal stages, notice outbox state and reward request identities. Do not blindly reissue provider operations or pay rewards. Use existing idempotency keys and current canonical state. Rebuild derived receipt projections from finalized canonical blocks, then reconcile transaction and reward identities against the chain.
5. The maintenance loop executes separate bounded contexts, nonoverlapping cycles and graceful cancellation. A failed scheduled publication records bounded retry state without rolling back the other due items; no retry authorizes publication of incomplete media.
6. Verify feed page bounds, live gallery visibility and continuation, media hash readback, notification restart, and canonical reward projection after recovery. Escalate unexpected journal or accounting discrepancies before restoring service.

The automated rehearsals use synthetic data, disposable PostgreSQL and an isolated local EVM. They do not establish production RPO/RTO, capacity limits, live provider availability, real device signing, or operational settlement. Those are SB-21/SB-22 gates. Production backups, restore drills, secret custody, canonical provider provisioning and approved operational service composition require separate operator authority.
