# LIFTd R12 — privacy and security remediation

Repository implementation candidate; qualification and independent acceptance are not yet established.

| PT-06 finding | Repository disposition / operational boundary |
|---|---|
| PRIV-01 | Transactional primary erasure and independent pre-erasure journal; signed per-provider dispositions for declared backup, replica and downstream location data; restore preflight denies resurrection and conflicts with protected records. Actual complete deployment inventory and historical backups require independent review. |
| PRIV-02 | R08 independent vault and reviewer separation retained; managed vault signs nonce-bound proof responses, requires independent signed digest-bound malware verdict before upload or protected read, and denies expired or tampered scanner attestations; no vault, incident, support or financial record is deleted by location erasure. Independent malware/key custody/provider retention acceptance remains required. |
| PRIV-03 | Managed runtime schedules a distributed PostgreSQL singleton sweep with durable checkpoint, retry, receipt reconciliation, overdue and failure alerts. No public sweep endpoint. |
| PRIV-04 | Immutable legal holds and releases with independently signed distinct counsel/privacy approval, fresh Identity actor and exact case binding; existing incident, fraud, support and financial holds cannot be overridden. No statutory retention determination asserted. |
| PRIV-05 | Allowlisted aggregate telemetry only, no arbitrary event names, request bodies, URLs, identifiers or raw errors emitted by changed runtime; protected response remains no-store. External provider/APM/proxy log inventory and canary inspection remain independently required. |
| PRIV-06 | Independently dual-signed governance and retention policy required at runtime admission, pinned distinct owner and processor keys, provider agreement and escalation references. Actual signed PIA, contracts and cross-border determinations remain independent. |

Location-specific deletion requests remain PENDING_ERASURE until all corresponding declared processor receipts establish ERASED. HELD or invalid receipts never count as erasure. Subject access/export remains scoped to the requesting participant and redacted. The external journal is independently administered and not restored from the application backup. Production startup requires successful signed reconciliation before serving. This does not certify whole-account deletion or independently prove that every real processor is declared.

Existing LT/TN-0–TN-6 and privacy/vault/security gates remain unchanged; public admission stays disabled.
