CREATE SCHEMA liftd_privacy_owner;
REVOKE ALL ON SCHEMA liftd_privacy_owner FROM PUBLIC;
CREATE TABLE liftd_privacy_owner.tombstones(
 route_ref text PRIMARY KEY,binding_hash text NOT NULL CHECK(binding_hash ~ '^[a-f0-9]{64}$'),
 subject_ref text NOT NULL,receipt_id text NOT NULL UNIQUE,recorded_at bigint NOT NULL CHECK(recorded_at>=0)
);
CREATE TABLE liftd_privacy_owner.alerts(alert_id text PRIMARY KEY,binding_hash text NOT NULL,receipt jsonb NOT NULL);
CREATE FUNCTION liftd_privacy_owner.immutable() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RAISE EXCEPTION 'immutable privacy journal' USING ERRCODE='23514';END$$;
CREATE TRIGGER immutable_tombstones BEFORE UPDATE OR DELETE ON liftd_privacy_owner.tombstones FOR EACH ROW EXECUTE FUNCTION liftd_privacy_owner.immutable();
CREATE TRIGGER immutable_alerts BEFORE UPDATE OR DELETE ON liftd_privacy_owner.alerts FOR EACH ROW EXECUTE FUNCTION liftd_privacy_owner.immutable();
REVOKE ALL ON ALL TABLES IN SCHEMA liftd_privacy_owner FROM PUBLIC;
REVOKE ALL ON FUNCTION liftd_privacy_owner.immutable() FROM PUBLIC;
