# LIFTd R11 — Safety, fraud and operational controls

Repository implementation QUALIFIED (93/93 focused tests); merge and formal closure pending. Independent staffed operational acceptance remains NOT ACCEPTED, including the retained five SAFE gates under TN-0–TN-6. No public dispatch, payment or passenger admission is enabled.

- Operational incident and support reports use the retained SAFE coordinator, atomic duty queue and local durable audit outbox. The independent owner signs scoped staffing, delivery, worker and audit receipts. Delivery is never acknowledgment. Primary, backup and supervisor escalation is bounded, retries use stable keys and human acknowledgment requires a fresh authorized operator on the duty chain and a durable delivery.
- Independent safety owner: managed entrypoint, separate PostgreSQL database, Ed25519 request/nonce/release-bound receipt, independently provisioned Identity/session, policy, delivery and recovery authorities. No caller can create its own operator/approval policy. Policy binds exact command and case; distinct actor/approver accounts and current Identity contexts are mandatory for stop, recovery, protected evidence access, incident resolution and fraud release decisions.
- Fraud mutation and new-risk consumers share a per-trip transaction lock; a hold and its single appeal cannot extend the original deadline. Arrival/start, offer acceptance, new payment preparation/consent, review submission/approval and downstream Reputation publication respect the hold. Existing financial reconciliation and safe completion/cancellation remain separate. Existing canonical external Reputation moderation is not silently rewritten; held records are excluded from LIFTd's projection and new publication is denied.
- Incident evidence is AES-256-GCM encrypted with managed keys and case/actor/digest AAD; immutable rows, no public access, no plaintext in audit or command history; protected evidence reads require a separate fresh authorization and are audited. Existing incident/fraud retention protections remain.
- Persisted suspension is an additional durable guard on new trip, quote, dispatch, availability/offer and payment risk. It never replaces frozen external transport/Pay admission. Controlled restoration returns RESTORED_PAUSED only, with independently witnessed recovery proof, current staffed coverage, acknowledged critical cases and healthy recent workers. Isolated drill remains suspended; no live passenger or emergency service contact.
- Worker health and independent aggregate alerts cover dispatch, Notifications, Reputation and safety queue/audit. Actual managed provider credentials, staffed coverage, signed live recovery measurements, real deployment and independent evaluator decisions are external prerequisites; no operational acceptance is inferred from fixtures.


## Qualification evidence

R11 repository technical qualification passed with 93/93 focused tests (two independent safety-owner integration, 24 unit, 66 PostgreSQL integration/regression, one actual Reputation owner boundary). All four original CI archives and 17 enclosed SHA-256 checksums were independently verified and retained byte-for-byte. All five SAFE coordinator paths are wired, independent operator proofs and durable stop/controlled restoration are implemented, and bounded fraud holds, appeal/release, encrypted incident evidence and worker recovery paths are qualified. Existing independent LT-06/TN-0–TN-6 and deployment-bound SAFE decisions remain NOT ACCEPTED. Merge and formal closure pending owner authorization.

- [Qualified executable commit](https://github.com/abvhiael/420-integrated-v0.1/commit/0c5339cbcc89f5afb1ee0bc10c15f29d879f621b)
- [Dedicated qualification run](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50737561206)
- [Original archive manifest](qualification/r11/MANIFEST.json)
- 24 changed executable, schema, test and workflow inputs; documentation-only archival does not alter these inputs.
