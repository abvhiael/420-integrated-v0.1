-- R9 append-only independent authority revisions and refund allocation evidence.
CREATE TABLE bnb_economic_authority_revision (
 property_id uuid NOT NULL REFERENCES bnb_property(id) ON DELETE CASCADE,
 authority_kind text NOT NULL CHECK(authority_kind IN ('tax','pay')),
 revision bigint NOT NULL CHECK(revision>0),
 authority_reference text NOT NULL CHECK(length(authority_reference) BETWEEN 1 AND 200),
 decision text NOT NULL CHECK(decision IN ('allowed','revoked')),
 issuer text NOT NULL, proof_jti text NOT NULL,
 effective_at timestamptz NOT NULL, expires_at timestamptz NOT NULL,
 PRIMARY KEY(property_id,authority_kind,revision),
 UNIQUE(issuer,proof_jti), CHECK(expires_at>effective_at)
);
CREATE TABLE bnb_refund_allocation (
 pay_operation_id text PRIMARY KEY REFERENCES bnb_pay_disbursement(pay_operation_id) ON DELETE CASCADE,
 reservation_id uuid NOT NULL REFERENCES bnb_reservation(id) ON DELETE CASCADE,
 quote_sha256 text NOT NULL CHECK(length(quote_sha256)=64),
 allocations jsonb NOT NULL CHECK(jsonb_typeof(allocations)='object')
);
CREATE INDEX bnb_refund_allocation_reservation ON bnb_refund_allocation(reservation_id);
