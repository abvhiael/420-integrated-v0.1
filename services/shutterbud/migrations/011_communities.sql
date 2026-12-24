-- SB-14: communities use references to canonical ShutterBud publications.
CREATE TABLE shutterbud.communities(
 id uuid PRIMARY KEY, owner text NOT NULL REFERENCES shutterbud.profiles(subject),
 title text NOT NULL CHECK(char_length(title) BETWEEN 1 AND 80),
 description text NOT NULL CHECK(char_length(description)<=1000),
 access text NOT NULL CHECK(access IN ('public','restricted')),
 state text NOT NULL DEFAULT 'active' CHECK(state IN ('active','closed')),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX sb_community_owner ON shutterbud.communities(owner);
CREATE TABLE shutterbud.community_members(
 community uuid NOT NULL REFERENCES shutterbud.communities(id),
 subject text NOT NULL REFERENCES shutterbud.profiles(subject),
 role text NOT NULL CHECK(role IN ('owner','moderator','member')),
 state text NOT NULL CHECK(state IN ('pending','active','left','banned')),
 PRIMARY KEY(community,subject),
 CHECK(role<>'owner' OR state='active')
);
CREATE INDEX sb_community_member ON shutterbud.community_members(subject,community);
CREATE TABLE shutterbud.community_collections(
 id uuid PRIMARY KEY, community uuid NOT NULL REFERENCES shutterbud.communities(id),
 author text NOT NULL REFERENCES shutterbud.profiles(subject),
 kind text NOT NULL CHECK(kind IN ('grow-roll','strain-gallery','artist-showcase','challenge','film-roll','event','joint-project','featured-creators')),
 title text NOT NULL CHECK(char_length(title) BETWEEN 1 AND 80),
 description text NOT NULL CHECK(char_length(description)<=1000),
 starts_at timestamptz, ends_at timestamptz,
 state text NOT NULL DEFAULT 'active' CHECK(state IN ('active','closed')),
 UNIQUE(community,id),
 CHECK((kind IN ('challenge','event'))=(starts_at IS NOT NULL AND ends_at IS NOT NULL)),
 CHECK((starts_at IS NULL AND ends_at IS NULL) OR ends_at>starts_at)
);
CREATE INDEX sb_community_collections ON shutterbud.community_collections(community,id);
CREATE TABLE shutterbud.community_entries(
 community uuid NOT NULL REFERENCES shutterbud.communities(id),
 collection uuid NOT NULL,
 post uuid NOT NULL REFERENCES shutterbud.posts(id),
 author text NOT NULL REFERENCES shutterbud.profiles(subject),
 restricted boolean NOT NULL,
 state text NOT NULL DEFAULT 'visible' CHECK(state IN ('visible','hidden','withdrawn')),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(collection,post),
 FOREIGN KEY(community,collection) REFERENCES shutterbud.community_collections(community,id)
);
CREATE INDEX sb_community_entries_post ON shutterbud.community_entries(post,community);
CREATE UNIQUE INDEX sb_one_restricted_post ON shutterbud.community_entries(post) WHERE restricted AND state<>'withdrawn';
CREATE TABLE shutterbud.community_rsvps(
 collection uuid NOT NULL REFERENCES shutterbud.community_collections(id),
 subject text NOT NULL REFERENCES shutterbud.profiles(subject),
 PRIMARY KEY(collection,subject)
);
CREATE TABLE shutterbud.community_activity(
 community uuid NOT NULL REFERENCES shutterbud.communities(id),
 hash text NOT NULL CHECK(hash ~ '^0x[0-9a-f]{64}$'),
 author text NOT NULL REFERENCES shutterbud.profiles(subject),
 state text NOT NULL DEFAULT 'visible' CHECK(state IN ('visible','hidden','withdrawn')),
 PRIMARY KEY(community,hash)
);
CREATE TABLE shutterbud.community_audit(
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 community uuid NOT NULL REFERENCES shutterbud.communities(id),
 actor text NOT NULL REFERENCES shutterbud.profiles(subject),
 action text NOT NULL CHECK(char_length(action)<=40),
 object text NOT NULL CHECK(char_length(object)<=100),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX sb_community_audit_actor ON shutterbud.community_audit(actor,created_at);
CREATE FUNCTION shutterbud.community_role(gid uuid,viewer text) RETURNS text
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT COALESCE((SELECT m.role FROM shutterbud.community_members m
 JOIN shutterbud.communities g ON g.id=m.community
 JOIN shutterbud.profiles p ON p.subject=m.subject AND p.status='active'
 JOIN shutterbud.profiles o ON o.subject=g.owner AND o.status='active'
 WHERE g.id=$1 AND g.state='active' AND m.subject=$2 AND m.state='active'
 AND NOT shutterbud.blocked(g.owner,$2)),'')
 $$;
CREATE FUNCTION shutterbud.community_visible(gid uuid,viewer text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT COALESCE((SELECT g.state='active' AND EXISTS(SELECT 1 FROM shutterbud.profiles p WHERE p.subject=$2 AND p.status='active')
 AND EXISTS(SELECT 1 FROM shutterbud.profiles o WHERE o.subject=g.owner AND o.status='active')
 AND NOT shutterbud.blocked(g.owner,$2)
 AND NOT EXISTS(SELECT 1 FROM shutterbud.community_members m WHERE m.community=g.id AND m.subject=$2 AND m.state='banned')
 AND (g.access='public' OR shutterbud.community_role(g.id,$2)<>'')
 FROM shutterbud.communities g WHERE g.id=$1),false)
 $$;
-- Existing owner/collaborator/public/follower access is preserved. A private
-- published post may additionally be explicitly shared with one restricted
-- community; all media and canonical-media delivery use this same function.
CREATE OR REPLACE FUNCTION shutterbud.post_visible(pid uuid,viewer text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT COALESCE((SELECT
 p.state<>'deleted'
 AND EXISTS(SELECT 1 FROM shutterbud.profiles v WHERE v.subject=$2 AND v.status='active')
 AND shutterbud.can_view(p.owner,$2)
 AND (
 p.owner=$2
 OR (EXISTS(SELECT 1 FROM shutterbud.collaborators c WHERE c.post_id=p.id AND c.actor=$2 AND (c.state='accepted' OR p.state='draft'))
 AND shutterbud.can_interact($2,p.owner) AND shutterbud.can_interact(p.owner,$2))
 OR (p.state='published' AND (
 p.audience='public'
 OR (p.audience='followers' AND EXISTS(SELECT 1 FROM shutterbud.follows f WHERE f.actor=$2 AND f.target=p.owner AND f.state='accepted'))
 OR (p.audience='private' AND EXISTS(
 SELECT 1 FROM shutterbud.community_entries e
 JOIN shutterbud.community_collections c ON c.id=e.collection AND c.state='active'
 JOIN shutterbud.communities g ON g.id=e.community AND g.access='restricted'
 WHERE e.post=p.id AND e.author=p.owner AND e.restricted AND e.state='visible'
 AND shutterbud.community_role(g.id,$2)<>'' AND shutterbud.community_role(g.id,p.owner)<>''
 AND NOT shutterbud.blocked(p.owner,$2)
 ))
 ))
 )
 FROM shutterbud.posts p WHERE p.id=$1),false)
 $$;
CREATE FUNCTION shutterbud.guard_restricted_publication() RETURNS trigger
 LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 BEGIN
 IF NEW.audience<>'private' AND EXISTS(SELECT 1 FROM shutterbud.community_entries e WHERE e.post=NEW.id AND e.restricted AND e.state<>'withdrawn') THEN
 RAISE EXCEPTION 'withdraw restricted community reference before changing audience' USING ERRCODE='23505';
 END IF;
 RETURN NEW;
 END $$;
CREATE TRIGGER sb_guard_restricted_publication BEFORE UPDATE OF audience ON shutterbud.posts
 FOR EACH ROW EXECUTE FUNCTION shutterbud.guard_restricted_publication();
