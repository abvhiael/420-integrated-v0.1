-- SB-15: local engagement projection; raw media stays in approved Media spool.
CREATE TABLE shutterbud.live_rooms(
 id uuid PRIMARY KEY, host text NOT NULL REFERENCES shutterbud.profiles(subject),
 stream_ref text UNIQUE NOT NULL CHECK(stream_ref ~ '^0x[0-9a-f]{64}$'),
 controller text NOT NULL CHECK(controller ~ '^0x[0-9a-f]{40}$'),
 title text NOT NULL CHECK(char_length(title) BETWEEN 1 AND 100),
 audience text NOT NULL CHECK(audience IN ('public','followers')),
 recording boolean NOT NULL, scoring_consent boolean NOT NULL,
 tip_offer uuid REFERENCES shutterbud.studio_offers(id),
 state text NOT NULL DEFAULT 'live' CHECK(state IN ('live','ended','terminated','expired')),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 deadline timestamptz NOT NULL DEFAULT clock_timestamp()+interval '20 minutes',
 heartbeat timestamptz NOT NULL DEFAULT clock_timestamp(),
 ended_at timestamptz,
 next_seq int NOT NULL DEFAULT 1 CHECK(next_seq BETWEEN 1 AND 121),
 total_ms int NOT NULL DEFAULT 0 CHECK(total_ms BETWEEN 0 AND 1200000),
 peak int NOT NULL DEFAULT 0 CHECK(peak BETWEEN 0 AND 100),
 purged boolean NOT NULL DEFAULT false,
 CHECK((state='live')=(ended_at IS NULL)), CHECK(NOT scoring_consent OR recording)
);
CREATE UNIQUE INDEX sb_live_one_host ON shutterbud.live_rooms(host) WHERE state='live';
CREATE INDEX sb_live_state ON shutterbud.live_rooms(state,deadline);
CREATE TABLE shutterbud.live_viewers(
 room uuid NOT NULL REFERENCES shutterbud.live_rooms(id), subject text NOT NULL REFERENCES shutterbud.profiles(subject),
 lease_until timestamptz NOT NULL, last_seen timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(room,subject)
);
CREATE TABLE shutterbud.live_roles(
 room uuid NOT NULL REFERENCES shutterbud.live_rooms(id), subject text NOT NULL REFERENCES shutterbud.profiles(subject),
 role text NOT NULL CHECK(role IN ('moderator','banned','muted','member')), PRIMARY KEY(room,subject)
);
CREATE TABLE shutterbud.live_chat(
 room uuid NOT NULL REFERENCES shutterbud.live_rooms(id), id bigint GENERATED ALWAYS AS IDENTITY,
 actor text NOT NULL REFERENCES shutterbud.profiles(subject), message text NOT NULL CHECK(char_length(message) BETWEEN 1 AND 500),
 hidden boolean NOT NULL DEFAULT false, created_at timestamptz NOT NULL DEFAULT clock_timestamp(), PRIMARY KEY(room,id)
);
CREATE INDEX sb_live_chat_rate ON shutterbud.live_chat(room,actor,created_at);
CREATE TABLE shutterbud.live_segments(
 room uuid NOT NULL REFERENCES shutterbud.live_rooms(id), seq int NOT NULL CHECK(seq BETWEEN 1 AND 120),
 source_hash text NOT NULL CHECK(source_hash ~ '^[0-9a-f]{64}$'), digest text NOT NULL CHECK(digest ~ '^[0-9a-f]{64}$'),
 bytes int NOT NULL CHECK(bytes BETWEEN 1 AND 1048576), duration_ms int NOT NULL CHECK(duration_ms BETWEEN 500 AND 10000),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(), PRIMARY KEY(room,seq)
);
CREATE TABLE shutterbud.live_reports(
 room uuid NOT NULL REFERENCES shutterbud.live_rooms(id), actor text NOT NULL REFERENCES shutterbud.profiles(subject),
 reason text NOT NULL CHECK(reason IN ('harassment','unsafe','rights','spam','other')),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(), PRIMARY KEY(room,actor)
);
CREATE TABLE shutterbud.live_audit(
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, room uuid NOT NULL REFERENCES shutterbud.live_rooms(id),
 actor text NOT NULL REFERENCES shutterbud.profiles(subject), action text NOT NULL CHECK(char_length(action)<=30),
 object text NOT NULL CHECK(char_length(object)<=80), created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
-- Only the independent operator can approve a score; the runtime cannot write
-- or issue any financial entitlement. The score is bound to exact recording.
CREATE TABLE shutterbud.live_reviews(
 room uuid PRIMARY KEY REFERENCES shutterbud.live_rooms(id),
 recording_hash text NOT NULL CHECK(recording_hash ~ '^[0-9a-f]{64}$'),
 policy_hash text NOT NULL CHECK(policy_hash ~ '^0x[0-9a-f]{64}$'),
 score int NOT NULL CHECK(score BETWEEN 0 AND 100),
 approved boolean NOT NULL, reviewed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE FUNCTION shutterbud.live_visible(rid uuid,viewer text) RETURNS boolean
 LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT COALESCE((SELECT
 EXISTS(SELECT 1 FROM shutterbud.profiles p WHERE p.subject=$2 AND p.status='active')
 AND EXISTS(SELECT 1 FROM shutterbud.profiles p WHERE p.subject=r.host AND p.status='active')
 AND NOT shutterbud.blocked(r.host,$2) AND shutterbud.can_view(r.host,$2)
 AND NOT EXISTS(SELECT 1 FROM shutterbud.live_roles x WHERE x.room=r.id AND x.subject=$2 AND x.role='banned')
 AND (r.host=$2 OR r.audience='public' OR EXISTS(SELECT 1 FROM shutterbud.follows f WHERE f.actor=$2 AND f.target=r.host AND f.state='accepted'))
 AND ((r.state='live' AND r.deadline>clock_timestamp() AND r.heartbeat>clock_timestamp()-interval '60 seconds')
 OR (r.state='ended' AND r.recording AND r.ended_at>clock_timestamp()-interval '7 days'))
 FROM shutterbud.live_rooms r WHERE r.id=$1),false)
 $$;
