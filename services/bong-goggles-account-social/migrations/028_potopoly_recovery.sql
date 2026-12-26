-- PT-13 immutable exact-state checkpoints, including private engine state.
CREATE TABLE IF NOT EXISTS bg_account_social.potopoly_checkpoints (
 room_id uuid NOT NULL, revision bigint NOT NULL CHECK(revision>=1),
 match_id uuid, digest bytea NOT NULL CHECK(octet_length(digest)=32),
 encoding text NOT NULL CHECK(encoding IN ('raw','gzip')),
 snapshot bytea NOT NULL CHECK(octet_length(snapshot) BETWEEN 1 AND 4259840),
 roster jsonb NOT NULL CHECK(jsonb_typeof(roster)='array'),
 financial jsonb NOT NULL CHECK(jsonb_typeof(financial)='object'),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(room_id,revision),
 FOREIGN KEY(room_id,revision) REFERENCES bg_account_social.potopoly_events(room_id,revision)
);
CREATE INDEX IF NOT EXISTS potopoly_checkpoint_match ON bg_account_social.potopoly_checkpoints(match_id,revision);
-- Anchor existing rooms at their actual current revision, never fabricate history.
INSERT INTO bg_account_social.potopoly_checkpoints(room_id,revision,match_id,digest,encoding,snapshot,roster,financial)
 SELECT r.id,r.revision,NULLIF(convert_from(r.document,'UTF8')::jsonb->>'matchId','')::uuid,r.digest,'raw',r.document,convert_from(r.document,'UTF8')::jsonb->'seats','{"legacyAnchor":true}'::jsonb
 FROM bg_account_social.potopoly_rooms r JOIN bg_account_social.potopoly_events e ON e.room_id=r.id AND e.revision=r.revision AND e.after_digest=r.digest
 WHERE NOT EXISTS (SELECT 1 FROM bg_account_social.potopoly_checkpoints c WHERE c.room_id=r.id)
 ON CONFLICT DO NOTHING;
