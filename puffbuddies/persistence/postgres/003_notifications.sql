SET LOCAL search_path TO puffbuddies, pg_catalog;
CREATE TABLE record_notification_event PARTITION OF records FOR VALUES IN ('notification_event');
CREATE TABLE record_notification_preferences PARTITION OF records FOR VALUES IN ('notification_preferences');
CREATE INDEX notification_recipient ON record_notification_event ((value::jsonb->>'left_profile_id'));
CREATE INDEX notification_status ON record_notification_event ((value::jsonb->>'status'));
