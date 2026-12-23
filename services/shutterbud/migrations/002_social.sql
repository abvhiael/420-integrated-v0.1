-- SB-04: application-owned graph, bounded profile images and private controls.
ALTER TABLE shutterbud.profiles ADD COLUMN avatar bytea CHECK(octet_length(avatar)<=2097152);
ALTER TABLE shutterbud.profiles ADD COLUMN banner bytea CHECK(octet_length(banner)<=2097152);
ALTER TABLE shutterbud.profiles ADD CONSTRAINT sb_deleted_images CHECK(status<>'deleted' OR (avatar IS NULL AND banner IS NULL));
CREATE TABLE shutterbud.follows (
 actor text NOT NULL REFERENCES shutterbud.profiles(subject),
 target text NOT NULL REFERENCES shutterbud.profiles(subject),
 state text NOT NULL CHECK(state IN ('pending','accepted')),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(actor,target), CHECK(actor<>target)
);
CREATE INDEX sb_follow_target ON shutterbud.follows(target,state,actor);
CREATE TABLE shutterbud.controls (
 actor text NOT NULL REFERENCES shutterbud.profiles(subject),
 target text NOT NULL REFERENCES shutterbud.profiles(subject),
 kind text NOT NULL CHECK(kind IN ('block','restrict','mute')),
 PRIMARY KEY(actor,target,kind), CHECK(actor<>target)
);
CREATE INDEX sb_control_target ON shutterbud.controls(target,actor,kind);
CREATE INDEX sb_discovery ON shutterbud.profiles(handle) WHERE status='active' AND public AND discoverable;
CREATE FUNCTION shutterbud.blocked(a text,b text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT EXISTS(SELECT 1 FROM shutterbud.controls c WHERE c.kind='block' AND ((c.actor=a AND c.target=b) OR (c.actor=b AND c.target=a)))
 $$;
CREATE FUNCTION shutterbud.can_view(target text,viewer text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT COALESCE((SELECT p.status='active' AND NOT shutterbud.blocked(p.subject,viewer)
 AND NOT EXISTS(SELECT 1 FROM shutterbud.profiles v WHERE v.subject=viewer AND v.status<>'active')
 AND (p.subject=viewer OR p.public OR EXISTS(SELECT 1 FROM shutterbud.follows f JOIN shutterbud.profiles v ON v.subject=f.actor AND v.status='active' WHERE f.target=p.subject AND f.actor=viewer AND f.state='accepted'))
 FROM shutterbud.profiles p WHERE p.subject=target),false)
 $$;
-- Future interaction endpoints must enforce this directional restriction in addition to visibility.
CREATE FUNCTION shutterbud.can_interact(actor text,target text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT shutterbud.can_view(target,actor) AND EXISTS(SELECT 1 FROM shutterbud.profiles p WHERE p.subject=actor AND p.status='active')
 AND NOT EXISTS(SELECT 1 FROM shutterbud.controls c WHERE c.actor=target AND c.target=actor AND c.kind='restrict')
 $$;
