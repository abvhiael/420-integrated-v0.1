# GROW-R05 — Tenant, membership and facility administration
Local administration qualification PASS; integration pending; release remains NO_GO.

| Operation | Tenant-wide owner | Manager | Technician | Reviewer | Maintainer |
|---|---|---|---|---|---|
| Tenant rename, invite, delegate, activate, suspend, revoke | Yes (not self) | Deny | Deny | Deny | Deny |
| Facility/room/zone create and rename | Yes | Within assigned facility; zone-scoped manager may rename only its zone | Deny | Deny | Deny |
| View hierarchy | Tenant scope | Assigned scope | Assigned scope | Assigned scope | Deny |
| Initial tenant creation and certificate/account binding | Offline operator only | Deny | Deny | Deny | Deny |
| Direct membership writes or binding writes as runtime | Deny | Deny | Deny | Deny | Deny |
| Public directory or device-control authority | Deny | Deny | Deny | Deny | Deny |

An invited subject is SUSPENDED until the offline operator validates and enrolls its verified certificate fingerprint and scoped 420ID subject. Only an unscoped active owner can activate it. All membership changes invalidate existing cookies through the R03 trigger. Revocation is terminal through this interface. Self-modification is denied, so serialized owner operations cannot remove the last active owner. Tenant and hierarchy changes use optimistic revisions; membership, scope, and request-ID checks commit atomically with an audit record. Direct runtime membership writes and credential enrollment remain prohibited. The database function uses the verified private session, forced RLS and a fixed search path. Cross-tenant IDs and mismatched facility/room/zone associations fail closed.

## Controlled onboarding
Supply the explicit offline owner connection in the existing GROW_MIGRATION_DATABASE_URL environment variable (remote targets require verify-full TLS). Independently validate the client certificate chain, tenant/subject SAN and fingerprint, and live central Grow-scoped account via the established operator process. The tool does not issue certificates or create central accounts. Never use a runtime database credential or expose this operation as an HTTP endpoint.

```sh
python3 scripts/grow-admin/onboard.py bootstrap --tenant <tenant-uuid> --subject <local-subject> --account <scoped-420id-uuid> --fingerprint <sha256-hex> --name "<tenant-name>" --jurisdiction CA-SK --verified-enrollment
python3 scripts/grow-admin/onboard.py enroll --tenant <tenant-uuid> --subject <invited-subject> --account <scoped-420id-uuid> --fingerprint <sha256-hex> --verified-enrollment
```

Bootstrap creates tenant, first active owner, both identity bindings and an audit record in one transaction. Enrollment requires an existing suspended membership and inserts both bindings atomically; activation is a separate owner workflow. Duplicate or failed enrollment rolls back. Existing identity rotation/recovery remains under the offline operator authority. No credentials are committed.

The private workspace exposes owner-only administration and hierarchy records with IDs and revisions. No production credentials, provider provisioning or live deployment are authorized by this phase.

## GROW-R05 qualification — December 26, 2026

**PASS — exact-source integration pending.** [Initial qualification 52015748646](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52015748646) at `51f94a6401869920b517aec19c734d147e547bf7` passed seven real migration assertions, five real PostgreSQL lifecycle tests/subtests, fourteen private web tests, static build and Chromium owner/manager administration. Regression stopped before executing tests due solely to Go test import ordering. [Corrective regression 52015976465](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52015976465) at `61a08501d572c715771e56aa28776441fb173d65` verified unchanged passing database and browser source except import order, then passed formatting, vet, startup build, 48 Go unit tests/subtests and 12 affected real dashboard/gateway integration tests/subtests. No successful qualification was repeated. [Original archive](https://github.com/abvhiael/420-integrated-v0.1/tree/4edbc35db1ca6071858c983a4db2b500ce6ba595/qualification/51f94a6401869920b517aec19c734d147e547bf7/grow-r05-administration) contains 26 manifest entries (including four parent-level entries and six formatting diagnostics); [corrective archive](https://github.com/abvhiael/420-integrated-v0.1/tree/b99583006bc7bd2c1e2f4bd0865e8710105c77e0/qualification/61a08501d572c715771e56aa28776441fb173d65/grow-r05-regression) contains 17 entries. Both were permanently archived and independently verified from Git objects by their archive jobs. Testnet provisioning remains deferred to GROW-R16; overall release NO_GO.
