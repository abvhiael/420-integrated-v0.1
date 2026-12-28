# CA-10 — Authenticated Canasta production activation

**Disposition: DEFERRED / NOT QUALIFIED — 2026-12-27. Full BC-17 closure remains pending.**

The assignment expressly permits deferral until the shared Neon operational readiness work resumes after New Year. Resume no earlier than 2027-01-01 and only after actual recovery of approved shared database connectivity and operational authority is established. The date alone is not proof of readiness. This disposition is consistent with [GO-10](GO-10-PUBLICATION.md), [SP-10](SP-10-PRODUCTION.md) and [FH-08](FH-08-PRODUCTION.md). The existing [shared Neon evidence](GO-10-QUALIFICATION.json) records HTTP 402 / compute-start 423 and quota exhaustion, with the last recorded connectivity check on 2026-12-21. No new Neon probe is claimed or required for this authorized deferral.

## Preserved local production

[CA-09](CA-09-PRODUCTION.md) is closed. The exact qualified package 17988801965 was published without rebuilding; production deployment `8c839c99-bd23-47db-8405-1ca354312b09`, [run 52141887650](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52141887650), [archive](../../../qualification/ca09/run-52141887650/), 50/50 independent archive checksums. [Play local Canasta](https://bonggoggles.420integrated.org/games/canasta/play/). No new database, deployment, migration, billing action, configuration change or test run is authorized by this deferral record.

The existing gateway rejects `SOCIAL420_CANASTA_MODE=production`; restricted-acceptance requires restricted rooms and must not be used as a production bypass. The published online route remains locked. Preserve these controls until the release authority, backend and frontend gates are explicitly implemented and qualified. Existing migration/runtime database credentials remain separate; never record DSNs or secrets in evidence.

## Resumption acceptance register

| Stage | Disposition | Required evidence |
|---|---|---|
| CA-10.1 — Neon production readiness | DEFERRED / NOT QUALIFIED | Reuse approved shared database authority, reconcile schema and migrations 028 and 030 (preserve 029 and all shared dependencies), apply only authorized least-privilege grants, prove negative privileges, TLS certificate verification, SCRAM where applicable, transaction durability, backup/restore and actual connectivity. No separate database without established architectural requirement. |
| CA-10.2 — Render deployment | DEFERRED / NOT QUALIFIED | Implement and qualify explicit production activation, coordinated deployment of the exact qualified shared service, health/readiness, version identity, DB access, logging, resource constraints, recovery and rollback; maintain fail-closed public online route until authorized. |
| CA-10.3 — Live authenticated qualification | DEFERRED / NOT QUALIFIED | All production scenarios below; authenticated real services and persistent authority, not simulated success. |
| CA-10.4 — Final BC-17 closeout | DEFERRED / NOT QUALIFIED | Independently verify CA-01–CA-10 archives, exact final production release, approved residual limitations, final release manifest, verified merge and formal closure. |

| Production scenario | Required | Current disposition |
|---|---|---|
| Two authenticated human players | PASS | Not run in production |
| Three authenticated human players | PASS | Not run in production |
| Four authenticated human players | PASS | Not run in production |
| Mixed human/computer matches | PASS | Not run in production |
| Friend invitation | PASS | Not run in production |
| Private room authorization | PASS | Not run in production |
| Room chat and moderation | PASS | Not run in production |
| Partner permission requests | PASS | Not run in production |
| Large discard-pile capture | PASS | Not run in production |
| Match history | PASS | Not run in production |
| Statistics | PASS | Not run in production |
| Rematches | PASS | Not run in production |
| Network reconnection | PASS | Not run in production |
| Service restart recovery | PASS | Not run in production |
| Authoritative final scores | PASS | Not run in production |

The restricted [CA-06](CA-06-SOCIAL.md) acceptance is preserved: broader individual achievement thresholds, multi-profile multiplayer statistics and the 100-match Master threshold have not been exhaustively qualified. Complete these before production qualification; do not classify this deferral as a waiver or completed production functionality. Existing engine, AI, security, responsive, persistence and CA-09 wallet-free evidence is reused only where source/dependency applicability is verified.

## Evidence custody

Baseline `78e8b693b0a8fb09643cc07dd76919f57ab74024`. [Machine-readable deferral and resumption register](https://github.com/abvhiael/420-integrated-v0.1/blob/5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6/qualification/ca10/DEFERRAL.json) inventories nine existing CA-01–CA-09 archive trees, 573 tracked files, their manifest blob identities and the current activation/schema/source pins. This is an exact Git-object inventory, not a new independent SHA-256 rehash of every archived file. Preserve the original qualification receipts and unsuccessful historical attempts. Final comprehensive archive verification remains CA-10.4.

No application tests, deployment rehearsals or unrelated workflow runs are necessary to record the authorized deferral. **CA-10 is open/deferred; BC-17 is not formally closed.**
