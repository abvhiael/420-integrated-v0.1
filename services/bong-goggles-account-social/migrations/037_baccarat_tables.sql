-- BAC-08 uses a dedicated table family to preserve the classic room seat constraints.
CREATE TABLE IF NOT EXISTS bg_account_social.bac_tables(
 id uuid PRIMARY KEY, host uuid NOT NULL REFERENCES bg_account_social.members(subject),
 visibility text NOT NULL CHECK(visibility IN ('public','private')),
 revision bigint NOT NULL CHECK(revision>0),
 state jsonb NOT NULL CHECK(jsonb_typeof(state)='object' AND octet_length(state::text)<1048576),
 due_at timestamptz, created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX IF NOT EXISTS bac_due ON bg_account_social.bac_tables(due_at,id) WHERE due_at IS NOT NULL;
CREATE TABLE IF NOT EXISTS bg_account_social.bac_requests(
 table_id uuid NOT NULL REFERENCES bg_account_social.bac_tables(id),
 subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 request_id uuid NOT NULL, fingerprint bytea NOT NULL CHECK(octet_length(fingerprint)=32),
 revision bigint NOT NULL CHECK(revision>0), PRIMARY KEY(table_id,subject,request_id)
);
CREATE TABLE IF NOT EXISTS bg_account_social.bac_rounds(
 table_id uuid NOT NULL REFERENCES bg_account_social.bac_tables(id),
 round_no bigint NOT NULL CHECK(round_no>0), result jsonb NOT NULL,
 settled_at timestamptz NOT NULL DEFAULT clock_timestamp(), PRIMARY KEY(table_id,round_no)
);
