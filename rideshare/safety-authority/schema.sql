-- Independent safety authority database, not part of LIFTd app migrations.
CREATE SCHEMA liftd_safety_owner;
REVOKE ALL ON SCHEMA liftd_safety_owner FROM PUBLIC;
CREATE TABLE liftd_safety_owner.receipts(
 operation text NOT NULL CHECK(operation IN ('audit','deliver','worker_alert','drill')),
 effect_key text NOT NULL, binding_hash text NOT NULL CHECK(binding_hash ~ '^[a-f0-9]{64}$'),
 binding jsonb NOT NULL, result jsonb NOT NULL, recorded_at bigint NOT NULL CHECK(recorded_at>=0),
 PRIMARY KEY(operation,effect_key)
);
CREATE FUNCTION liftd_safety_owner.immutable_receipt() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RAISE EXCEPTION 'immutable safety receipt' USING ERRCODE='23514'; END$$;
CREATE TRIGGER immutable_safety_receipt BEFORE UPDATE OR DELETE ON liftd_safety_owner.receipts FOR EACH ROW EXECUTE FUNCTION liftd_safety_owner.immutable_receipt();
REVOKE ALL ON ALL TABLES IN SCHEMA liftd_safety_owner FROM PUBLIC;
REVOKE ALL ON FUNCTION liftd_safety_owner.immutable_receipt() FROM PUBLIC;
