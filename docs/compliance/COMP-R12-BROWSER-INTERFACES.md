# COMP-R12 — browser interfaces

Private console assets are embedded and served only by role-authorized Go handlers. Public guidance uses the existing informational transport API, shows its reviewed version/digest/expiry and never implies eligibility. The API currently collapses expired/withdrawn/unpublished results to unknown and does not expose review or effective-start dates; the UI explicitly reports these limits instead of inventing values. No new publication authority is granted.

Author and reviewer clear private state on expiry, detected revocation and page departure. Operator and auditor logout require independent provider revocation via operator-logout/auditor-logout; local clearing is not proof of provider logout. Auditor browser validates the existing digest framing (source ID, evidence ID, evidence digest, NUL separators), and exports only the server-redacted response. Independent case authorization and durable logging remain server-side. Production identity issuance and legal acceptance are separate.

Qualification and archival pending.
