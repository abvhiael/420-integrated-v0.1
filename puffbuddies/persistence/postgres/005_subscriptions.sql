SET LOCAL search_path TO puffbuddies, pg_catalog;
CREATE TABLE record_subscription PARTITION OF records FOR VALUES IN ('subscription');
