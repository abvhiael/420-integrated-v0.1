-- SB-06: durable short-form media, expiry and explicit highlight retention.
CREATE TABLE shutterbud.visuals(
 id uuid PRIMARY KEY, owner text NOT NULL REFERENCES shutterbud.profiles(subject),
 kind text NOT NULL CHECK(kind IN ('exposure','reel')),
 audience text NOT NULL CHECK(audience IN ('private','followers','public')),
 caption text NOT NULL CHECK(char_length(caption)<=2200),
 state text NOT NULL DEFAULT 'draft' CHECK(state IN ('draft','published','expired','deleted')),
 published_at timestamptz, expires_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK((state IN ('published','expired'))=(published_at IS NOT NULL)),
 CHECK((kind='exposure' AND published_at IS NOT NULL)=(expires_at IS NOT NULL)),
 CHECK(expires_at IS NULL OR expires_at=published_at+interval '24 hours')
);
CREATE INDEX sb_visual_owner ON shutterbud.visuals(owner,state,id);
CREATE INDEX sb_visual_expiry ON shutterbud.visuals(expires_at) WHERE state='published' AND kind='exposure';
CREATE TABLE shutterbud.visual_frames(
 visual_id uuid NOT NULL REFERENCES shutterbud.visuals(id), slot int NOT NULL CHECK(slot BETWEEN 1 AND 10),
 mime text NOT NULL CHECK(mime IN ('image/png','video/webm')),
 content bytea NOT NULL CHECK(octet_length(content) BETWEEN 1 AND 12582912),
 alt text NOT NULL CHECK(char_length(alt) BETWEEN 1 AND 300),
 captions text NOT NULL CHECK(char_length(captions)<=6000),
 duration_ms int NOT NULL CHECK(duration_ms BETWEEN 0 AND 60000),
 preview bytea CHECK(octet_length(preview) BETWEEN 1 AND 2097152),
 PRIMARY KEY(visual_id,slot),
 CHECK((mime='image/png' AND duration_ms=0 AND captions='' AND preview IS NULL) OR
 (mime='video/webm' AND duration_ms>0 AND captions<>'' AND preview IS NOT NULL))
);
CREATE TABLE shutterbud.visual_uploads(
 id uuid PRIMARY KEY, visual_id uuid NOT NULL REFERENCES shutterbud.visuals(id),
 slot int NOT NULL CHECK(slot BETWEEN 1 AND 10), mime text NOT NULL CHECK(mime IN ('image/png','image/jpeg','video/webm')),
 total int NOT NULL CHECK(total BETWEEN 1 AND 12582912),
 digest text NOT NULL CHECK(digest ~ '^[0-9a-f]{64}$'),
 alt text NOT NULL CHECK(char_length(alt) BETWEEN 1 AND 300),
 captions text NOT NULL CHECK(char_length(captions)<=6000),
 data bytea NOT NULL DEFAULT ''::bytea,
 received int NOT NULL DEFAULT 0,
 state text NOT NULL DEFAULT 'pending' CHECK(state IN ('pending','complete')),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK(received BETWEEN 0 AND total),
 CHECK((state='pending' AND octet_length(data)=received) OR (state='complete' AND received=total AND octet_length(data)=0)),
 UNIQUE(visual_id,slot)
);
CREATE INDEX sb_upload_retention ON shutterbud.visual_uploads(updated_at) WHERE state='pending';
CREATE TABLE shutterbud.visual_views(
 visual_id uuid NOT NULL REFERENCES shutterbud.visuals(id),
 viewer text NOT NULL REFERENCES shutterbud.profiles(subject),
 viewed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(visual_id,viewer)
);
CREATE TABLE shutterbud.highlights(
 id uuid PRIMARY KEY, owner text NOT NULL REFERENCES shutterbud.profiles(subject),
 title text NOT NULL CHECK(char_length(title) BETWEEN 1 AND 80),
 audience text NOT NULL CHECK(audience IN ('private','followers','public'))
);
CREATE TABLE shutterbud.highlight_items(
 highlight_id uuid NOT NULL REFERENCES shutterbud.highlights(id) ON DELETE CASCADE,
 visual_id uuid NOT NULL REFERENCES shutterbud.visuals(id),
 position int NOT NULL CHECK(position BETWEEN 1 AND 30),
 PRIMARY KEY(highlight_id,visual_id), UNIQUE(highlight_id,position)
);
CREATE INDEX sb_highlight_visual ON shutterbud.highlight_items(visual_id);
CREATE FUNCTION shutterbud.visual_audience(owner_id text,viewer_id text,aud text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT EXISTS(SELECT 1 FROM shutterbud.profiles a WHERE a.subject=$2 AND a.status='active')
 AND shutterbud.can_view($1,$2) AND ($1=$2 OR $3='public' OR ($3='followers' AND EXISTS(SELECT 1 FROM shutterbud.follows f WHERE f.actor=$2 AND f.target=$1 AND f.state='accepted')))
 $$;
-- A live exposure is visible strictly before the expiry instant, independent of the cleanup worker.
CREATE FUNCTION shutterbud.visual_live(vid uuid,viewer_id text) RETURNS boolean
 LANGUAGE sql VOLATILE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT EXISTS(SELECT 1 FROM shutterbud.visuals v WHERE v.id=$1 AND v.state='published'
 AND (v.expires_at IS NULL OR clock_timestamp()<v.expires_at) AND shutterbud.visual_audience(v.owner,$2,v.audience))
 $$;
-- Highlight access intersects the original audience and the highlight audience; never widens it.
CREATE FUNCTION shutterbud.highlight_access(hid uuid,vid uuid,viewer_id text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT EXISTS(SELECT 1 FROM shutterbud.highlight_items i JOIN shutterbud.highlights h ON h.id=i.highlight_id
 JOIN shutterbud.visuals v ON v.id=i.visual_id WHERE h.id=$1 AND v.id=$2 AND v.owner=h.owner AND v.kind='exposure'
 AND v.state IN ('published','expired') AND shutterbud.visual_audience(h.owner,$3,h.audience)
 AND shutterbud.visual_audience(v.owner,$3,v.audience))
 $$;
