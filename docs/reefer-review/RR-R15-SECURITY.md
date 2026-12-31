# RR-R15 — Security, operational resilience and disaster recovery

**Status: CLOSED — repository/local qualification.** [Closure receipt](RR-R15-CLOSURE.md). Live and independent security acceptance remains open; no live deployment, distributed-control qualification or comprehensive independent vulnerability assessment is claimed.

## Threat model and boundaries

The application includes the Cloudflare public UI/edge, the single-instance Go runtime, canonical Wallet/Identity authorization, Rights and encrypted 420 Storage providers, separately authenticated Search/Notifications/Mail consumers, the reviewed RSS registry and external publishers, and owner-only durable state. Trust boundaries are browser-to-edge, edge-to-runtime, runtime-to-provider, provider callbacks, RSS egress, and operator access to local state/backup keys. Protect unpublished drafts, private revisions, moderation records, session credentials, storage keys, delivery records, source configuration and service availability. Untrusted browser/publisher inputs never confer authority. Preserve the existing canonical role and visibility checks; the operator is not an editorial authority merely by holding hosting credentials.

Retain RR-R03 session, RR-R04 durability, RR-R05 encrypted content, RR-R06 rights, RR-R07–10 restricted projection/delivery, RR-R11 RSS, RR-R12 moderation, RR-R13 ingress and RR-R14 browser evidence. Prior tests do not establish live network security. No external active probing is authorized by this package.

## Operational telemetry and recovery

- Runtime-owned API metrics: completed requests, errors, rate-limited responses, server errors, active requests and cumulative latency. Both news-only and integrated application API handlers share the runtime's counter object; public health routes, edge-denied requests and separately authenticated callbacks are not counted by these inner API metrics. Counters are process-local and reset on restart. Operator logs carry a JSON record per handled response with an allowlisted method, status and duration only. No raw path, query, headers, body or identity.
- Once per minute, the supervised runtime emits a JSON metrics/health snapshot to stderr. Critical dependency loss emits an error with an action; optional dependency loss emits a warning; recovery emits an info event. Repeated unchanged dependency states do not repeatedly alert. Cancellation stops the telemetry worker along with all other workers. Public health response contract remains unchanged.
- Default operator alert signals: at least 5 server errors among at least 10 requests and at least 5% error ratio in a minute; at least 10 rate-limited requests in a minute. Review dependency status, request volume and approved ingress capacity. These are review signals rather than automated traffic blocks or a paging-service integration. Tune with actual traffic once authorized.
- RSS operation logs use reviewed source ID, outcome, counts and retry schedule without raw remote error strings. An enabled source in pending/stale/backoff/circuit-open state keeps RSS dependency health degraded even when no request is due. Existing source health/checkpoint authorization and scheduler cadence remain authoritative.
- Configure the approved hosting log collector to retain access-controlled JSON records and route critical alerts to the operator; verify receipt and recovery on official hosted acceptance. No new service or subscription is provisioned. Existing readiness endpoint remains safe for liveness monitoring; a healthy response is not a proof of provider acceptance.

## Secrets and credential rotation

Maintain owner-controlled inventory of secret names, custodians, consumers, expiry/rotation cadence and emergency revocation procedures; never record values in this document or in logs. Scope Wallet/provider and callback credentials independently, use distinct edge ingress credential and backup key, and keep storage-encryption keys separate from backup keys. Validate replacement credentials in a local/approved staging configuration, quiesce writers when the deployment cannot support simultaneous key versions, update both ends of each binding in coordinated order, confirm health and scoped authority, then revoke the retired credential. For encryption keys, preserve old key material securely until all retained archives/objects remain decryptable or have undergone verified re-encryption; do not blindly rotate storage keys. On compromise, revoke and investigate, use the known-good deployment/backup recovery process, and independently review logs for unintended disclosure. No live credentials are read or changed in RR-R15.

## Recovery and resource controls

Use the existing encrypted backup command and RR-R04 documented quiescence, state labels, size limits, independent provider backups, restore-to-new-directory and activation procedure. Verify successful authenticated restore, permissions, schema validation, intact publication state, and service restart before switching active paths. Retain keys separately and keep tested offline copies. Establish live RPO/RTO with the operator and independently rehearse mounted-disk restoration; do not infer live recoverability from local tests. Single-instance local persistent state remains the only approved topology. Resource tests retain the bounded peer budgets, request/body limits, store locking, retry/backoff, concurrent state updates, graceful shutdown and restart recovery. Distributed edge abuse controls must be configured and verified on the approved Cloudflare/hosting environment before live integrated release; process-local budgets are not distributed enforcement. Do not add paid infrastructure or silently qualify multi-instance operation.

## Acceptance register

| Boundary | Repository qualification / evidence | Live/independent requirement |
|---|---|---|
| Identity, authorization, confidentiality | Retained RR-R03–06/R12 exact-source evidence; affected middleware regressions | Independent review of deployed identities, privileges and confidentiality |
| Browser and ingress | RR-R13/R14 retained; affected response/ingress tests | Official hostname/TLS/edge configuration, independent browser/security review |
| RSS source policy | RR-7/RR-R11 retained; existing source validation, backoff and recovery qualification | Review enabled source policy and production egress configuration |
| Abuse/resource controls | Existing bounded peer budget and process-local limits; telemetry and runtime tests | Verify account-level distributed ingress rules and alert routing, owner-approved capacity |
| Secrets | Rotation requirements above; existing fail-closed config | Actual secret inventory, custody, rotation and revocation rehearsal |
| Logs/metrics/alerts | PASS — five new operational tests and affected race-enabled regressions | Confirm collector access, delivery, retention and operator response |
| Backup and recovery | Existing encrypted backup and durable-state recovery tests; affected operational tests | Mounted-state restore and remote-provider recovery, measured RPO/RTO |
| Overall security acceptance | PASS — exact qualified source merged and evidence independently verified | Independent security assessment prior to official testnet acceptance |

This register does not replace the canonical roadmap or claim production readiness, a comprehensive vulnerability scan, or live distributed-control qualification.

Repository acceptance evidence: [qualification run 53054616755](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53054616755), 42 passing test/subtest entries, including five new RR-R15 tests, no detected race failure; [independent archive verification 53054779909](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53054779909). The live/independent requirements in the right column are retained as explicit release gates, not passed checks.
