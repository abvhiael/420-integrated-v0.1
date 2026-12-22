
-- Private app-source notification journal. No message bodies, email addresses,
-- wallet bindings, device keys or push endpoints are recorded here.
CREATE TABLE IF NOT EXISTS smoke_signals.notification_preferences(
 recipient text NOT NULL REFERENCES smoke_signals.profiles(subject),
 kind text NOT NULL CHECK(kind IN ('follow','mention','like','reply','repost','quote')),
 channel text NOT NULL CHECK(channel IN ('in_app','email','push')),
 PRIMARY KEY(recipient,kind,channel));
CREATE TABLE IF NOT EXISTS smoke_signals.notification_events(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 actor text NOT NULL REFERENCES smoke_signals.profiles(subject),
 recipient text NOT NULL REFERENCES smoke_signals.profiles(subject),
 kind text NOT NULL CHECK(kind IN ('follow','mention','like','reply','repost','quote')),
 target uuid NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK(actor<>recipient),UNIQUE(actor,recipient,kind,target));
CREATE INDEX IF NOT EXISTS ss_notice_inbox ON smoke_signals.notification_events(recipient,created_at DESC,id);
CREATE INDEX IF NOT EXISTS ss_notice_actor ON smoke_signals.notification_events(actor,created_at);
CREATE TABLE IF NOT EXISTS smoke_signals.notification_reads(
 event_id uuid PRIMARY KEY REFERENCES smoke_signals.notification_events(id),read_at timestamptz NOT NULL DEFAULT clock_timestamp());
CREATE TABLE IF NOT EXISTS smoke_signals.notification_delivery(
 event_id uuid NOT NULL REFERENCES smoke_signals.notification_events(id),
 channel text NOT NULL CHECK(channel IN ('email','push')),
 status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','delivered','suppressed','dead')),
 attempts integer NOT NULL DEFAULT 0 CHECK(attempts BETWEEN 0 AND 6),
 next_attempt timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(event_id,channel));
CREATE INDEX IF NOT EXISTS ss_notice_due ON smoke_signals.notification_delivery(next_attempt,event_id) WHERE status='pending';
CREATE OR REPLACE FUNCTION smoke_signals.notice_current(a text,r text,k text,t uuid)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT a<>r AND EXISTS(SELECT 1 FROM smoke_signals.profiles WHERE subject=a AND status='active')
 AND EXISTS(SELECT 1 FROM smoke_signals.profiles WHERE subject=r AND status='active')
 AND NOT smoke_signals.is_blocked(a,r)
 AND NOT EXISTS(SELECT 1 FROM smoke_signals.mutes WHERE actor=r AND target=a)
 AND CASE WHEN k='follow' THEN t::text=r AND EXISTS(SELECT 1 FROM smoke_signals.accepted_followers WHERE author=r AND follower=a)
 ELSE smoke_signals.can_deliver_social(t,a,r) AND CASE
 WHEN k IN ('like','repost') THEN EXISTS(SELECT 1 FROM smoke_signals.engagement WHERE actor=a AND publication_id=t AND kind=k) AND EXISTS(SELECT 1 FROM smoke_signals.publications WHERE id=t AND author=r)
 WHEN k='reply' THEN EXISTS(SELECT 1 FROM smoke_signals.publications p JOIN smoke_signals.publications q ON q.id=p.parent_id WHERE p.id=t AND p.author=a AND q.author=r)
 WHEN k='quote' THEN EXISTS(SELECT 1 FROM smoke_signals.publications p JOIN smoke_signals.publications q ON q.id=p.quote_id WHERE p.id=t AND p.author=a AND q.author=r)
 WHEN k='mention' THEN EXISTS(SELECT 1 FROM smoke_signals.publications WHERE id=t AND author=a)
 ELSE false END END
$$;
CREATE OR REPLACE FUNCTION smoke_signals.enqueue_notice(a text,r text,k text,t uuid)
RETURNS void LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
DECLARE event_id uuid;
BEGIN
 IF NOT smoke_signals.notice_current(a,r,k,t) OR NOT EXISTS(SELECT 1 FROM smoke_signals.notification_preferences WHERE recipient=r AND kind=k) THEN RETURN; END IF;
 -- Source mutations are serialized by the existing socialLock. Bound fanout
 -- per sender AND recipient; a rejected alert never rejects the social action.
 IF (SELECT count(*) FROM smoke_signals.notification_events WHERE actor=a AND created_at>=clock_timestamp()-interval '1 hour')>=120 OR
    (SELECT count(*) FROM smoke_signals.notification_events WHERE recipient=r AND created_at>=clock_timestamp()-interval '1 hour')>=120 THEN RETURN; END IF;
 INSERT INTO smoke_signals.notification_events(actor,recipient,kind,target) VALUES(a,r,k,t)
 ON CONFLICT(actor,recipient,kind,target) DO NOTHING RETURNING id INTO event_id;
 IF event_id IS NOT NULL THEN
  INSERT INTO smoke_signals.notification_delivery(event_id,channel)
  SELECT event_id,p.channel FROM smoke_signals.notification_preferences p WHERE p.recipient=r AND p.kind=k AND p.channel IN ('email','push');
 END IF;
END $$;
CREATE OR REPLACE FUNCTION smoke_signals.follow_notice()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN PERFORM smoke_signals.enqueue_notice(NEW.follower,NEW.author,'follow',NEW.author::uuid); RETURN NEW; END $$;
DROP TRIGGER IF EXISTS ss_follow_notice ON smoke_signals.accepted_followers;
CREATE TRIGGER ss_follow_notice AFTER INSERT ON smoke_signals.accepted_followers FOR EACH ROW EXECUTE FUNCTION smoke_signals.follow_notice();
CREATE OR REPLACE FUNCTION smoke_signals.engagement_notice()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
DECLARE recipient text;
BEGIN
 IF NEW.kind IN ('like','repost') THEN
 SELECT author INTO recipient FROM smoke_signals.publications WHERE id=NEW.publication_id;
 PERFORM smoke_signals.enqueue_notice(NEW.actor,recipient,NEW.kind,NEW.publication_id);
 END IF;
 RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS ss_engagement_notice ON smoke_signals.engagement;
CREATE TRIGGER ss_engagement_notice AFTER INSERT ON smoke_signals.engagement FOR EACH ROW EXECUTE FUNCTION smoke_signals.engagement_notice();
