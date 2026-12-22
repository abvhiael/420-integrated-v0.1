-- SS-05 app-scoped social authority.
CREATE TABLE IF NOT EXISTS smoke_signals.follow_requests(
 author text NOT NULL REFERENCES smoke_signals.profiles(subject),
 follower text NOT NULL REFERENCES smoke_signals.profiles(subject),
 PRIMARY KEY(author,follower),CHECK(author<>follower));
CREATE INDEX IF NOT EXISTS ss_following ON smoke_signals.accepted_followers(follower,author);
CREATE TABLE IF NOT EXISTS smoke_signals.blocks(
 actor text NOT NULL REFERENCES smoke_signals.profiles(subject),target text NOT NULL REFERENCES smoke_signals.profiles(subject),PRIMARY KEY(actor,target),CHECK(actor<>target));
CREATE TABLE IF NOT EXISTS smoke_signals.mutes(
 actor text NOT NULL REFERENCES smoke_signals.profiles(subject),target text NOT NULL REFERENCES smoke_signals.profiles(subject),PRIMARY KEY(actor,target),CHECK(actor<>target));
CREATE TABLE IF NOT EXISTS smoke_signals.muted_terms(
 actor text NOT NULL REFERENCES smoke_signals.profiles(subject),kind text NOT NULL CHECK(kind IN ('keyword','hashtag')),term text NOT NULL CHECK(char_length(term) BETWEEN 1 AND 100),PRIMARY KEY(actor,kind,term));
CREATE TABLE IF NOT EXISTS smoke_signals.engagement(
 actor text NOT NULL REFERENCES smoke_signals.profiles(subject),publication_id uuid NOT NULL REFERENCES smoke_signals.publications(id),kind text NOT NULL CHECK(kind IN ('like','repost','bookmark','pin')),created_at timestamptz NOT NULL DEFAULT clock_timestamp(),PRIMARY KEY(actor,publication_id,kind));
CREATE INDEX IF NOT EXISTS ss_engagement_target ON smoke_signals.engagement(publication_id,kind,actor);
CREATE UNIQUE INDEX IF NOT EXISTS ss_one_pin ON smoke_signals.engagement(actor) WHERE kind='pin';
CREATE TABLE IF NOT EXISTS smoke_signals.social_commands(actor text NOT NULL REFERENCES smoke_signals.profiles(subject),command_id uuid NOT NULL,recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),PRIMARY KEY(actor,command_id));
ALTER TABLE smoke_signals.publications ADD COLUMN IF NOT EXISTS quote_id uuid REFERENCES smoke_signals.publications(id);
ALTER TABLE smoke_signals.publications DROP CONSTRAINT IF EXISTS ss_quote_edge;
ALTER TABLE smoke_signals.publications ADD CONSTRAINT ss_quote_edge CHECK(quote_id IS NULL OR (quote_id<>id AND parent_id IS NULL));
CREATE INDEX IF NOT EXISTS ss_quotes ON smoke_signals.publications(quote_id) WHERE state='published';
CREATE OR REPLACE FUNCTION smoke_signals.is_blocked(a text,b text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT EXISTS(SELECT 1 FROM smoke_signals.blocks x WHERE (x.actor=a AND x.target=b) OR (x.actor=b AND x.target=a))
$$;
CREATE OR REPLACE FUNCTION smoke_signals.can_view_profile(target text,viewer text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT COALESCE((SELECT p.status='active' AND NOT smoke_signals.is_blocked(p.subject,viewer)
 AND (p.subject=viewer OR p.public OR EXISTS(SELECT 1 FROM smoke_signals.accepted_followers f JOIN smoke_signals.profiles v ON v.subject=f.follower AND v.status='active' WHERE f.author=p.subject AND f.follower=viewer))
 FROM smoke_signals.profiles p WHERE p.subject=target),false)
$$;
CREATE OR REPLACE FUNCTION smoke_signals.signal_lineage(target uuid)
RETURNS TABLE(id uuid,author text,edge uuid,level integer)
LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 WITH RECURSIVE chain AS (
 SELECT p.id,p.author,COALESCE(p.parent_id,p.quote_id) AS edge,0 AS level FROM smoke_signals.publications p WHERE p.id=target
 UNION ALL SELECT p.id,p.author,COALESCE(p.parent_id,p.quote_id),c.level+1 FROM smoke_signals.publications p JOIN chain c ON p.id=c.edge WHERE c.level<32
 ) SELECT * FROM chain
$$;
CREATE OR REPLACE FUNCTION smoke_signals.can_view_published(target uuid,viewer text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT COALESCE(bool_or(l.edge IS NULL) AND bool_and(p.state='published' AND a.status='active'
 AND NOT smoke_signals.is_blocked(p.author,viewer)
 AND (p.author=viewer OR (p.audience='public' AND smoke_signals.can_view_profile(p.author,viewer))
 OR (p.audience='followers' AND EXISTS(SELECT 1 FROM smoke_signals.accepted_followers f JOIN smoke_signals.profiles v ON v.subject=f.follower AND v.status='active' WHERE f.author=p.author AND f.follower=viewer)))
 AND NOT EXISTS(SELECT 1 FROM smoke_signals.signal_lineage(target) d WHERE d.level<l.level AND smoke_signals.is_blocked(d.author,l.author))
 ),false)
 FROM smoke_signals.signal_lineage(target) l JOIN smoke_signals.publications p ON p.id=l.id JOIN smoke_signals.profiles a ON a.subject=p.author
$$;
CREATE OR REPLACE FUNCTION smoke_signals.signal_muted(target uuid,viewer text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT EXISTS(SELECT 1 FROM smoke_signals.signal_lineage(target) l JOIN smoke_signals.publications p ON p.id=l.id
 WHERE EXISTS(SELECT 1 FROM smoke_signals.mutes m WHERE m.actor=viewer AND m.target=l.author)
 OR EXISTS(SELECT 1 FROM smoke_signals.muted_terms m CROSS JOIN LATERAL unnest(p.parts) AS b(body)
 WHERE m.actor=viewer AND ((m.kind='keyword' AND strpos(lower(b.body),m.term)>0)
 OR (m.kind='hashtag' AND EXISTS(SELECT 1 FROM regexp_matches(lower(b.body),'(^|[^[:alnum:]_#@])#([[:alnum:]_]+)','g') AS tags WHERE tags[2]=m.term)))))
$$;
CREATE OR REPLACE FUNCTION smoke_signals.can_deliver_social(target uuid,sender text,recipient text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT sender<>recipient
 AND EXISTS(SELECT 1 FROM smoke_signals.profiles WHERE subject=sender AND status='active')
 AND EXISTS(SELECT 1 FROM smoke_signals.profiles WHERE subject=recipient AND status='active')
 AND NOT smoke_signals.is_blocked(sender,recipient)
 AND NOT EXISTS(SELECT 1 FROM smoke_signals.mutes m WHERE m.actor=recipient AND m.target=sender)
 AND smoke_signals.can_view_published(target,sender) AND smoke_signals.can_view_published(target,recipient)
 AND NOT smoke_signals.signal_muted(target,recipient)
$$;
CREATE OR REPLACE FUNCTION smoke_signals.erase_social_profile()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN
 IF NEW.status='deleted' AND OLD.status<>'deleted' THEN
 DELETE FROM smoke_signals.accepted_followers WHERE author=NEW.subject OR follower=NEW.subject;
 DELETE FROM smoke_signals.follow_requests WHERE author=NEW.subject OR follower=NEW.subject;
 DELETE FROM smoke_signals.blocks WHERE actor=NEW.subject OR target=NEW.subject;
 DELETE FROM smoke_signals.mutes WHERE actor=NEW.subject OR target=NEW.subject;
 DELETE FROM smoke_signals.muted_terms WHERE actor=NEW.subject;
 DELETE FROM smoke_signals.engagement WHERE actor=NEW.subject;
 END IF; RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS ss_erase_social_profile ON smoke_signals.profiles;
CREATE TRIGGER ss_erase_social_profile AFTER UPDATE OF status ON smoke_signals.profiles FOR EACH ROW EXECUTE FUNCTION smoke_signals.erase_social_profile();
