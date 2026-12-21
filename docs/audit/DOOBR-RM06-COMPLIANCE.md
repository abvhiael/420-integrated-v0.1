# DOOBR-RM06 — 420Compliance integration
Status: CLOSED — repository-qualified, synthetic only; effective on integration into main.
Candidate: 80776ffb9cc3ae45d942f9921c998cbe7450da8f

## Implementation
The C05.1 canonical Compliance handler exposes POST /api/v1/doobr/decision. Its unsigned evaluation is not execution authority. RM06 evaluates reviewed signed policy through the existing evaluator, checks current publication fence before and after evaluation/signing, requires independently configured operational, stage and recovery gates, and emits a 15-second maximum Ed25519-signed challenge/request-bound receipt using the pinned independent signer. Missing providers, stale publication, revoked trust, wrong audience, absent legal approval, mismatched scope or evidence, and uncertain recovery fail closed. Recovery carries sale_halted and cannot resume sale.

DOOBr verifies a current independently root-signed key inventory and digest pin, exact receipt request, audience/environment/domain/jurisdiction, issuer, sequence/epoch, evidence and freshness, using two independently challenged decisions. It accepts no caller-supplied boolean as Compliance authority. The server-owned connector is configured through DOOBR_COMPLIANCE_CONFIGURATION; unconfigured connectors cannot authorize operations. All public regulated routes remain disabled.

Migration 0015 installs owner-controlled default BLOCKED mode, immutable tenant-scoped receipts, atomic publication highwater and same-transaction action/revision binding triggers. It also checks command/receipt correspondence and rejects orphan mutation receipts. Existing independent identity, licensing, payment, custody, geofence and local suspension checks remain. Explicit SYNTHETIC mode is limited to named CI databases/logins and cannot be used by operational composition. SQL consistency enforcement complements trusted server-side signature verification; arbitrary privileged database access is outside the trusted-runtime boundary.

Admission, generic commands, offer/assign/decline/release/match, custody, recovery, tracking grant/sample and navigation use the scoped gate. Mobile replay remains informational only; location revocation is a local privacy veto, not authorization. API/operator/alternate entry labels are assigned by server composition, not client input. Worker and disabled/private routes retain their restrictions.

## Qualification
- Initial run 50913655034: 10 Go top-level tests (34 nested cases) and 4 Python cryptographic/cross-language tests passed. Migration setup failed on a malformed SQL literal.
- Correction 5593ce54cf19a8158def42b103a93573609b48ff repaired SQL and isolated the retry, with no changes to the successful Go or cryptographic implementation.
- Run 50914782254: 11 PostgreSQL lifecycle cases, 12 runtime cases, 5 mobile replay cases and 4 transition-authority cases passed.
- Run 50915283335: 7 historical PostgreSQL cases directly affected by explicit synthetic-mode fixture changes passed.
- Total: 53 distinct top-level passing cases, plus 34 nested Go cases. PostgreSQL migration chain 17, TLS verify-full and SCRAM channel binding. Actual Go-signed vector verified by Python. Remote authorities use signed synthetic fixtures.
- Evidence: doobr-rm06-evidence/manifest.json and three selected log extracts. Exact workflow SHA and blob IDs recorded. No passing Go or crypto suite restarted.

## Operational acceptance
No real authority activation or regulated operation is approved. Actual independently approved resolver, operational gate, stage/recovery provider, signer and trust publication, deployment credentials, live legal and independent approvals remain required. The handler requires these interfaces; the tests do not establish their production deployment. Preserve all prior approval gates. Product owner authorized merge and formal pre-testnet closure on 2026-12-21.

## Formal closeout — 2026-12-21

**CLOSED for pre-testnet repository scope, effective on integration into main.** The 53 distinct passing tests and 34 nested Go cases are retained with the initial migration failure and correction explicitly documented. Three original log extracts and six source pins verified against the immutable archive. No new test execution requested or required for this administrative integration. Original archive commit: 8bc57f73ed4b847030b938fbe7c26630fc28348c. Pre-merge main: f40cacc6ee067b7d528dbcf44cb8fd19274d0714. Two intervening Mahjong documentation/evidence commits preserved; DOOBr, shared services and Go dependency roots unchanged from the reconciled implementation baseline. Main branch metadata reports unprotected; repository qualification ruleset 26166695 disabled. No protection or ruleset changed. Non-forced integration preserves both parent histories. Existing operational acceptance obligations, canonical authority boundaries and regulated-route disablement remain unchanged. RM07 is the next remediation stage.
