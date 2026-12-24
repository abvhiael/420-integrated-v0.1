-- Community content is intentionally separate from reward-eligible publications.
CREATE TABLE IF NOT EXISTS smoke_signals.communities(
 id uuid PRIMARY KEY, owner text NOT NULL REFERENCES smoke_signals.profiles(subject),
 name text NOT NULL CHECK(char_length(name) BETWEEN 1 AND 80),
 rules text NOT NULL CHECK(char_length(rules)<=2000),
 visibility text NOT NULL CHECK(visibility IN ('public','restricted')),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE IF NOT EXISTS smoke_signals.community_members(
 community uuid NOT NULL REFERENCES smoke_signals.communities(id),
 subject text NOT NULL REFERENCES smoke_signals.profiles(subject),
 role text NOT NULL CHECK(role IN ('owner','moderator','member')),
 state text NOT NULL CHECK(state IN ('active','invited','left','banned')),
 PRIMARY KEY(community,subject),
 CHECK(role<>'owner' OR state='active')
);
CREATE TABLE IF NOT EXISTS smoke_signals.community_entries(
 id uuid PRIMARY KEY, community uuid NOT NULL REFERENCES smoke_signals.communities(id),
 author text NOT NULL REFERENCES smoke_signals.profiles(subject),
 kind text NOT NULL CHECK(kind IN ('post','announcement','share','event','reply')),
 body text NOT NULL CHECK(char_length(body)<=2000),
 source_app text NOT NULL DEFAULT '', source_id text NOT NULL DEFAULT '',
 parent uuid REFERENCES smoke_signals.community_entries(id),
 pinned boolean NOT NULL DEFAULT false, hidden boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK((kind IN ('share','event'))=(source_app<>'' AND source_id<>'')),
 CHECK((kind='reply')=(parent IS NOT NULL)),
 CHECK(kind<>'event' OR source_app='events')
);
CREATE INDEX IF NOT EXISTS ss_community_entries_feed ON smoke_signals.community_entries(community,pinned DESC,created_at DESC,id);
CREATE INDEX IF NOT EXISTS ss_community_member_subject ON smoke_signals.community_members(subject,state);
-- Deleted profile text must not survive in community previews. No grant on
-- immutable author, source, membership identity or creation-time fields.
CREATE OR REPLACE FUNCTION smoke_signals.erase_community_profile()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN
 IF NEW.status='deleted' AND OLD.status<>'deleted' THEN
  UPDATE smoke_signals.community_entries SET body='',hidden=true,pinned=false WHERE author=NEW.subject;
  UPDATE smoke_signals.communities SET name='Deleted community',rules='' WHERE owner=NEW.subject;
 END IF;
 RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS ss_erase_community_profile ON smoke_signals.profiles;
CREATE TRIGGER ss_erase_community_profile AFTER UPDATE OF status ON smoke_signals.profiles
 FOR EACH ROW EXECUTE FUNCTION smoke_signals.erase_community_profile();

-- SB-17: source-owned, revision-bound public publication grants.
CREATE TABLE IF NOT EXISTS smoke_signals.shutterbud_share_grants(
 id uuid PRIMARY KEY, owner text NOT NULL REFERENCES smoke_signals.profiles(subject),
 publication uuid NOT NULL REFERENCES smoke_signals.publications(id),
 revision bigint NOT NULL CHECK(revision>0), revoked boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 expires_at timestamptz NOT NULL DEFAULT clock_timestamp()+interval '30 days'
);
CREATE INDEX IF NOT EXISTS ss_shutterbud_share_owner ON smoke_signals.shutterbud_share_grants(owner,created_at);
