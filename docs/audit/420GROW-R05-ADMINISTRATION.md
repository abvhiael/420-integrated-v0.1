# GROW-R05 — Tenant, membership and facility administration
Implementation in progress; release remains NO_GO.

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
