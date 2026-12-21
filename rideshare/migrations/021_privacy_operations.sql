-- Global privacy lock serializes erasure with new evidence and financial holds.
CREATE FUNCTION liftd.privacy_protect_writer() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 PERFORM pg_advisory_xact_lock_shared(hashtextextended('liftd:privacy-retention',0));
 RETURN NULL;
END $$;
CREATE TRIGGER privacy_incident_writer BEFORE INSERT OR UPDATE ON liftd.safety_incidents FOR EACH STATEMENT EXECUTE FUNCTION liftd.privacy_protect_writer();
CREATE TRIGGER privacy_fraud_writer BEFORE INSERT OR UPDATE ON liftd.fraud_cases FOR EACH STATEMENT EXECUTE FUNCTION liftd.privacy_protect_writer();
CREATE TRIGGER privacy_support_writer BEFORE INSERT OR UPDATE ON liftd.support_cases FOR EACH STATEMENT EXECUTE FUNCTION liftd.privacy_protect_writer();
CREATE TRIGGER privacy_payment_writer BEFORE INSERT OR UPDATE ON liftd.payment_intents FOR EACH STATEMENT EXECUTE FUNCTION liftd.privacy_protect_writer();
CREATE TRIGGER privacy_route_writer BEFORE INSERT OR UPDATE ON liftd.private_locations FOR EACH STATEMENT EXECUTE FUNCTION liftd.privacy_protect_writer();
CREATE TABLE liftd.privacy_legal_holds(
 hold_id text PRIMARY KEY, trip_id text NOT NULL REFERENCES liftd.trips(trip_id),
 policy_digest text NOT NULL CHECK(policy_digest ~ '^[a-f0-9]{64}$'),
 approval_digest text NOT NULL UNIQUE CHECK(approval_digest ~ '^[a-f0-9]{64}$'),
 review_due bigint NOT NULL, released_at bigint, release_digest text UNIQUE,
 CHECK ((released_at IS NULL)=(release_digest IS NULL))
);
CREATE TRIGGER privacy_legal_writer BEFORE INSERT OR UPDATE ON liftd.privacy_legal_holds FOR EACH STATEMENT EXECUTE FUNCTION liftd.privacy_protect_writer();
CREATE FUNCTION liftd.privacy_legal_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' OR OLD.released_at IS NOT NULL OR NEW.hold_id<>OLD.hold_id OR NEW.trip_id<>OLD.trip_id OR NEW.policy_digest<>OLD.policy_digest OR NEW.approval_digest<>OLD.approval_digest OR NEW.review_due<>OLD.review_due OR NEW.released_at IS NULL THEN
 RAISE EXCEPTION 'immutable retention hold' USING ERRCODE='23514'; END IF; RETURN NEW;
END $$;
CREATE TRIGGER privacy_legal_guard BEFORE UPDATE OR DELETE ON liftd.privacy_legal_holds FOR EACH ROW EXECUTE FUNCTION liftd.privacy_legal_guard();
CREATE FUNCTION liftd.privacy_is_protected(t text) RETURNS boolean LANGUAGE sql STABLE AS $$
 SELECT t IS NOT NULL AND (
 EXISTS (SELECT 1 FROM liftd.safety_incidents WHERE trip_id=t) OR
 EXISTS (SELECT 1 FROM liftd.fraud_cases WHERE trip_id=t) OR
 EXISTS (SELECT 1 FROM liftd.support_cases WHERE trip_id=t AND (category='incident' OR status<>'CLOSED')) OR
 EXISTS (SELECT 1 FROM liftd.payment_intents WHERE trip_id=t) OR
 EXISTS (SELECT 1 FROM liftd.privacy_legal_holds WHERE trip_id=t AND released_at IS NULL))
$$;
CREATE FUNCTION liftd.privacy_erase_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.tombstoned AND NOT OLD.tombstoned THEN
  -- Callers must acquire the exclusive transaction lock before their first read.
  IF NOT pg_try_advisory_xact_lock(hashtextextended('liftd:privacy-retention',0)) THEN
   RAISE EXCEPTION 'retention lock unavailable' USING ERRCODE='55P03';
  END IF;
  IF NOT EXISTS(SELECT 1 FROM liftd.privacy_tombstones WHERE route_ref=OLD.route_ref) THEN RAISE EXCEPTION 'privacy tombstone journal required' USING ERRCODE='23514'; END IF;
  IF liftd.privacy_is_protected(OLD.trip_id) THEN RAISE EXCEPTION 'protected retention record' USING ERRCODE='23514'; END IF;
 END IF; RETURN NEW;
END $$;
CREATE TRIGGER privacy_erase_guard BEFORE UPDATE ON liftd.private_locations FOR EACH ROW EXECUTE FUNCTION liftd.privacy_erase_guard();
CREATE TABLE liftd.privacy_tombstones(
 route_ref text PRIMARY KEY REFERENCES liftd.private_locations(route_ref),
 binding_hash text NOT NULL CHECK(binding_hash ~ '^[a-f0-9]{64}$'),
 owner_receipt jsonb, recorded_at bigint NOT NULL CHECK(recorded_at>=0)
);
CREATE TABLE liftd.privacy_erasure_jobs(
 route_ref text PRIMARY KEY REFERENCES liftd.privacy_tombstones(route_ref),
 request_ref text NOT NULL, subject_ref text NOT NULL,
 next_attempt bigint NOT NULL, attempts integer NOT NULL DEFAULT 0,
 receipt jsonb, CHECK(attempts>=0)
);
ALTER TABLE liftd.privacy_requests DROP CONSTRAINT privacy_requests_status_check;
ALTER TABLE liftd.privacy_requests ADD CONSTRAINT privacy_requests_status_check CHECK(status IN ('OPEN','BLOCKED_HOLD','PENDING_ERASURE','FULFILLED','DENIED'));
CREATE TABLE liftd.privacy_request_routes(request_id text NOT NULL REFERENCES liftd.privacy_requests(request_id),route_ref text NOT NULL REFERENCES liftd.privacy_erasure_jobs(route_ref),PRIMARY KEY(request_id,route_ref));
REVOKE ALL ON liftd.privacy_request_routes FROM PUBLIC;
CREATE TABLE liftd.privacy_worker(
 singleton boolean PRIMARY KEY CHECK(singleton), next_run bigint NOT NULL DEFAULT 0,
 last_success bigint, failures integer NOT NULL DEFAULT 0 CHECK(failures>=0)
);
INSERT INTO liftd.privacy_worker(singleton) VALUES(true);
CREATE TABLE liftd.privacy_alerts(
 alert_id text PRIMARY KEY, code text NOT NULL CHECK(code IN ('PRIVACY_SWEEP_FAILURE','PRIVACY_REQUEST_OVERDUE','PRIVACY_ERASURE_PENDING')),
 count integer NOT NULL CHECK(count>0), next_attempt bigint NOT NULL, attempts integer NOT NULL DEFAULT 0, receipt_id text UNIQUE
);
CREATE TRIGGER immutable_privacy_tombstones BEFORE UPDATE OR DELETE ON liftd.privacy_tombstones FOR EACH ROW EXECUTE FUNCTION liftd.immutable_history();
REVOKE ALL ON liftd.privacy_legal_holds,liftd.privacy_tombstones,liftd.privacy_erasure_jobs,liftd.privacy_worker,liftd.privacy_alerts FROM PUBLIC;
REVOKE ALL ON FUNCTION liftd.privacy_protect_writer(),liftd.privacy_legal_guard(),liftd.privacy_is_protected(text),liftd.privacy_erase_guard() FROM PUBLIC;
