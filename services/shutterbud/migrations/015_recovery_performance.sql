-- SB-20 additive access paths; preserve every prior migration and durable ledger.
CREATE INDEX sb20_feed_expiry ON shutterbud.feed_snapshots(expires_at,id);
CREATE INDEX sb20_notice_retention ON shutterbud.notice_events(created_at,id);
CREATE INDEX sb20_comments_actor_rate ON shutterbud.post_comments(actor,created_at DESC);
CREATE INDEX sb20_posts_active_owner ON shutterbud.posts(owner) WHERE state<>'deleted';
CREATE INDEX sb20_notice_recipient_rate ON shutterbud.notice_events(recipient,created_at DESC);
CREATE INDEX sb20_canonical_pending ON shutterbud.canonical_media(subject,created_at,id) WHERE NOT withdrawn AND stage IN ('STAGED','PREPARED','UPLOADED');

-- Retry state survives worker restart. No alteration to publication history.
ALTER TABLE shutterbud.posts ADD COLUMN schedule_attempts integer NOT NULL DEFAULT 0 CHECK(schedule_attempts BETWEEN 0 AND 10),
 ADD COLUMN schedule_retry_at timestamptz,
 ADD CONSTRAINT sb20_schedule_retry_state CHECK((schedule_attempts=0)=(schedule_retry_at IS NULL) AND (state='scheduled' OR schedule_attempts=0));
CREATE FUNCTION shutterbud.reset_schedule_retry() RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
BEGIN
 IF NEW.state<>'scheduled' OR NEW.scheduled_at IS DISTINCT FROM OLD.scheduled_at THEN
  NEW.schedule_attempts=0;NEW.schedule_retry_at=NULL;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER sb20_reset_schedule_retry BEFORE UPDATE ON shutterbud.posts FOR EACH ROW EXECUTE FUNCTION shutterbud.reset_schedule_retry();
CREATE INDEX sb20_due_retry ON shutterbud.posts((GREATEST(scheduled_at,COALESCE(schedule_retry_at,scheduled_at))),id) WHERE state='scheduled';
