-- SB-16: scoped moderation authority and privacy-preserving safety decisions.
CREATE TABLE shutterbud.safety_authority(
 subject text PRIMARY KEY REFERENCES shutterbud.profiles(subject),
 scope text NOT NULL CHECK(scope IN ('content','account','all')),
 enabled boolean NOT NULL DEFAULT false,
 revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
 expires_at timestamptz NOT NULL
);
-- Independent verified maturity admission; no birth dates or identity documents.
CREATE TABLE shutterbud.safety_adults(
 subject text PRIMARY KEY REFERENCES shutterbud.profiles(subject),
 approved_until timestamptz NOT NULL,
 revoked boolean NOT NULL DEFAULT false
);
CREATE TABLE shutterbud.safety_restrictions(
 kind text NOT NULL CHECK(kind IN ('account','post','visual','live','comment')),
 target text NOT NULL CHECK(char_length(target)=36),
 hidden boolean NOT NULL DEFAULT false,
 sensitive boolean NOT NULL DEFAULT false,
 revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
 PRIMARY KEY(kind,target)
);
CREATE TABLE shutterbud.safety_cases(
 id uuid PRIMARY KEY, reporter text NOT NULL REFERENCES shutterbud.profiles(subject),
 subject text NOT NULL REFERENCES shutterbud.profiles(subject),
 kind text NOT NULL CHECK(kind IN ('account','post','visual','live','comment')),
 target text NOT NULL CHECK(char_length(target)=36),
 reason text NOT NULL CHECK(reason IN ('harassment','spam','impersonation','copyright','unsafe','age','advertising','other')),
 detail text NOT NULL CHECK(char_length(detail)<=1000),
 state text NOT NULL DEFAULT 'open' CHECK(state IN ('open','hidden','dismissed','appealed','upheld','restored')),
 reviewer text REFERENCES shutterbud.profiles(subject),
 appeal text NOT NULL DEFAULT '' CHECK(char_length(appeal)<=1000),
 decision text NOT NULL DEFAULT '' CHECK(char_length(decision)<=500),
 revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK(reporter<>subject)
);
CREATE INDEX sb_safety_queue ON shutterbud.safety_cases(state,created_at);
CREATE INDEX sb_safety_reporter ON shutterbud.safety_cases(reporter,created_at);
CREATE INDEX sb_safety_target ON shutterbud.safety_cases(kind,target,state);
CREATE UNIQUE INDEX sb_safety_duplicate ON shutterbud.safety_cases(reporter,kind,target,reason) WHERE state IN ('open','hidden','appealed','upheld');
-- Operator-verified canonical subject and wallet binding. Never self-asserted.
CREATE TABLE shutterbud.safety_identity(
 subject text PRIMARY KEY REFERENCES shutterbud.profiles(subject),
 canonical_subject text NOT NULL CHECK(canonical_subject ~ '^0x[0-9a-f]{64}$'),
 wallet text NOT NULL CHECK(wallet ~ '^0x[0-9a-f]{40}$'),
 approved_until timestamptz NOT NULL,
 revoked boolean NOT NULL DEFAULT false
);
CREATE TABLE shutterbud.safety_disputes(
 case_id uuid PRIMARY KEY REFERENCES shutterbud.safety_cases(id),
 canonical_id text UNIQUE NOT NULL CHECK(canonical_id ~ '^0x[0-9a-f]{64}$'),
 linked_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE shutterbud.safety_audit(
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 case_id uuid NOT NULL,
 actor text NOT NULL REFERENCES shutterbud.profiles(subject),
 action text NOT NULL CHECK(action IN ('report','hide','dismiss','appeal','uphold','restore','link-dispute')),
 revision bigint NOT NULL,
 at timestamptz NOT NULL DEFAULT clock_timestamp()
);
-- Audit contains only opaque case identity, transition, revision and time.
-- No report text, IP address, token, wallet or media appears in the audit.
CREATE FUNCTION shutterbud.safety_visible(k text,t text,v text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT NOT EXISTS(SELECT 1 FROM shutterbud.safety_restrictions r WHERE r.kind=$1 AND r.target=$2 AND
 (r.hidden OR (r.sensitive AND NOT EXISTS(SELECT 1 FROM shutterbud.safety_adults a WHERE a.subject=$3 AND NOT a.revoked AND a.approved_until>clock_timestamp()))))
 $$;
CREATE FUNCTION shutterbud.safety_hidden(k text,t text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT EXISTS(SELECT 1 FROM shutterbud.safety_restrictions r WHERE r.kind=$1 AND r.target=$2 AND r.hidden)
 $$;
CREATE FUNCTION shutterbud.safety_scope(a text,k text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT EXISTS(SELECT 1 FROM shutterbud.safety_authority x JOIN shutterbud.profiles p ON p.subject=x.subject AND p.status='active'
 WHERE x.subject=$1 AND NOT shutterbud.safety_hidden('account',x.subject) AND x.enabled AND x.expires_at>clock_timestamp() AND (x.scope='all' OR (x.scope='account' AND $2='account') OR (x.scope='content' AND $2<>'account')))
 $$;

CREATE OR REPLACE FUNCTION shutterbud.can_view(target text,viewer text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT COALESCE((SELECT p.status='active' AND shutterbud.safety_visible('account',p.subject,$2) AND NOT shutterbud.blocked(p.subject,viewer)
 AND NOT shutterbud.safety_hidden('account',viewer) AND NOT EXISTS(SELECT 1 FROM shutterbud.profiles v WHERE v.subject=viewer AND v.status<>'active')
 AND (p.subject=viewer OR p.public OR EXISTS(SELECT 1 FROM shutterbud.follows f JOIN shutterbud.profiles v ON v.subject=f.actor AND v.status='active' WHERE f.target=p.subject AND f.actor=viewer AND f.state='accepted'))
 FROM shutterbud.profiles p WHERE p.subject=target),false)
 $$;
CREATE OR REPLACE FUNCTION shutterbud.post_visible(pid uuid,viewer text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT COALESCE((SELECT
 p.state<>'deleted' AND shutterbud.safety_visible('post',p.id::text,$2)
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
CREATE OR REPLACE FUNCTION shutterbud.visual_live(vid uuid,viewer_id text) RETURNS boolean
 LANGUAGE sql VOLATILE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT EXISTS(SELECT 1 FROM shutterbud.visuals v WHERE v.id=$1 AND v.state='published' AND shutterbud.safety_visible('visual',v.id::text,$2)
 AND (v.expires_at IS NULL OR clock_timestamp()<v.expires_at) AND shutterbud.visual_audience(v.owner,$2,v.audience))
 $$;
CREATE OR REPLACE FUNCTION shutterbud.highlight_access(hid uuid,vid uuid,viewer_id text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT EXISTS(SELECT 1 FROM shutterbud.highlight_items i JOIN shutterbud.highlights h ON h.id=i.highlight_id
 JOIN shutterbud.visuals v ON v.id=i.visual_id WHERE h.id=$1 AND v.id=$2 AND v.owner=h.owner AND v.kind='exposure'
 AND v.state IN ('published','expired') AND shutterbud.safety_visible('visual',v.id::text,$3) AND shutterbud.visual_audience(h.owner,$3,h.audience)
 AND shutterbud.visual_audience(v.owner,$3,v.audience))
 $$;
CREATE OR REPLACE FUNCTION shutterbud.live_visible(rid uuid,viewer text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT COALESCE((SELECT
 EXISTS(SELECT 1 FROM shutterbud.profiles p WHERE p.subject=$2 AND p.status='active')
 AND EXISTS(SELECT 1 FROM shutterbud.profiles p WHERE p.subject=r.host AND p.status='active')
 AND shutterbud.safety_visible('live',r.id::text,$2) AND NOT shutterbud.blocked(r.host,$2) AND shutterbud.can_view(r.host,$2)
 AND NOT EXISTS(SELECT 1 FROM shutterbud.live_roles x WHERE x.room=r.id AND x.subject=$2 AND x.role='banned')
 AND (r.host=$2 OR r.audience='public' OR EXISTS(SELECT 1 FROM shutterbud.follows f WHERE f.actor=$2 AND f.target=r.host AND f.state='accepted'))
 AND ((r.state='live' AND r.deadline>clock_timestamp() AND r.heartbeat>clock_timestamp()-interval '60 seconds')
 OR (r.state='ended' AND r.recording AND r.ended_at>clock_timestamp()-interval '7 days'))
 FROM shutterbud.live_rooms r WHERE r.id=$1),false)
 $$;

CREATE OR REPLACE FUNCTION shutterbud.community_role(gid uuid,viewer text) RETURNS text
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT COALESCE((SELECT m.role FROM shutterbud.community_members m
 JOIN shutterbud.communities g ON g.id=m.community
 JOIN shutterbud.profiles p ON p.subject=m.subject AND p.status='active'
 JOIN shutterbud.profiles o ON o.subject=g.owner AND o.status='active'
 WHERE g.id=$1 AND g.state='active' AND m.subject=$2 AND m.state='active'
 AND NOT shutterbud.safety_hidden('account',g.owner) AND NOT shutterbud.safety_hidden('account',$2) AND NOT shutterbud.blocked(g.owner,$2)),'')
 $$;
CREATE OR REPLACE FUNCTION shutterbud.community_visible(gid uuid,viewer text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT COALESCE((SELECT g.state='active' AND EXISTS(SELECT 1 FROM shutterbud.profiles p WHERE p.subject=$2 AND p.status='active')
 AND EXISTS(SELECT 1 FROM shutterbud.profiles o WHERE o.subject=g.owner AND o.status='active')
 AND NOT shutterbud.safety_hidden('account',g.owner) AND NOT shutterbud.safety_hidden('account',$2) AND NOT shutterbud.blocked(g.owner,$2)
 AND NOT EXISTS(SELECT 1 FROM shutterbud.community_members m WHERE m.community=g.id AND m.subject=$2 AND m.state='banned')
 AND (g.access='public' OR shutterbud.community_role(g.id,$2)<>'')
 FROM shutterbud.communities g WHERE g.id=$1),false)
 $$;

-- Deletion and narrative retention run with constrained, fixed SQL. The
-- runtime cannot otherwise delete immutable live audit or media journal rows.
CREATE FUNCTION shutterbud.safety_delete_private(a text) RETURNS void
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,shutterbud AS $$
 BEGIN
 IF NOT EXISTS(SELECT 1 FROM shutterbud.profiles WHERE subject=a AND status='deleted') THEN
 RAISE EXCEPTION 'not deleted' USING ERRCODE='42501';
 END IF;
 DELETE FROM shutterbud.live_chat WHERE actor=a;
 DELETE FROM shutterbud.live_reports WHERE actor=a;
 DELETE FROM shutterbud.live_viewers WHERE subject=a;
 END $$;
CREATE FUNCTION shutterbud.safety_prune() RETURNS void
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,shutterbud AS $$
 BEGIN
 DELETE FROM shutterbud.safety_audit WHERE id IN(
 SELECT a.id FROM shutterbud.safety_audit a JOIN shutterbud.safety_cases c ON c.id=a.case_id
 WHERE a.at<clock_timestamp()-interval '365 days' AND c.state IN ('dismissed','restored')
 AND NOT EXISTS(SELECT 1 FROM shutterbud.safety_disputes d WHERE d.case_id=c.id)
 ORDER BY a.id LIMIT 500);
 END $$;
