"""Ordered, transactional migrations. PostgreSQL DDL uses a separate owner."""
SCHEMA_VERSION=5
MIGRATIONS={
1: """
                CREATE TABLE IF NOT EXISTS idempotency (
                    k TEXT NOT NULL,
                    actor TEXT NOT NULL,
                    operation TEXT NOT NULL,
                    request_hash TEXT NOT NULL,
                    response_json TEXT NOT NULL,
                    created_at TEXT NOT NULL,
                    PRIMARY KEY(k, actor, operation)
                );
                CREATE TABLE IF NOT EXISTS preferences (
                    actor TEXT PRIMARY KEY,
                    payload_json TEXT NOT NULL,
                    updated_at TEXT NOT NULL
                );
                CREATE TABLE IF NOT EXISTS jobs (
                    job_id TEXT PRIMARY KEY,
                    kind TEXT NOT NULL,
                    payload_json TEXT NOT NULL,
                    state TEXT NOT NULL,
                    attempts INTEGER NOT NULL,
                    max_attempts INTEGER NOT NULL,
                    next_attempt_at TEXT NOT NULL,
                    last_error TEXT NOT NULL,
                    created_at TEXT NOT NULL,
                    updated_at TEXT NOT NULL
                );
                CREATE TABLE IF NOT EXISTS projection_blocks (
                    height INTEGER PRIMARY KEY,
                    block_hash TEXT NOT NULL UNIQUE,
                    parent_hash TEXT NOT NULL,
                    finalized INTEGER NOT NULL,
                    observed_at TEXT NOT NULL
                );
                CREATE TABLE IF NOT EXISTS feed_items (
                    media_asset_id TEXT PRIMARY KEY,
                    block_height INTEGER NOT NULL,
                    block_hash TEXT NOT NULL,
                    title TEXT NOT NULL,
                    creator_ref TEXT NOT NULL,
                    updated_at TEXT NOT NULL,
                    FOREIGN KEY(block_height) REFERENCES projection_blocks(height) ON DELETE CASCADE
                );
                """,
2: """
                CREATE TABLE IF NOT EXISTS media_sessions (
                    session_id TEXT PRIMARY KEY,
                    spec_json TEXT NOT NULL,
                    state TEXT NOT NULL,
                    desired_live INTEGER NOT NULL,
                    reconnect_attempts INTEGER NOT NULL,
                    last_error TEXT NOT NULL,
                    updated_at TEXT NOT NULL
                );
                """,
3: """
ALTER TABLE jobs ADD COLUMN lease_owner TEXT;
ALTER TABLE jobs ADD COLUMN lease_token TEXT;
ALTER TABLE jobs ADD COLUMN lease_until BIGINT;
CREATE INDEX jobs_due_idx ON jobs(state,next_attempt_at,job_id);
CREATE INDEX jobs_lease_idx ON jobs(state,lease_until);
CREATE INDEX feed_order_idx ON feed_items(block_height DESC,media_asset_id);
CREATE TABLE job_effects (
 job_id TEXT PRIMARY KEY REFERENCES jobs(job_id) ON DELETE CASCADE,
 effect_key TEXT NOT NULL UNIQUE,
 request_hash TEXT NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('PREPARED','CONFIRMED')),
 receipt_json TEXT,
 CHECK((state='CONFIRMED' AND receipt_json IS NOT NULL) OR (state='PREPARED' AND receipt_json IS NULL))
);
CREATE TABLE edge_nonces (
 nonce_hash TEXT PRIMARY KEY, expires_at BIGINT NOT NULL CHECK(expires_at>0)
);
CREATE INDEX edge_nonce_expiry_idx ON edge_nonces(expires_at);
CREATE TABLE dead_letters (
 job_id TEXT PRIMARY KEY REFERENCES jobs(job_id) ON DELETE CASCADE,
 reason TEXT NOT NULL, failed_at TEXT NOT NULL
);
""",
4: """
CREATE TABLE projection_events (
 height BIGINT NOT NULL REFERENCES projection_blocks(height) ON DELETE CASCADE,
 log_index BIGINT NOT NULL CHECK(log_index>=0),
 tx_hash TEXT NOT NULL,
 asset_id TEXT NOT NULL,
 payload_json TEXT NOT NULL,
 PRIMARY KEY(height,log_index)
);
CREATE INDEX projection_asset_history_idx ON projection_events(asset_id,height,log_index);
CREATE TABLE projection_state (
 k TEXT PRIMARY KEY,
 generation TEXT NOT NULL,
 needs_rebuild INTEGER NOT NULL CHECK(needs_rebuild IN (0,1))
);
CREATE TABLE feed_snapshots (
 snapshot_id TEXT PRIMARY KEY,
 expires_at BIGINT NOT NULL,
 source TEXT NOT NULL,
 payload_json TEXT NOT NULL
);
CREATE INDEX feed_snapshot_expiry_idx ON feed_snapshots(expires_at);
""",
5: """
CREATE TABLE relay_abuse_windows (
 scope TEXT NOT NULL, bucket TEXT NOT NULL, expires_at BIGINT NOT NULL CHECK(expires_at>0),
 used INTEGER NOT NULL CHECK(used>0),
 PRIMARY KEY(scope,bucket)
);
CREATE INDEX relay_abuse_expiry_idx ON relay_abuse_windows(expires_at);
"""
}
TABLES=("meta","idempotency","preferences","jobs","projection_blocks","feed_items","media_sessions","job_effects","dead_letters","edge_nonces","projection_events","projection_state","feed_snapshots","relay_abuse_windows")
COLUMNS={
"meta":("k","v"),
"idempotency":("k","actor","operation","request_hash","response_json","created_at"),
"preferences":("actor","payload_json","updated_at"),
"jobs":("job_id","kind","payload_json","state","attempts","max_attempts","next_attempt_at","last_error","created_at","updated_at","lease_owner","lease_token","lease_until"),
"projection_blocks":("height","block_hash","parent_hash","finalized","observed_at"),
"feed_items":("media_asset_id","block_height","block_hash","title","creator_ref","updated_at"),
"media_sessions":("session_id","spec_json","state","desired_live","reconnect_attempts","last_error","updated_at"),
"job_effects":("job_id","effect_key","request_hash","state","receipt_json"),
"dead_letters":("job_id","reason","failed_at"),
"edge_nonces":("nonce_hash","expires_at"),
"projection_events":("height","log_index","tx_hash","asset_id","payload_json"),
"projection_state":("k","generation","needs_rebuild"),
"feed_snapshots":("snapshot_id","expires_at","source","payload_json"),
"relay_abuse_windows":("scope","bucket","expires_at","used")
}
JOB_CHECK="""state IN ('PENDING','RETRY','RUNNING','DONE','FAILED','RECONCILE')
 AND attempts>=0 AND max_attempts BETWEEN 1 AND 10 AND attempts<=max_attempts
 AND ((state='RUNNING' AND lease_owner IS NOT NULL AND lease_token IS NOT NULL AND lease_until IS NOT NULL)
 OR (state<>'RUNNING' AND lease_owner IS NULL AND lease_token IS NULL AND lease_until IS NULL))"""
def statements(version,postgres):
    sql=MIGRATIONS[version]
    if postgres:sql=sql.replace("height INTEGER","height BIGINT")
    return [s.strip() for s in sql.split(";") if s.strip()]
