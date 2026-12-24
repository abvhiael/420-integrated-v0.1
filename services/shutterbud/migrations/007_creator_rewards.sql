-- No historical normalized-byte digest is backfilled as original provenance.
ALTER TABLE shutterbud.post_images ADD COLUMN original_sha256 text CHECK(original_sha256 ~ '^[0-9a-f]{64}$'), ADD COLUMN normalized_sha256 text CHECK(normalized_sha256 ~ '^[0-9a-f]{64}$'), ADD CHECK((original_sha256 IS NULL)=(normalized_sha256 IS NULL));
ALTER TABLE shutterbud.visual_frames ADD COLUMN original_sha256 text CHECK(original_sha256 ~ '^[0-9a-f]{64}$'), ADD COLUMN normalized_sha256 text CHECK(normalized_sha256 ~ '^[0-9a-f]{64}$'), ADD CHECK((original_sha256 IS NULL)=(normalized_sha256 IS NULL));
CREATE TABLE shutterbud.reward_consent(
 subject text PRIMARY KEY REFERENCES shutterbud.profiles(subject),
 enabled boolean NOT NULL,revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
 changed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE shutterbud.reward_requests(
 root_kind text NOT NULL CHECK(root_kind IN ('post','visual')),
 publication_id uuid NOT NULL,subject text NOT NULL REFERENCES shutterbud.profiles(subject),
 source_key text UNIQUE NOT NULL CHECK(source_key ~ '^0x[0-9a-f]{64}$'),
 requested_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(root_kind,publication_id)
);
CREATE INDEX sb_reward_subject ON shutterbud.reward_requests(subject,publication_id,root_kind);
CREATE INDEX sb_reward_request_rate ON shutterbud.reward_requests(subject,requested_at);
