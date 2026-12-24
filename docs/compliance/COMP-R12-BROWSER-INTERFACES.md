# COMP-R12 — browser interfaces

Private console assets are embedded and served only by role-authorized Go handlers. Public guidance uses the existing informational transport API, shows its reviewed version/digest/expiry and never implies eligibility. A separate browser projection preserves the existing cross-service wire format while returning independently verified effective-from, expiry, review date and approved publication reference. Expired/withdrawn/unpublished results remain unknown when the source cannot distinguish them. No new publication authority is granted.

Author and reviewer clear private state on expiry, detected revocation and page departure. Operator and auditor logout require independent provider revocation via operator-logout/auditor-logout; local clearing is not proof of provider logout. Auditor browser validates the existing digest framing (source ID, evidence ID, evidence digest, NUL separators), and exports only the server-redacted response. Independent case authorization and durable logging remain server-side. Production identity issuance and legal acceptance are separate.

Qualification and archival pending.

Signed candidate preparation is non-mutating; v2 signature binds the exact canonical candidate, prepared instant (90-second expiry), independent reviewer session and expected review revision. The external verifier must support the v2 intent; original v1 historical records remain unchanged. A durable halt acknowledgement is returned only after reading the committed halt row; the general serving gate remains closed after halt.
