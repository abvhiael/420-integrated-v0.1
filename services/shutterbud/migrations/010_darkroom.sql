-- SB-13: private non-destructive editing; immutable original and baseline.
CREATE TABLE shutterbud.darkroom_drafts(
 id uuid PRIMARY KEY,
 owner text NOT NULL REFERENCES shutterbud.profiles(subject),
 source_mime text NOT NULL CHECK(source_mime IN ('image/png','image/jpeg','video/webm')),
 source_bytes bytea NOT NULL CHECK(octet_length(source_bytes) BETWEEN 1 AND 12582912),
 source_sha256 text NOT NULL CHECK(source_sha256 ~ '^[0-9a-f]{64}$'),
 baseline bytea NOT NULL CHECK(octet_length(baseline) BETWEEN 1 AND 12582912),
 baseline_sha256 text NOT NULL CHECK(baseline_sha256 ~ '^[0-9a-f]{64}$'),
 source_duration int NOT NULL CHECK(source_duration BETWEEN 0 AND 60000),
 source_captions text NOT NULL CHECK(char_length(source_captions)<=6000),
 recipe jsonb NOT NULL CHECK(jsonb_typeof(recipe)='object' AND octet_length(recipe::text)<=4096),
 rendition bytea NOT NULL CHECK(octet_length(rendition) BETWEEN 1 AND 12582912),
 rendition_sha256 text NOT NULL CHECK(rendition_sha256 ~ '^[0-9a-f]{64}$'),
 cover bytea CHECK(octet_length(cover) BETWEEN 1 AND 2097152),
 duration_ms int NOT NULL CHECK(duration_ms BETWEEN 0 AND 60000),
 captions text NOT NULL CHECK(char_length(captions)<=6000),
 revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK((source_mime='video/webm' AND source_duration>0 AND duration_ms>0 AND source_captions<>'' AND captions<>'' AND cover IS NOT NULL)
 OR (source_mime<>'video/webm' AND source_duration=0 AND duration_ms=0 AND source_captions='' AND captions='' AND cover IS NULL AND octet_length(source_bytes)<=2097152 AND octet_length(baseline)<=2097152 AND octet_length(rendition)<=2097152))
);
CREATE INDEX sb_darkroom_owner ON shutterbud.darkroom_drafts(owner,updated_at DESC,id);
