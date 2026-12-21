# LIFTd R12 — privacy and security remediation

Repository technical qualification passed on 2026-12-21. Independent operational acceptance remains NOT ACCEPTED. Repository remediation formally CLOSED on 2026-12-21.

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

## Exact qualification and security evidence

R12 repository technical qualification passed with 114/114 focused tests (26 unit, nine PostgreSQL regression, two independent privacy-owner/financial, five independent vault, 67 mobile and five Location Go). The 35 unaffected initial passes are retained. Both mobile JavaScript platform exports and the pinned Location executable build passed. Eight original CI archives and 29 enclosed SHA-256 checksums independently verified, archived byte-for-byte and checked against Git blob identities; all 27 changed qualified inputs remain intact. Backend npm audit reports zero vulnerabilities. Mobile audit decreased from 30 dependency findings (one critical, five high) to 17 (16 moderate, one low), with zero critical/high; residual legacy glob and minimatch advisories remain open for existing independent review. Location Go 1.26.12 source audit reports zero advisories after 39 reachable findings under Go 1.23.12. Existing independent PT-06 and testnet acceptance remain NOT ACCEPTED; **R12 CLOSED (2026-12-21):** owner-authorized merge and formal closure; repository technical acceptance satisfied. All 27 qualified changed inputs and eight original ZIP archives match the verified manifest byte-for-byte; all 29 previously verified internal checksums and 114 passing results are retained. Main remained at the qualified baseline; no concurrent changes to reconcile. No additional qualification run is required for this documentation-only closure. Existing independent operational acceptance and the 17 residual low/moderate mobile dependency findings remain on the existing testnet security review; no production risk acceptance or public admission is asserted.

- [Initial qualification](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50742031545): 35 unaffected passes; initial restore and vault role fixture failures and dependency findings retained as historical results, not counted as passes.
- [Corrected qualification](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50742758146): privacy-owner tests use actual isolated PostgreSQL databases and pre-erasure dump/restore; vault-owner tests use actual independent HTTP and PostgreSQL; 67 mobile tests and both JavaScript platform exports; resolved lock and package blob IDs match final repository bytes.
- [Patched Location toolchain](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50743654070): five focused tests, Go 1.26.12 executable and zero findings from repeat source audit. Use `bash rideshare/scripts/build-location.sh /absolute/output/path` for the Location release binary; the shared module baseline is unchanged.
- [Original archive-only transfer](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50744293049) performed only ZIP download, checksum verification and branch commit; no tests or builds. [Permanent manifest](qualification/r12/MANIFEST.json).

## Residual dependency disposition

The mobile audit's 17 remaining entries comprise 16 moderate legacy glob-related entries (GHSA-c6wh-w8c3-cv3g, glob 7.2.3 in React Native/codegen and related build-tool chains) and one low minimatch entry (GHSA-3924-r96c-gp9w, 11.0.8). The legacy dependency remains pinned rather than forcing incompatible Expo or React Native major changes outside R12. Both are recorded as unresolved in the independent security review; no claim of zero mobile vulnerabilities, formal risk acceptance or native device qualification. Native assembly and existing device gates remain R13. Do not admit public deployment until existing security/privacy decisions are satisfied.

## Independent acceptance evidence handoff (unsigned)

| Finding | Repository witness | Existing independent decision/evidence required |
|---|---|---|
| PRIV-01 | Actual pre-erasure backup restore, non-resurrection, signed processor receipts, retained financial/evidence records | Privacy + infrastructure: complete real copy inventory, real signed deletion/disposition receipts, deployed restore verification |
| PRIV-02 | Actual separate encrypted vault owner, signed nonce/digest proof, scanner fail-closed fixtures, review scope/revocation | Vault + security/privacy: deployed independent scanner, key custody, permitted/denied transcripts and immutable reviewer decisions |
| PRIV-03 | Durable trusted scheduler, retry/restart, singleton, failure and overdue alert evidence | Privacy operations: production schedule, delivery receipts, outage/recovery and SLA evidence |
| PRIV-04 | Dual-signed hold/release, concurrent hold/erase, financial immutable boundary | Counsel + privacy: jurisdiction-specific signed schedule, appeal and exception decisions |
| PRIV-05 | Allowlisted telemetry, no-store/private-output and canary/adversarial checks | Security + observability: real proxy/APM/provider/backup logs and deployed canary inventory |
| PRIV-06 | Signed governance and policy admission, distinct keys and processor register enforcement | Privacy/legal: signed PIA, controller/processor roles, agreements, data classification, cross-border and notices, incident protocols, residual dependency risk decisions |

Fixture issuer keys and controlled downstream services establish executable boundaries, not independent signatures for actual service. This is the preparation of existing PT-06/TN review evidence, not a new gate.
