# GROW-R05 — Tenant, membership and facility administration
Local administration qualification PASS; integration CLOSED; release remains NO_GO.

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


## GROW-R05 formal closeout — December 26, 2026

**CLOSED — qualified and merged.** [PR #1835](https://github.com/abvhiael/420-integrated-v0.1/pull/1835) merged at `7954b15f46a0f7091c7024b550a06fe2de669b6b`; exact PR head `1ac75e5e3f8ac2744a40f43766956034dab306c4`, main baseline `0a26427e19e6a295e48ea746c286e7165bb43263`, merge tree `778639ca0aaf8bbf856252b6b605a4a56bf7ddd5`. All 35 changed paths match the exact PR tree, with no concurrent main changes. All eight exact-source PR scope jobs passed; 117 pre-existing jobs were skipped without changing their executable bodies. No successful application qualification was repeated. The first regression attempt stopped at import ordering before tests; the corrective run retained the passing database/browser evidence and executed only outstanding regression checks.

[Permanent PR receipts](https://github.com/abvhiael/420-integrated-v0.1/tree/b6469d3161126d606a43bfde5ff487df3e616d56/qualification/1ac75e5e3f8ac2744a40f43766956034dab306c4/grow-r05-pr-closeout) — 9/9 SHA-256 entries independently verified, in addition to 43/43 initial and corrective qualification manifest entries (**52/52 total**). GROW-AUD-006 local implementation finding is closed; GROW-AUD-008 remains OPEN for R06/R09. GROW-R06 is next proposed, not initiated. Offline operator verification of certificate and central account remains required; no live provider, certificate issuance or central account provisioning is claimed. GROW-V2-16 and live testnet acceptance remain blocked; release disposition NO_GO.
