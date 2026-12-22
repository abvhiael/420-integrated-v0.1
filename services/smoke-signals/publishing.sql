-- SS-04 content schema. All writes use the authenticated publication transaction.
CREATE TABLE IF NOT EXISTS smoke_signals.accepted_followers (
 author text NOT NULL REFERENCES smoke_signals.profiles(subject),
 follower text NOT NULL REFERENCES smoke_signals.profiles(subject),
 accepted_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(author,follower), CHECK(author<>follower)
);
-- No follow mutation endpoint or runtime write grant in SS-04. SS-05 owns
-- authoritative acceptance/revocation of this relation.
CREATE TABLE IF NOT EXISTS smoke_signals.publications (
 id uuid PRIMARY KEY,
 author text NOT NULL REFERENCES smoke_signals.profiles(subject),
 parent_id uuid REFERENCES smoke_signals.publications(id),
 parent_part integer,
 depth integer NOT NULL CHECK(depth BETWEEN 0 AND 32),
 parts text[] NOT NULL CHECK(cardinality(parts) BETWEEN 1 AND 12),
 audience text NOT NULL CHECK(audience IN ('public','followers','private')),
 state text NOT NULL CHECK(state IN ('draft','scheduled','published','deleted')),
 revision bigint NOT NULL CHECK(revision>0),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 scheduled_at timestamptz,
 published_at timestamptz,
 CHECK((parent_id IS NULL AND parent_part IS NULL AND depth=0) OR (parent_id IS NOT NULL AND parent_id<>id AND parent_part BETWEEN 1 AND 12 AND depth>0)),
 CHECK((state='scheduled')=(scheduled_at IS NOT NULL)),
 CHECK(state<>'published' OR published_at IS NOT NULL),
 CHECK(state NOT IN ('draft','scheduled') OR published_at IS NULL),
 CHECK(state<>'deleted' OR parts=ARRAY['']::text[])
);
CREATE INDEX IF NOT EXISTS ss_publication_author ON smoke_signals.publications(author,updated_at DESC,id);
CREATE INDEX IF NOT EXISTS ss_publication_due ON smoke_signals.publications(scheduled_at,id) WHERE state='scheduled';
CREATE INDEX IF NOT EXISTS ss_publication_parent ON smoke_signals.publications(parent_id,published_at,id) WHERE state='published';
CREATE INDEX IF NOT EXISTS ss_publication_public ON smoke_signals.publications(published_at DESC,id) WHERE state='published';
CREATE TABLE IF NOT EXISTS smoke_signals.publication_versions (
 publication_id uuid NOT NULL REFERENCES smoke_signals.publications(id),
 revision bigint NOT NULL CHECK(revision>0),
 parts text[],
 audience text NOT NULL CHECK(audience IN ('public','followers','private')),
 state text NOT NULL CHECK(state IN ('draft','scheduled','published','deleted')),
 recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(publication_id,revision),
 CHECK(state<>'deleted' OR parts IS NULL)
);
CREATE TABLE IF NOT EXISTS smoke_signals.publication_commands (
 author text NOT NULL REFERENCES smoke_signals.profiles(subject),
 command_id uuid NOT NULL,
 publication_id uuid NOT NULL REFERENCES smoke_signals.publications(id),
 applied_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(author,command_id)
);
CREATE TABLE IF NOT EXISTS smoke_signals.publication_events (
 sequence bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 publication_id uuid NOT NULL REFERENCES smoke_signals.publications(id),
 revision bigint NOT NULL CHECK(revision>0),
 kind text NOT NULL CHECK(kind IN ('draft_created','edited','scheduled','unscheduled','published','deleted','schedule_blocked','visibility_changed')),
 occurred_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(publication_id,revision)
);
CREATE TABLE IF NOT EXISTS smoke_signals.publication_outbox (
 sequence bigint PRIMARY KEY REFERENCES smoke_signals.publication_events(sequence)
);
-- Only metadata for already-published content enters the downstream outbox.
-- It is internal, never an authorization or public-index projection.
-- Every ancestor is checked at read time: replies cannot widen their parent's
-- audience, even after edits, deletion, follower revocation or deactivation.
CREATE OR REPLACE FUNCTION smoke_signals.can_view_published(target uuid, viewer text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 WITH RECURSIVE lineage AS (
   SELECT p.id,p.parent_id,p.author,p.depth,p.state,p.audience FROM smoke_signals.publications p WHERE p.id=target
   UNION ALL
   SELECT p.id,p.parent_id,p.author,p.depth,p.state,p.audience FROM smoke_signals.publications p JOIN lineage l ON p.id=l.parent_id AND p.depth=l.depth-1
 )
 SELECT COALESCE(count(*)=(SELECT depth+1 FROM smoke_signals.publications WHERE id=target) AND
 bool_and(l.state='published' AND a.status='active' AND
   (l.author=viewer OR (l.audience='public' AND a.public) OR
    (l.audience='followers' AND EXISTS(SELECT 1 FROM smoke_signals.accepted_followers f JOIN smoke_signals.profiles v ON v.subject=f.follower AND v.status='active' WHERE f.author=l.author AND f.follower=viewer)))),false)
 FROM lineage l JOIN smoke_signals.profiles a ON a.subject=l.author
$$;
CREATE OR REPLACE FUNCTION smoke_signals.can_read_signal(target uuid,viewer text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT COALESCE((SELECT a.status='active' AND p.state<>'deleted' AND
 (p.author=viewer OR smoke_signals.can_view_published(p.id,viewer))
 FROM smoke_signals.publications p JOIN smoke_signals.profiles a ON a.subject=p.author WHERE p.id=target),false)
$$;
-- Account deletion scrubs publication bodies and version history atomically.
-- Deactivation/suspension hide all content through the live visibility check.
CREATE OR REPLACE FUNCTION smoke_signals.scrub_deleted_profile_signals()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN
 IF NEW.status='deleted' AND OLD.status<>'deleted' THEN
  PERFORM pg_advisory_xact_lock(420004004);
  WITH erased AS (
   UPDATE smoke_signals.publications SET state='deleted',parts=ARRAY['']::text[],scheduled_at=NULL,revision=revision+1,updated_at=clock_timestamp()
   WHERE author=NEW.subject AND state<>'deleted' RETURNING id,revision,audience,published_at
  ), recorded AS (
   INSERT INTO smoke_signals.publication_versions(publication_id,revision,parts,audience,state)
   SELECT id,revision,NULL,audience,'deleted' FROM erased
  )
  , events AS (
   INSERT INTO smoke_signals.publication_events(publication_id,revision,kind)
   SELECT id,revision,'deleted' FROM erased RETURNING sequence,publication_id
  )
  INSERT INTO smoke_signals.publication_outbox(sequence)
  SELECT e.sequence FROM events e JOIN erased p ON p.id=e.publication_id WHERE p.published_at IS NOT NULL;
  UPDATE smoke_signals.publication_versions v SET parts=NULL FROM smoke_signals.publications p WHERE p.id=v.publication_id AND p.author=NEW.subject AND v.parts IS NOT NULL;
 ELSIF NEW.status IS DISTINCT FROM OLD.status OR NEW.public IS DISTINCT FROM OLD.public THEN
  PERFORM pg_advisory_xact_lock(420004004);
  WITH changed AS (
   UPDATE smoke_signals.publications SET revision=revision+1,updated_at=clock_timestamp()
   WHERE author=NEW.subject AND state='published' RETURNING id,revision,parts,audience,state
  ), recorded AS (
   INSERT INTO smoke_signals.publication_versions(publication_id,revision,parts,audience,state)
   SELECT id,revision,parts,audience,state FROM changed
  ), events AS (
   INSERT INTO smoke_signals.publication_events(publication_id,revision,kind)
   SELECT id,revision,'visibility_changed' FROM changed RETURNING sequence
  )
  INSERT INTO smoke_signals.publication_outbox(sequence) SELECT sequence FROM events;
 END IF;
 RETURN NEW;
END
$$;
DROP TRIGGER IF EXISTS ss_scrub_deleted_profile_signals ON smoke_signals.profiles;
CREATE TRIGGER ss_scrub_deleted_profile_signals AFTER UPDATE OF status,public ON smoke_signals.profiles
 FOR EACH ROW EXECUTE FUNCTION smoke_signals.scrub_deleted_profile_signals();
-- Operator (not runtime) applies migration. Runtime grants:
-- SELECT on accepted_followers; SELECT,INSERT on publications, UPDATE
-- (parts,audience,state,revision,updated_at,scheduled_at,published_at).
-- SELECT,INSERT on publication_versions, UPDATE(parts) for erasure only.
-- SELECT,INSERT on publication_commands, publication_events and publication_outbox; USAGE on
-- publication_events_sequence_seq. No DELETE, TRUNCATE, DDL, author/id changes,
-- accepted_followers mutations or journal UPDATE/DELETE.
