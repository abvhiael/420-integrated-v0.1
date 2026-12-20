-- Apply using the independent authority administrator, NOT the LIFTd runtime.
CREATE SCHEMA IF NOT EXISTS liftd_authority;
CREATE TABLE IF NOT EXISTS liftd_authority.session_grants (
 subject text NOT NULL,
 account_id text NOT NULL CHECK (account_id=subject),
 session_id text NOT NULL,
 source_binding text NOT NULL CHECK (source_binding ~ '^[a-f0-9]{64}$'),
 recovery_epoch bigint NOT NULL CHECK(recovery_epoch>=0),
 token_digest text NOT NULL CHECK(token_digest ~ '^[a-f0-9]{64}$'),
 grants jsonb NOT NULL CHECK(jsonb_typeof(grants)='array' AND jsonb_array_length(grants)<=32),
 approval_ref text NOT NULL CHECK(length(approval_ref) BETWEEN 1 AND 128),
 expires_at timestamptz NOT NULL,
 revoked_at timestamptz,
 PRIMARY KEY(subject,account_id,session_id,source_binding,recovery_epoch,token_digest)
);
REVOKE ALL ON SCHEMA liftd_authority FROM PUBLIC;
REVOKE ALL ON liftd_authority.session_grants FROM PUBLIC;
-- Administrator grants USAGE on schema and SELECT on this table to the
-- separate liftd_authority_* signer role. No runtime write privilege.
