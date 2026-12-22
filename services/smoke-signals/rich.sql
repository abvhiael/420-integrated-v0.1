-- SS-07 restricted-acceptance content store. Not canonical 420Storage.
CREATE TABLE IF NOT EXISTS smoke_signals.rich_content(
 publication_id uuid PRIMARY KEY REFERENCES smoke_signals.publications(id),
 title text NOT NULL DEFAULT '' CHECK(char_length(title)<=160),
 article text NOT NULL DEFAULT '' CHECK(char_length(article)<=30000),
 warning text NOT NULL DEFAULT '' CHECK(char_length(warning)<=200),
 poll_options text[] NOT NULL DEFAULT '{}' CHECK(cardinality(poll_options) IN (0,2,3,4)),
 poll_seconds int NOT NULL DEFAULT 0 CHECK(poll_seconds=0 OR poll_seconds BETWEEN 60 AND 604800)
);
CREATE TABLE IF NOT EXISTS smoke_signals.rich_uploads(
 id uuid PRIMARY KEY, publication_id uuid NOT NULL REFERENCES smoke_signals.publications(id),
 mime text NOT NULL CHECK(mime IN ('image/png','image/jpeg','image/gif','video/mp4')),
 expected_size int NOT NULL CHECK(expected_size BETWEEN 1 AND 12582912),
 expected_sha text NOT NULL CHECK(expected_sha ~ '^[0-9a-f]{64}$'),
 alt text NOT NULL CHECK(char_length(alt) BETWEEN 1 AND 500),
 received bytea NOT NULL DEFAULT ''::bytea,
 content bytea, thumbnail bytea, content_sha text, thumbnail_sha text,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK(octet_length(received)<=expected_size),
 CHECK(content IS NULL OR (octet_length(content)<=12582912 AND thumbnail IS NOT NULL AND octet_length(thumbnail)<=2097152 AND content_sha IS NOT NULL AND thumbnail_sha IS NOT NULL AND content_sha ~ '^[0-9a-f]{64}))
);
CREATE INDEX IF NOT EXISTS ss_rich_upload_publication ON smoke_signals.rich_uploads(publication_id,created_at,id);
CREATE TABLE IF NOT EXISTS smoke_signals.poll_votes(
 publication_id uuid NOT NULL REFERENCES smoke_signals.rich_content(publication_id),
 voter text NOT NULL REFERENCES smoke_signals.profiles(subject),
 choice int NOT NULL CHECK(choice BETWEEN 0 AND 3),
 PRIMARY KEY(publication_id,voter)
);
-- Publication deletion (including terminal profile deletion) erases bytes,
-- article body, warning and votes in the same committed transaction.
CREATE OR REPLACE FUNCTION smoke_signals.erase_rich_publication()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN
 IF NEW.state='deleted' AND OLD.state<>'deleted' THEN
 DELETE FROM smoke_signals.poll_votes WHERE publication_id=NEW.id;
 DELETE FROM smoke_signals.rich_uploads WHERE publication_id=NEW.id;
 DELETE FROM smoke_signals.rich_content WHERE publication_id=NEW.id;
 END IF; RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS ss_erase_rich_publication ON smoke_signals.publications;
CREATE TRIGGER ss_erase_rich_publication AFTER UPDATE OF state ON smoke_signals.publications FOR EACH ROW EXECUTE FUNCTION smoke_signals.erase_rich_publication();
CREATE OR REPLACE FUNCTION smoke_signals.erase_rich_voter()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN IF NEW.status='deleted' AND OLD.status<>'deleted' THEN DELETE FROM smoke_signals.poll_votes WHERE voter=NEW.subject; END IF; RETURN NEW; END $$;
DROP TRIGGER IF EXISTS ss_erase_rich_voter ON smoke_signals.profiles;
CREATE TRIGGER ss_erase_rich_voter AFTER UPDATE OF status ON smoke_signals.profiles FOR EACH ROW EXECUTE FUNCTION smoke_signals.erase_rich_voter();
-- Existing publications are not truncated. Every newly written text part
-- must obey the revised 420 Unicode code-point boundary.
CREATE OR REPLACE FUNCTION smoke_signals.check_smoke_length()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN
 IF TG_OP='INSERT' OR NEW.parts IS DISTINCT FROM OLD.parts THEN
 IF EXISTS(SELECT 1 FROM unnest(NEW.parts) p(body) WHERE char_length(body)>420) THEN RAISE EXCEPTION 'smoke length exceeded' USING ERRCODE='23514'; END IF;
 END IF; RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS ss_check_smoke_length ON smoke_signals.publications;
CREATE TRIGGER ss_check_smoke_length BEFORE INSERT OR UPDATE OF parts ON smoke_signals.publications FOR EACH ROW EXECUTE FUNCTION smoke_signals.check_smoke_length();
 AND thumbnail_sha ~ '^[0-9a-f]{64}))
);
CREATE INDEX IF NOT EXISTS ss_rich_upload_publication ON smoke_signals.rich_uploads(publication_id,created_at,id);
CREATE TABLE IF NOT EXISTS smoke_signals.poll_votes(
 publication_id uuid NOT NULL REFERENCES smoke_signals.rich_content(publication_id),
 voter text NOT NULL REFERENCES smoke_signals.profiles(subject),
 choice int NOT NULL CHECK(choice BETWEEN 0 AND 3),
 PRIMARY KEY(publication_id,voter)
);
-- Publication deletion (including terminal profile deletion) erases bytes,
-- article body, warning and votes in the same committed transaction.
CREATE OR REPLACE FUNCTION smoke_signals.erase_rich_publication()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN
 IF NEW.state='deleted' AND OLD.state<>'deleted' THEN
 DELETE FROM smoke_signals.poll_votes WHERE publication_id=NEW.id;
 DELETE FROM smoke_signals.rich_uploads WHERE publication_id=NEW.id;
 DELETE FROM smoke_signals.rich_content WHERE publication_id=NEW.id;
 END IF; RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS ss_erase_rich_publication ON smoke_signals.publications;
CREATE TRIGGER ss_erase_rich_publication AFTER UPDATE OF state ON smoke_signals.publications FOR EACH ROW EXECUTE FUNCTION smoke_signals.erase_rich_publication();
CREATE OR REPLACE FUNCTION smoke_signals.erase_rich_voter()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN IF NEW.status='deleted' AND OLD.status<>'deleted' THEN DELETE FROM smoke_signals.poll_votes WHERE voter=NEW.subject; END IF; RETURN NEW; END $$;
DROP TRIGGER IF EXISTS ss_erase_rich_voter ON smoke_signals.profiles;
CREATE TRIGGER ss_erase_rich_voter AFTER UPDATE OF status ON smoke_signals.profiles FOR EACH ROW EXECUTE FUNCTION smoke_signals.erase_rich_voter();
-- Existing publications are not truncated. Every newly written text part
-- must obey the revised 420 Unicode code-point boundary.
CREATE OR REPLACE FUNCTION smoke_signals.check_smoke_length()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN
 IF TG_OP='INSERT' OR NEW.parts IS DISTINCT FROM OLD.parts THEN
 IF EXISTS(SELECT 1 FROM unnest(NEW.parts) p(body) WHERE char_length(body)>420) THEN RAISE EXCEPTION 'smoke length exceeded' USING ERRCODE='23514'; END IF;
 END IF; RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS ss_check_smoke_length ON smoke_signals.publications;
CREATE TRIGGER ss_check_smoke_length BEFORE INSERT OR UPDATE OF parts ON smoke_signals.publications FOR EACH ROW EXECUTE FUNCTION smoke_signals.check_smoke_length();
 AND octet_length(received)=0))
);
CREATE INDEX IF NOT EXISTS ss_rich_upload_publication ON smoke_signals.rich_uploads(publication_id,created_at,id);
CREATE TABLE IF NOT EXISTS smoke_signals.poll_votes(
 publication_id uuid NOT NULL REFERENCES smoke_signals.rich_content(publication_id),
 voter text NOT NULL REFERENCES smoke_signals.profiles(subject),
 choice int NOT NULL CHECK(choice BETWEEN 0 AND 3),
 PRIMARY KEY(publication_id,voter)
);
-- Publication deletion (including terminal profile deletion) erases bytes,
-- article body, warning and votes in the same committed transaction.
CREATE OR REPLACE FUNCTION smoke_signals.erase_rich_publication()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN
 IF NEW.state='deleted' AND OLD.state<>'deleted' THEN
 DELETE FROM smoke_signals.poll_votes WHERE publication_id=NEW.id;
 DELETE FROM smoke_signals.rich_uploads WHERE publication_id=NEW.id;
 DELETE FROM smoke_signals.rich_content WHERE publication_id=NEW.id;
 END IF; RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS ss_erase_rich_publication ON smoke_signals.publications;
CREATE TRIGGER ss_erase_rich_publication AFTER UPDATE OF state ON smoke_signals.publications FOR EACH ROW EXECUTE FUNCTION smoke_signals.erase_rich_publication();
CREATE OR REPLACE FUNCTION smoke_signals.erase_rich_voter()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN IF NEW.status='deleted' AND OLD.status<>'deleted' THEN DELETE FROM smoke_signals.poll_votes WHERE voter=NEW.subject; END IF; RETURN NEW; END $$;
DROP TRIGGER IF EXISTS ss_erase_rich_voter ON smoke_signals.profiles;
CREATE TRIGGER ss_erase_rich_voter AFTER UPDATE OF status ON smoke_signals.profiles FOR EACH ROW EXECUTE FUNCTION smoke_signals.erase_rich_voter();
-- Existing publications are not truncated. Every newly written text part
-- must obey the revised 420 Unicode code-point boundary.
CREATE OR REPLACE FUNCTION smoke_signals.check_smoke_length()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN
 IF TG_OP='INSERT' OR NEW.parts IS DISTINCT FROM OLD.parts THEN
 IF EXISTS(SELECT 1 FROM unnest(NEW.parts) p(body) WHERE char_length(body)>420) THEN RAISE EXCEPTION 'smoke length exceeded' USING ERRCODE='23514'; END IF;
 END IF; RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS ss_check_smoke_length ON smoke_signals.publications;
CREATE TRIGGER ss_check_smoke_length BEFORE INSERT OR UPDATE OF parts ON smoke_signals.publications FOR EACH ROW EXECUTE FUNCTION smoke_signals.check_smoke_length();
