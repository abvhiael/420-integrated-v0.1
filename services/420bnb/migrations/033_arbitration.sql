CREATE TABLE bnb_arbitration_case (
    chain_id bigint NOT NULL CHECK (chain_id>0),
    case_id text NOT NULL CHECK (case_id ~ '^0x[0-9a-f]{64}$'),
    reservation_id uuid NOT NULL REFERENCES bnb_reservation(id),
    observation jsonb NOT NULL,
    PRIMARY KEY(chain_id,case_id)
);
CREATE INDEX bnb_arbitration_reservation_idx ON bnb_arbitration_case(reservation_id);
CREATE TABLE bnb_arbitration_receipt (
    issuer text NOT NULL,
    jti text NOT NULL,
    reservation_id uuid NOT NULL REFERENCES bnb_reservation(id),
    case_id text NOT NULL,
    observation jsonb NOT NULL,
    PRIMARY KEY(issuer,jti)
);
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname='bnb_runtime') THEN
        GRANT SELECT,INSERT,UPDATE ON bnb_arbitration_case TO bnb_runtime;
        GRANT SELECT,INSERT ON bnb_arbitration_receipt TO bnb_runtime;
    END IF;
END $$;
