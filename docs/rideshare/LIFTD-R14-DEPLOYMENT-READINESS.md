# LIFTD-R14 — Deployment and infrastructure readiness

Status: OPEN — scoped implementation and qualification; actual TN-1 provisioning is not authorized by this repository closeout.

The Render workspace inventory identifies the existing historical readiness service `srv-db83b42j9qps73bfv300` (`liftd-isolated-testnet-readiness`, Oregon, historical October branch, Node, auto-deploy off). Its public endpoint and historical configuration are not suitable for the protected operational backend. The selected hosting account is verified; final private workload, approved static-site domain and actual database/credential provisioning remain TN-1. No existing service is modified, started or promoted.

- `rideshare/Dockerfile.r14` requires an immutable Node base; the backend build context and web preview are reproducible, separate, digest-verified archives via `rideshare/scripts/r14-package.py`. Mobile source identity is pinned separately; no mobile rebuild or signing is authorized.
- `r14-managed-config.mjs` and `r14-entrypoint.mjs` require independently pinned, owner-only managed config/CA files and exact release SHA, verify PostgreSQL TLS/roles before startup, preserve the loopback runtime, and stop on database authority loss. Readiness-only mode exposes no domain routes.
- `r14-provision.mjs` applies existing checksum-locked migrations with a separate TLS-authenticated migrator role, then explicit relation-specific runtime grants; no ownership, superuser, role inheritance, database/schema creation, migration-ledger mutation or blanket future-table grants. The runtime has DELETE only on expiring one-time mobile sign-in state.
- `rideshare/deployment/r14-targets.json` records the actual provider inventory and disabled deployment boundaries. The existing PT-11 zero-replica, deny-all Kubernetes reference and external acceptance gates remain intact. No real credentials are stored in Git or qualification evidence.

Acceptance requires actual focused package, TLS database, privilege, backup/restart/rollback and readiness evidence. Prior R02–R13 results remain applicable to byte-identical inputs. External providers, independently approved target bindings, managed production credentials, live testnet monitoring and actual deployment remain TN-1 or later existing acceptance gates.
