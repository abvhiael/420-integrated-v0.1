-- R11 private operational state. Never enables public passenger or payment admission.
CREATE TABLE liftd.safety_duty_queue(
 kind text NOT NULL CHECK(kind IN ('incident','support')),
 case_id text NOT NULL,
 trip_id text NOT NULL REFERENCES liftd.trips(trip_id),
 created_at bigint NOT NULL CHECK(created_at>=0),
 severity text NOT NULL CHECK(severity IN ('critical','high','routine')),
 owner_id text,
 acknowledged_by text,
 acknowledged_at bigint,
 next_attempt bigint NOT NULL,
 lease_id text,
 lease_until bigint,
 attempts integer NOT NULL DEFAULT 0 CHECK(attempts>=0),
 PRIMARY KEY(kind,case_id),
 CHECK ((acknowledged_by IS NULL)=(acknowledged_at IS NULL))
);
CREATE INDEX safety_duty_due ON liftd.safety_duty_queue(next_attempt) WHERE acknowledged_at IS NULL;
INSERT INTO liftd.safety_duty_queue(kind,case_id,trip_id,created_at,severity,next_attempt)
 SELECT 'incident',incident_id,trip_id,created_at,CASE WHEN category IN ('medical','collision','threat') THEN 'critical' ELSE 'high' END,created_at FROM liftd.safety_incidents
 ON CONFLICT DO NOTHING;
INSERT INTO liftd.safety_duty_queue(kind,case_id,trip_id,created_at,severity,next_attempt)
 SELECT 'support',case_id,trip_id,created_at,CASE WHEN category='incident' THEN 'high' ELSE 'routine' END,created_at FROM liftd.support_cases WHERE status<>'CLOSED'
 ON CONFLICT DO NOTHING;
CREATE TABLE liftd.safety_delivery_receipts(
 kind text NOT NULL,case_id text NOT NULL,delivery_key text PRIMARY KEY CHECK(delivery_key ~ '^[a-f0-9]{64}$'),
 target text NOT NULL,receipt_id text NOT NULL UNIQUE,delivered_at bigint NOT NULL CHECK(delivered_at>=0),
 FOREIGN KEY(kind,case_id) REFERENCES liftd.safety_duty_queue(kind,case_id)
);
CREATE TABLE liftd.safety_control(
 singleton boolean PRIMARY KEY CHECK(singleton), state text NOT NULL CHECK(state IN ('PAUSED','SUSPENDED','RESTORED_PAUSED')),
 generation bigint NOT NULL CHECK(generation>=0), changed_at bigint NOT NULL CHECK(changed_at>=0)
);
INSERT INTO liftd.safety_control VALUES(true,'PAUSED',0,0);
CREATE TABLE liftd.safety_operations(
 command_id text PRIMARY KEY, actor_id text NOT NULL, binding_hash text NOT NULL CHECK(binding_hash ~ '^[a-f0-9]{64}$'),
 approval_id text UNIQUE, action text NOT NULL, result jsonb NOT NULL, recorded_at bigint NOT NULL CHECK(recorded_at>=0)
);
CREATE TABLE liftd.safety_audit_queue(
 event_id text PRIMARY KEY CHECK(event_id ~ '^[a-f0-9]{64}$'), event jsonb NOT NULL,
 receipt_id text UNIQUE, next_attempt bigint NOT NULL, attempts integer NOT NULL DEFAULT 0 CHECK(attempts>=0)
);
CREATE TABLE liftd.incident_evidence(
 incident_id text NOT NULL REFERENCES liftd.safety_incidents(incident_id),
 evidence_id text NOT NULL, actor_id text NOT NULL, digest text NOT NULL CHECK(digest ~ '^[a-f0-9]{64}$'),
 key_id text NOT NULL, iv bytea NOT NULL CHECK(octet_length(iv)=12),
 ciphertext bytea NOT NULL CHECK(octet_length(ciphertext) BETWEEN 1 AND 4096),
 tag bytea NOT NULL CHECK(octet_length(tag)=16), created_at bigint NOT NULL,
 PRIMARY KEY(incident_id,evidence_id)
);
CREATE TABLE liftd.safety_worker_status(
 worker text PRIMARY KEY, healthy boolean NOT NULL, failures integer NOT NULL CHECK(failures>=0),
 observed_at bigint NOT NULL, generation bigint NOT NULL CHECK(generation>=0)
);
ALTER TABLE liftd.fraud_cases ADD COLUMN hold_actor text;
ALTER TABLE liftd.fraud_cases ADD COLUMN hold_deadline bigint;
UPDATE liftd.fraud_cases SET hold_deadline=hold_until,hold_actor=(SELECT e.actor_id FROM liftd.fraud_events e WHERE e.case_id=fraud_cases.case_id AND e.action='hold' ORDER BY e.revision DESC LIMIT 1) WHERE hold_until IS NOT NULL;
CREATE TRIGGER immutable_safety_receipts BEFORE UPDATE OR DELETE ON liftd.safety_delivery_receipts FOR EACH ROW EXECUTE FUNCTION liftd.immutable_history();
CREATE TRIGGER immutable_safety_operations BEFORE UPDATE OR DELETE ON liftd.safety_operations FOR EACH ROW EXECUTE FUNCTION liftd.immutable_history();
CREATE TRIGGER immutable_incident_evidence BEFORE UPDATE OR DELETE ON liftd.incident_evidence FOR EACH ROW EXECUTE FUNCTION liftd.immutable_history();
REVOKE ALL ON liftd.safety_duty_queue,liftd.safety_delivery_receipts,liftd.safety_control,liftd.safety_operations,liftd.safety_audit_queue,liftd.incident_evidence,liftd.safety_worker_status FROM PUBLIC;
