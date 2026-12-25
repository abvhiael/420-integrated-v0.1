-- Historical consent has no controller generation; require explicit renewal.
ALTER TABLE commerce_notification_preferences ADD COLUMN generation TEXT NOT NULL DEFAULT '';
ALTER TABLE commerce_notification_preferences ADD COLUMN external_enabled INTEGER NOT NULL DEFAULT 0 CHECK(external_enabled IN (0,1));
UPDATE commerce_notification_preferences SET enabled=0;
DELETE FROM commerce_notification_feed;
INSERT INTO migrations(version) VALUES(10);
