-- PT-11: dedicated 2–8 seat authority, not the four-seat shared Classic schema.
CREATE TABLE IF NOT EXISTS bg_account_social.potopoly_rooms (
 id uuid PRIMARY KEY, host uuid NOT NULL REFERENCES bg_account_social.members(subject),
 visibility text NOT NULL CHECK(visibility IN ('public','private')),
 revision bigint NOT NULL CHECK(revision>=1),
 status text NOT NULL CHECK(status IN ('open','active','complete','cancelled')),
 document bytea NOT NULL CHECK(octet_length(document)<=4194304),
 digest bytea NOT NULL CHECK(octet_length(digest)=32),
 work_at timestamptz, updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX IF NOT EXISTS potopoly_discovery ON bg_account_social.potopoly_rooms(status,visibility,updated_at DESC);
CREATE INDEX IF NOT EXISTS potopoly_work ON bg_account_social.potopoly_rooms(work_at,id) WHERE work_at IS NOT NULL;
CREATE TABLE IF NOT EXISTS bg_account_social.potopoly_events (
 room_id uuid NOT NULL REFERENCES bg_account_social.potopoly_rooms(id),
 revision bigint NOT NULL CHECK(revision>=1), request_id uuid NOT NULL,
 subject uuid REFERENCES bg_account_social.members(subject),
 request_digest bytea NOT NULL CHECK(octet_length(request_digest)=32),
 before_digest bytea CHECK(before_digest IS NULL OR octet_length(before_digest)=32),
 after_digest bytea NOT NULL CHECK(octet_length(after_digest)=32),
 event bytea NOT NULL CHECK(octet_length(event)<=4194304),
 accepted_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(room_id,revision), UNIQUE(room_id,request_id)
);
