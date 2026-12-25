-- SB-20 additive access paths; preserve every prior migration and durable ledger.
CREATE INDEX sb20_feed_expiry ON shutterbud.feed_snapshots(expires_at,id);
CREATE INDEX sb20_notice_retention ON shutterbud.notice_events(created_at,id);
CREATE INDEX sb20_comments_actor_rate ON shutterbud.post_comments(actor,created_at DESC);
CREATE INDEX sb20_posts_active_owner ON shutterbud.posts(owner) WHERE state<>'deleted';
CREATE INDEX sb20_notice_recipient_rate ON shutterbud.notice_events(recipient,created_at DESC);
CREATE INDEX sb20_canonical_pending ON shutterbud.canonical_media(subject,created_at,id) WHERE NOT withdrawn AND stage IN ('STAGED','PREPARED','UPLOADED');
