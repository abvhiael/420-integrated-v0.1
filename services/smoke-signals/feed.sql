-- SS-06 read-time feed authority; no reward or campaign activation.
CREATE TABLE IF NOT EXISTS smoke_signals.feed_preferences(
 subject text PRIMARY KEY REFERENCES smoke_signals.profiles(subject),
 personalized boolean NOT NULL DEFAULT false,
 interests text[] NOT NULL DEFAULT '{}',
 CHECK(cardinality(interests)<=12)
);
-- Operator/import boundary only. This is classification, NOT campaign approval.
-- No public mutation or runtime write privileges; marked rows are never organic.
CREATE TABLE IF NOT EXISTS smoke_signals.sponsored_publications(
 publication_id uuid PRIMARY KEY REFERENCES smoke_signals.publications(id)
);
CREATE INDEX IF NOT EXISTS ss_feed_profile_time ON smoke_signals.publications(author,published_at DESC,id DESC) WHERE state='published';
CREATE INDEX IF NOT EXISTS ss_feed_repost_time ON smoke_signals.engagement(created_at DESC,publication_id) WHERE kind='repost';
CREATE OR REPLACE FUNCTION smoke_signals.feed_tags(parts text[])
RETURNS text[] LANGUAGE sql IMMUTABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT COALESCE(array_agg(DISTINCT lower(m[2]) ORDER BY lower(m[2])),'{}'::text[])
 FROM unnest(parts) AS b(body)
 CROSS JOIN LATERAL regexp_matches(regexp_replace(b.body,'https?://[^[:space:]<>"'']+',' ','g'),'(^|[^[:alnum:]_#@])#([[:alnum:]_]+)','g') m
 WHERE char_length(m[2])<=100
$$;
-- SS-18: index candidates before the authoritative read-time visibility check.
-- pg_trgm is a trusted PostgreSQL extension; operator migration owns it.
CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;
CREATE OR REPLACE FUNCTION smoke_signals.feed_search_text(parts text[])
RETURNS text LANGUAGE sql IMMUTABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT COALESCE(string_agg(lower(body),chr(1) ORDER BY ord),'')
 FROM unnest(parts) WITH ORDINALITY AS b(body,ord)
$$;
CREATE INDEX IF NOT EXISTS ss_feed_search_trgm ON smoke_signals.publications
 USING gin (smoke_signals.feed_search_text(parts) public.gin_trgm_ops) WHERE state='published';
CREATE INDEX IF NOT EXISTS ss_feed_tags_gin ON smoke_signals.publications
 USING gin (smoke_signals.feed_tags(parts)) WHERE state='published';
CREATE INDEX IF NOT EXISTS ss_publication_author_created ON smoke_signals.publications(author,created_at DESC);
CREATE OR REPLACE FUNCTION smoke_signals.feed_visible(target uuid,viewer text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT smoke_signals.can_view_published(target,viewer)
 AND NOT smoke_signals.signal_muted(target,viewer)
 AND NOT EXISTS(SELECT 1 FROM smoke_signals.signal_lineage(target) l JOIN smoke_signals.publications p ON p.id=l.id
 WHERE p.audience='private' OR EXISTS(SELECT 1 FROM smoke_signals.sponsored_publications s WHERE s.publication_id=l.id))
$$;
CREATE OR REPLACE FUNCTION smoke_signals.erase_feed_preferences()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN IF NEW.status='deleted' AND OLD.status<>'deleted' THEN DELETE FROM smoke_signals.feed_preferences WHERE subject=NEW.subject; END IF; RETURN NEW; END $$;
DROP TRIGGER IF EXISTS ss_erase_feed_preferences ON smoke_signals.profiles;
CREATE TRIGGER ss_erase_feed_preferences AFTER UPDATE OF status ON smoke_signals.profiles FOR EACH ROW EXECUTE FUNCTION smoke_signals.erase_feed_preferences();
