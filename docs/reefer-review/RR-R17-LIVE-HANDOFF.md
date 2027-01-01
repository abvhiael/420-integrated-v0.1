# RR-R17 — Definitive live-testnet handoff register

**Checkpoint A closed — repository release only.** [Formal integration receipt](RR-R17-CLOSURE.md). Pinned pre-testnet release: `b3591f87703674e25aae94eb075b856d0663ff00`. This is not a deployed official-network release. Official public testnet manifest absent; all live entries NOT RUN. No paid infrastructure authorized. See [release register](RR-R17-RELEASE.json) and [runbook](RR-R17-RUNBOOK.md).

| Gate | Responsible role | Required evidence |
| --- | --- | --- |
| R18 official network | Network owner | Official manifest, approved chain/genesis/registry/service identities; exact application release, config digest, deployed provider versions; runtime network admission reconciled |
| R18 hosting | Hosting owner | Approved one-instance durable mount, exact Render/Cloudflare deployments, TLS/origin, credential scope, live health, preserved preview and rollback IDs |
| R18 Identity | Wallet/Identity owner | Official finalized Identity/Names binding, Wallet origin/chain and app-scoped sessions |
| R18 Rights | Rights/Registry owner | Official Registry/Router, dependency bindings and provenance/finality |
| R18 Storage | Storage owner | Actual encrypted owner-scoped provider, separate key/retention custody |
| R18 Search | Search/Indexer owner | Authenticated consumer and official Indexer finality/reorg |
| R18 Notifications | Notifications owner | Approved provider identity/version, consent and source authority |
| R18 420Mail | Mail owner | Internal provider identity/version, sender and recipient admission; no external SMTP/newsletters |
| R19 publishing/privacy | ReeferReview + providers | Actual authorization and denials, Rights assertion, Storage roundtrip, visibility, revision/moderation/withdrawal |
| R19 delivery | Provider owners | Public-only Search, sharing, consented notification/internal mail receipts, deduplication and recovery |
| R19 operations | Hosting/security owner | RSS, graceful shutdown, restart/idempotency, dependency recovery, browser/accessibility, hosted alerts and distributed abuse controls |
| R19 recovery | Runtime + provider owners | Mounted-state and remote-provider restore, backup custody, measured RPO/RTO, rollback |
| R20 acceptance | Independent reviewer + owner | Independent deployed security review, credential inventory/rotation, findings resolved, reviewed live evidence, exact release and acceptance |

Six dependencies require approved official manifest entries with name, serviceId, endpoint, healthUrl, version, deploymentId. ReeferReview requires serviceUrl, readyUrl and deploymentId. Bind release SHA, manifest SHA-256, configuration SHA-256 and chain ID to each receipt. Use RR-R16 v2 reviewed evidence package and manual validator after authorized live execution; validation does not authenticate self-reported observations or replace independent review. Required journey identifiers: identity_authorization, rights_assertion, storage_roundtrip, public_search_projection, notification_delivery, mail_delivery, private_visibility_negative, dependency_failure_recovery, restart_idempotency. Also networkIdentity, deploymentIdentity, restartRecovery and privacyBoundary. Retain unique non-secret JSON observations and checksums.

R18 requires official network and owner-approved infrastructure. R19 qualifies actual interactions. R20 resolves findings and closes Checkpoint B only with independent live acceptance. Genesis admission and production release remain separate. The free news preview is not evidence of integrated testnet deployment.
