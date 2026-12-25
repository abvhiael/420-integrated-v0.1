-- SB-17: explicit consented public references, not copied publications.
CREATE TABLE shutterbud.ecosystem_exports(
 id uuid PRIMARY KEY, owner text NOT NULL REFERENCES shutterbud.profiles(subject),
 post uuid NOT NULL REFERENCES shutterbud.posts(id),
 destination text NOT NULL CHECK(destination IN ('smoke-signals','search')),
 revision bigint NOT NULL CHECK(revision>0),
 revoked boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 expires_at timestamptz NOT NULL DEFAULT clock_timestamp()+interval '30 days'
);
CREATE INDEX sb_export_owner ON shutterbud.ecosystem_exports(owner,created_at);
CREATE INDEX sb_export_post ON shutterbud.ecosystem_exports(post,destination);
CREATE TABLE shutterbud.ecosystem_references(
 id uuid PRIMARY KEY, owner text NOT NULL REFERENCES shutterbud.profiles(subject),
 app text NOT NULL CHECK(app IN ('smoke-signals','bong-goggles','420bnb','420travel','doobr','liftd')),
 source_id text NOT NULL CHECK(source_id ~ '^[A-Za-z0-9][A-Za-z0-9_-]{0,79}$'),
 post uuid REFERENCES shutterbud.posts(id),
 revoked boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(owner,app,source_id,post)
);
CREATE INDEX sb_reference_owner ON shutterbud.ecosystem_references(owner,created_at);
-- Source export does not use post_visible with an invented anonymous viewer.
-- It is stricter than local visibility: explicit public, organic, unlabelled,
-- unmoderated source and owner. Any revision change requires fresh consent.
CREATE FUNCTION shutterbud.ecosystem_export_current(eid uuid,dest text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT EXISTS(SELECT 1 FROM shutterbud.ecosystem_exports e JOIN shutterbud.posts p ON p.id=e.post
 JOIN shutterbud.profiles a ON a.subject=p.owner WHERE e.id=$1 AND e.destination=$2
 AND NOT e.revoked AND e.expires_at>clock_timestamp() AND e.owner=p.owner AND p.revision=e.revision
 AND p.state='published' AND p.audience='public' AND p.sponsorship='' AND a.public AND a.discoverable AND a.status='active'
 AND shutterbud.safety_visible('account',a.subject,'') AND shutterbud.safety_visible('post',p.id::text,''))
 $$;
