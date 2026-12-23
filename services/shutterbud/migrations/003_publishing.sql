-- SB-05: authoritative restricted photographic publishing; immutable prior migrations.
CREATE TABLE shutterbud.posts(
 id uuid PRIMARY KEY, owner text NOT NULL REFERENCES shutterbud.profiles(subject),
 state text NOT NULL DEFAULT 'draft' CHECK(state IN ('draft','scheduled','published','deleted')),
 audience text NOT NULL DEFAULT 'private' CHECK(audience IN ('private','followers','public')),
 caption text NOT NULL DEFAULT '' CHECK(char_length(caption)<=2200),
 hashtags text[] NOT NULL DEFAULT '{}' CHECK(cardinality(hashtags)<=20),
 mentions text[] NOT NULL DEFAULT '{}' CHECK(cardinality(mentions)<=10),
 location_country text NOT NULL DEFAULT '' CHECK(location_country='' OR location_country ~ '^[A-Z]{2}$'),
 location_region text NOT NULL DEFAULT '' CHECK(char_length(location_region)<=80),
 CHECK((location_country='')=(location_region='')),
 scheduled_at timestamptz, published_at timestamptz,
 revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK((state='scheduled')=(scheduled_at IS NOT NULL)),
 CHECK((state='published')=(published_at IS NOT NULL))
);
CREATE INDEX sb_post_owner ON shutterbud.posts(owner,created_at DESC,id);
CREATE INDEX sb_post_due ON shutterbud.posts(scheduled_at) WHERE state='scheduled';
CREATE TABLE shutterbud.post_images(
 post_id uuid NOT NULL REFERENCES shutterbud.posts(id), slot int NOT NULL CHECK(slot BETWEEN 1 AND 10),
 content bytea NOT NULL CHECK(octet_length(content) BETWEEN 1 AND 2097152),
 alt text NOT NULL DEFAULT '' CHECK(char_length(alt)<=300),
 PRIMARY KEY(post_id,slot)
);
CREATE TABLE shutterbud.collaborators(
 post_id uuid NOT NULL REFERENCES shutterbud.posts(id), actor text NOT NULL REFERENCES shutterbud.profiles(subject),
 state text NOT NULL CHECK(state IN ('pending','accepted')), PRIMARY KEY(post_id,actor)
);
CREATE TABLE shutterbud.post_likes(
 post_id uuid NOT NULL REFERENCES shutterbud.posts(id), actor text NOT NULL REFERENCES shutterbud.profiles(subject),
 PRIMARY KEY(post_id,actor)
);
CREATE TABLE shutterbud.post_comments(
 id uuid PRIMARY KEY, post_id uuid NOT NULL REFERENCES shutterbud.posts(id), actor text NOT NULL REFERENCES shutterbud.profiles(subject),
 parent_id uuid, body text NOT NULL CHECK(char_length(body) BETWEEN 1 AND 1000),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(post_id,id), FOREIGN KEY(post_id,parent_id) REFERENCES shutterbud.post_comments(post_id,id) ON DELETE CASCADE,
 CHECK(parent_id IS NULL OR parent_id<>id)
);
CREATE INDEX sb_comments_post ON shutterbud.post_comments(post_id,created_at,id);
CREATE TABLE shutterbud.galleries(
 id uuid PRIMARY KEY, owner text NOT NULL REFERENCES shutterbud.profiles(subject),
 kind text NOT NULL CHECK(kind IN ('film-roll','contact-sheet')), title text NOT NULL CHECK(char_length(title) BETWEEN 1 AND 80),
 audience text NOT NULL CHECK(audience IN ('private','followers','public'))
);
CREATE TABLE shutterbud.gallery_posts(
 gallery_id uuid NOT NULL REFERENCES shutterbud.galleries(id) ON DELETE CASCADE,
 post_id uuid NOT NULL REFERENCES shutterbud.posts(id), position int NOT NULL CHECK(position BETWEEN 1 AND 100),
 PRIMARY KEY(gallery_id,post_id),UNIQUE(gallery_id,position)
);
CREATE TABLE shutterbud.collections(
 id uuid PRIMARY KEY,owner text NOT NULL REFERENCES shutterbud.profiles(subject),
 title text NOT NULL CHECK(char_length(title) BETWEEN 1 AND 80),UNIQUE(owner,title)
);
CREATE TABLE shutterbud.post_saves(
 owner text NOT NULL REFERENCES shutterbud.profiles(subject),post_id uuid NOT NULL REFERENCES shutterbud.posts(id),
 PRIMARY KEY(owner,post_id)
);
CREATE TABLE shutterbud.collection_posts(
 collection_id uuid NOT NULL REFERENCES shutterbud.collections(id) ON DELETE CASCADE,
 post_id uuid NOT NULL REFERENCES shutterbud.posts(id),PRIMARY KEY(collection_id,post_id)
);
CREATE TABLE shutterbud.publication_commands(
 actor text NOT NULL REFERENCES shutterbud.profiles(subject), id uuid NOT NULL,
 digest text NOT NULL CHECK(digest ~ '^[0-9a-f]{64}$'),created_at timestamptz NOT NULL DEFAULT clock_timestamp(),PRIMARY KEY(actor,id)
);
CREATE INDEX sb_pub_commands_rate ON shutterbud.publication_commands(actor,created_at);
CREATE FUNCTION shutterbud.post_visible(pid uuid,viewer text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT COALESCE((SELECT p.state<>'deleted' AND EXISTS(SELECT 1 FROM shutterbud.profiles v WHERE v.subject=viewer AND v.status='active')
 AND shutterbud.can_view(p.owner,viewer) AND (p.owner=viewer OR
 (EXISTS(SELECT 1 FROM shutterbud.collaborators c WHERE c.post_id=p.id AND c.actor=viewer AND (c.state='accepted' OR p.state='draft'))
 AND shutterbud.can_interact(viewer,p.owner) AND shutterbud.can_interact(p.owner,viewer)) OR
 (p.state='published' AND (p.audience='public' OR (p.audience='followers' AND EXISTS(SELECT 1 FROM shutterbud.follows f WHERE f.actor=viewer AND f.target=p.owner AND f.state='accepted')))))
 FROM shutterbud.posts p WHERE p.id=pid),false)
 $$;
CREATE FUNCTION shutterbud.gallery_visible(gid uuid,viewer text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT COALESCE((SELECT EXISTS(SELECT 1 FROM shutterbud.profiles v WHERE v.subject=viewer AND v.status='active') AND shutterbud.can_view(g.owner,viewer) AND (g.owner=viewer OR g.audience='public' OR (g.audience='followers' AND EXISTS(SELECT 1 FROM shutterbud.follows f WHERE f.actor=viewer AND f.target=g.owner AND f.state='accepted'))) FROM shutterbud.galleries g WHERE g.id=gid),false)
 $$;

-- SQL function arguments must be positional: unqualified actor/target in the
-- controls subquery resolve to columns of controls rather than function inputs.
-- Keep the qualified SB-04 migration immutable; repair on version 003 upgrade.
CREATE OR REPLACE FUNCTION shutterbud.can_interact(actor text,target text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT shutterbud.can_view($2,$1) AND EXISTS(SELECT 1 FROM shutterbud.profiles p WHERE p.subject=$1 AND p.status='active')
 AND NOT EXISTS(SELECT 1 FROM shutterbud.controls c WHERE c.actor=$2 AND c.target=$1 AND c.kind='restrict')
 $$;
