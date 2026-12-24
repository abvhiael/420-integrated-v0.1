-- SB-08: bounded discovery snapshots and recipient-owned communication preferences.
CREATE INDEX sb_feed_order ON shutterbud.posts(published_at DESC,id DESC) WHERE state='published';
CREATE INDEX sb_feed_tags ON shutterbud.posts USING gin(hashtags) WHERE state='published';
CREATE TABLE shutterbud.feed_preferences(
 subject text PRIMARY KEY REFERENCES shutterbud.profiles(subject),
 personalized boolean NOT NULL DEFAULT false,
 interests text[] NOT NULL DEFAULT '{}' CHECK(cardinality(interests)<=12),
 excluded text[] NOT NULL DEFAULT '{}' CHECK(cardinality(excluded)<=30),
 hidden uuid[] NOT NULL DEFAULT '{}' CHECK(cardinality(hidden)<=200),
 revision bigint NOT NULL DEFAULT 1 CHECK(revision>0)
);
CREATE TABLE shutterbud.feed_snapshots(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), subject text NOT NULL REFERENCES shutterbud.profiles(subject),
 mode text NOT NULL CHECK(mode IN ('latest','following','discover','viewfinder','tag')),
 term text NOT NULL CHECK(length(term)<=80),
 ids uuid[] NOT NULL CHECK(cardinality(ids)<=1000),
 preference_revision bigint NOT NULL,
 expires_at timestamptz NOT NULL DEFAULT clock_timestamp()+interval '15 minutes'
);
CREATE INDEX sb_feed_snapshot_owner ON shutterbud.feed_snapshots(subject,expires_at);
CREATE TABLE shutterbud.notice_preferences(
 subject text PRIMARY KEY REFERENCES shutterbud.profiles(subject),
 in_app boolean NOT NULL DEFAULT true, push boolean NOT NULL DEFAULT false, email boolean NOT NULL DEFAULT false
);
CREATE TABLE shutterbud.notice_events(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 recipient text NOT NULL REFERENCES shutterbud.profiles(subject), actor text NOT NULL REFERENCES shutterbud.profiles(subject),
 kind text NOT NULL CHECK(kind IN ('like','comment','mention','follow')),
 target uuid NOT NULL, created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 read_at timestamptz, UNIQUE(recipient,actor,kind,target), CHECK(recipient<>actor)
);
CREATE INDEX sb_notice_actor_rate ON shutterbud.notice_events(actor,created_at);
CREATE INDEX sb_notice_recipient ON shutterbud.notice_events(recipient,created_at DESC,id);
CREATE TABLE shutterbud.notice_delivery(
 event_id uuid NOT NULL REFERENCES shutterbud.notice_events(id) ON DELETE CASCADE,
 channel text NOT NULL CHECK(channel IN ('push','email')),
 status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','delivered','suppressed','dead')),
 attempts int NOT NULL DEFAULT 0 CHECK(attempts BETWEEN 0 AND 6),
 next_attempt timestamptz NOT NULL DEFAULT clock_timestamp(), PRIMARY KEY(event_id,channel)
);
CREATE INDEX sb_notice_due ON shutterbud.notice_delivery(next_attempt,event_id) WHERE status='pending';
CREATE FUNCTION shutterbud.notice_current(a text,b text,k text,t uuid) RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 SELECT EXISTS(SELECT 1 FROM shutterbud.profiles WHERE subject=$1 AND status='active')
 AND EXISTS(SELECT 1 FROM shutterbud.profiles WHERE subject=$2 AND status='active')
 AND NOT shutterbud.blocked($1,$2)
 AND NOT EXISTS(SELECT 1 FROM shutterbud.controls WHERE actor=$2 AND target=$1 AND kind IN ('mute','restrict'))
 AND CASE $3 WHEN 'follow' THEN EXISTS(SELECT 1 FROM shutterbud.follows WHERE actor=$1 AND target=$2 AND state='accepted')
 ELSE EXISTS(SELECT 1 FROM shutterbud.posts p WHERE p.id=$4 AND p.state='published' AND shutterbud.post_visible(p.id,$2) AND shutterbud.post_visible(p.id,$1)
 AND (($3='like' AND p.owner=$2 AND EXISTS(SELECT 1 FROM shutterbud.post_likes WHERE post_id=p.id AND actor=$1))
 OR ($3='comment' AND p.owner=$2 AND EXISTS(SELECT 1 FROM shutterbud.post_comments WHERE post_id=p.id AND actor=$1))
 OR ($3='mention' AND p.owner=$1 AND EXISTS(SELECT 1 FROM shutterbud.profiles v WHERE v.subject=$2 AND v.handle=ANY(p.mentions)))))
 END
 $$;
CREATE FUNCTION shutterbud.queue_notice(a text,b text,k text,t uuid) RETURNS void LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 DECLARE eid uuid;
 BEGIN
 IF a=b OR NOT shutterbud.notice_current(a,b,k,t) THEN RETURN; END IF;
 IF (SELECT count(*) FROM shutterbud.notice_events n WHERE n.actor=a AND n.created_at>clock_timestamp()-interval '1 hour')>=300 OR (SELECT count(*) FROM shutterbud.notice_events n WHERE n.recipient=b AND n.created_at>clock_timestamp()-interval '1 hour')>=300 THEN RETURN; END IF;
 INSERT INTO shutterbud.notice_events(actor,recipient,kind,target) VALUES(a,b,k,t) ON CONFLICT DO NOTHING RETURNING id INTO eid;
 IF eid IS NULL THEN RETURN; END IF;
 INSERT INTO shutterbud.notice_delivery(event_id,channel)
 SELECT eid,x.channel FROM shutterbud.notice_preferences p CROSS JOIN LATERAL (VALUES('push',p.push),('email',p.email)) x(channel,onoff) WHERE p.subject=b AND x.onoff;
 END $$;
CREATE FUNCTION shutterbud.notice_trigger() RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 DECLARE recipient_id text;
 BEGIN
 IF TG_TABLE_NAME='posts' THEN
 IF NEW.state='published' THEN
 FOR recipient_id IN SELECT subject FROM shutterbud.profiles WHERE handle=ANY(NEW.mentions) AND status='active' LOOP
 PERFORM shutterbud.queue_notice(NEW.owner,recipient_id,'mention',NEW.id);
 END LOOP;
 END IF;
 ELSIF TG_TABLE_NAME='follows' THEN
 IF NEW.state='accepted' THEN PERFORM shutterbud.queue_notice(NEW.actor,NEW.target,'follow',NEW.actor::uuid); END IF;
 ELSE
 SELECT owner INTO recipient_id FROM shutterbud.posts WHERE id=NEW.post_id;
 PERFORM shutterbud.queue_notice(NEW.actor,recipient_id,CASE WHEN TG_TABLE_NAME='post_likes' THEN 'like' ELSE 'comment' END,NEW.post_id);
 END IF;
 RETURN NEW;
 END $$;
CREATE TRIGGER sb_notice_posts AFTER INSERT OR UPDATE OF state,mentions ON shutterbud.posts FOR EACH ROW EXECUTE FUNCTION shutterbud.notice_trigger();
CREATE TRIGGER sb_notice_follows AFTER INSERT OR UPDATE OF state ON shutterbud.follows FOR EACH ROW EXECUTE FUNCTION shutterbud.notice_trigger();
CREATE TRIGGER sb_notice_likes AFTER INSERT ON shutterbud.post_likes FOR EACH ROW EXECUTE FUNCTION shutterbud.notice_trigger();
CREATE TRIGGER sb_notice_comments AFTER INSERT ON shutterbud.post_comments FOR EACH ROW EXECUTE FUNCTION shutterbud.notice_trigger();
CREATE TABLE shutterbud.dm_preferences(
 subject text PRIMARY KEY REFERENCES shutterbud.profiles(subject), mode text NOT NULL CHECK(mode IN ('off','public','followers'))
);
CREATE TABLE shutterbud.dm_contexts(
 id uuid PRIMARY KEY, requester text NOT NULL REFERENCES shutterbud.profiles(subject), recipient text NOT NULL REFERENCES shutterbud.profiles(subject),
 state text NOT NULL DEFAULT 'prepared' CHECK(state IN ('prepared','requested','active','closed')), created_at timestamptz NOT NULL DEFAULT clock_timestamp(), CHECK(requester<>recipient)
);
CREATE UNIQUE INDEX dm_pair_open ON shutterbud.dm_contexts(LEAST(requester,recipient),GREATEST(requester,recipient)) WHERE state<>'closed';
CREATE INDEX dm_requester_time ON shutterbud.dm_contexts(requester,created_at);
CREATE INDEX dm_recipient_time ON shutterbud.dm_contexts(recipient,created_at);
CREATE TABLE shutterbud.dm_rate(subject text PRIMARY KEY REFERENCES shutterbud.profiles(subject), hour bigint NOT NULL, attempts int NOT NULL CHECK(attempts BETWEEN 1 AND 1200));
