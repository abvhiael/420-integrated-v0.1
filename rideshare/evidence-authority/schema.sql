-- Independently provisioned vault database. Do not apply to the LIFTd runtime database.
CREATE SCHEMA liftd_evidence;
REVOKE ALL ON SCHEMA liftd_evidence FROM PUBLIC;
CREATE TABLE liftd_evidence.documents (
 private_ref text PRIMARY KEY,
 binding jsonb NOT NULL,
 sha256 text NOT NULL CHECK(sha256 ~ '^[a-f0-9]{64}$'),
 size integer NOT NULL CHECK(size BETWEEN 1 AND 10485760),
 media_type text NOT NULL CHECK(media_type IN ('application/pdf','image/jpeg','image/png')),
 key_id text NOT NULL,
 iv bytea NOT NULL CHECK(octet_length(iv)=12),
 tag bytea NOT NULL CHECK(octet_length(tag)=16),
 ciphertext bytea NOT NULL,
 created_at bigint NOT NULL,
 revoked_at bigint,
 CHECK(octet_length(ciphertext)=size)
);
CREATE TABLE liftd_evidence.grants (
 grant_id text PRIMARY KEY,
 capability_digest text UNIQUE NOT NULL,
 operation text NOT NULL CHECK(operation IN ('upload','review')),
 binding jsonb NOT NULL,
 command_key text UNIQUE,
 private_ref text REFERENCES liftd_evidence.documents(private_ref),
 valid_until bigint NOT NULL,
 consumed_at bigint
);
CREATE TABLE liftd_evidence.audit (
 event_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 operation text NOT NULL CHECK(operation IN ('UPLOAD','REVIEW','REVOKE')),
 private_ref text NOT NULL REFERENCES liftd_evidence.documents(private_ref),
 binding jsonb NOT NULL,
 occurred_at bigint NOT NULL
);
REVOKE ALL ON ALL TABLES IN SCHEMA liftd_evidence FROM PUBLIC;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA liftd_evidence FROM PUBLIC;
-- The separate runtime role receives only USAGE, SELECT/INSERT and required UPDATE,
-- plus audit identity sequence USAGE. It must never own the schema or tables.
