-- Per-namespace normalized encrypted records; legacy namespace header and receipt FKs remain.
CREATE TABLE IF NOT EXISTS hz_runtime_record (
 namespace text NOT NULL REFERENCES hz_runtime_state(namespace),
 collection text NOT NULL CHECK(collection IN ('jobs','workspace.projects','workspace.deletedProjectIds','workspace.exports','publication.attempts','community.follows','community.favorites','community.playlists','community.shares','community.blocks','community.mutes','community.reports','community.preferences','community.sequence','charts.events','awards.nominationKeys','awards.voteKeys','awards.accepted','awards.audit','awardDomain.programs','awardDomain.seasons','awardDomain.categories','awardDomain.policies','awardDomain.nominations','awardDomain.ballots','awardDomain.votes','awardDomain.results','awardDomain.badges','prizes.schedules','prizes.records','prizes.keys','prizes.reserve','compute.quotes','compute.bindings')),
 record_key text NOT NULL CHECK(record_key ~ '^[0-9a-f]{64}$'),
 position bigint NOT NULL CHECK(position>=0),
 payload bytea NOT NULL CHECK(octet_length(payload) BETWEEN 29 AND 33554460),
 uniqueness_key text CHECK(uniqueness_key ~ '^[0-9a-f]{64}$'),
 PRIMARY KEY(namespace,collection,record_key),
 CHECK(uniqueness_key IS NULL OR collection='jobs')
);
CREATE UNIQUE INDEX IF NOT EXISTS hz_runtime_job_request_unique
 ON hz_runtime_record(namespace,collection,uniqueness_key) WHERE uniqueness_key IS NOT NULL;
CREATE INDEX IF NOT EXISTS hz_runtime_record_order ON hz_runtime_record(namespace,collection,position);
CREATE TABLE IF NOT EXISTS hz_runtime_projection (
 namespace text NOT NULL REFERENCES hz_runtime_state(namespace),
 collection text NOT NULL CHECK(collection='charts.history'),
 record_key text NOT NULL CHECK(record_key ~ '^[0-9a-f]{64}$'),
 position bigint NOT NULL CHECK(position>=0),
 payload bytea NOT NULL CHECK(octet_length(payload) BETWEEN 29 AND 33554460),
 uniqueness_key text CHECK(uniqueness_key IS NULL),
 PRIMARY KEY(namespace,collection,record_key)
);
CREATE INDEX IF NOT EXISTS hz_runtime_projection_order ON hz_runtime_projection(namespace,collection,position);
CREATE INDEX IF NOT EXISTS hz_runtime_effect_recovery_order
 ON hz_runtime_receipt(namespace,updated_at,request_key) WHERE state='IN_DOUBT';
