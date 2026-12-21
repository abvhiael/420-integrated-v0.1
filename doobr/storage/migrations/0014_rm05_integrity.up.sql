-- RM05: guard existing state transitions; no public or regulated route activation.
-- Local suspension is an independent veto, never a policy authorization.
CREATE TABLE doobr_private.lifecycle_control (
 tenant_id uuid PRIMARY KEY REFERENCES doobr_private.tenants(tenant_id),
 suspended boolean NOT NULL DEFAULT true,
 changed_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE doobr_private.lifecycle_history (
 tenant_id uuid NOT NULL, order_id uuid NOT NULL, revision bigint NOT NULL CHECK(revision>1),
 prior_state text NOT NULL, next_state text NOT NULL, recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(tenant_id,order_id,revision),
 FOREIGN KEY(tenant_id,order_id) REFERENCES doobr_private.delivery_orders(tenant_id,order_id),
 CHECK(prior_state<>next_state)
);
DO $rm05$
DECLARE t text;
BEGIN
 FOREACH t IN ARRAY ARRAY['lifecycle_control','lifecycle_history'] LOOP
  EXECUTE format('ALTER TABLE doobr_private.%I ENABLE ROW LEVEL SECURITY',t);
  EXECUTE format('ALTER TABLE doobr_private.%I FORCE ROW LEVEL SECURITY',t);
  EXECUTE format('CREATE POLICY tenant_isolation ON doobr_private.%I USING (tenant_id=nullif(current_setting(''doobr.tenant_id'',true),'''')::uuid) WITH CHECK (tenant_id=nullif(current_setting(''doobr.tenant_id'',true),'''')::uuid)',t);
 END LOOP;
END $rm05$;
-- Existing rows are not silently approved. Dedicated operator provisioning is required.
ALTER TABLE doobr_private.custody_evidence ADD COLUMN command_ref uuid;
ALTER TABLE doobr_private.custody_evidence ADD CONSTRAINT custody_command_unique UNIQUE(tenant_id,command_ref);
ALTER TABLE doobr_private.custody_evidence ADD CONSTRAINT custody_command_fk FOREIGN KEY(tenant_id,command_ref)
 REFERENCES doobr_private.order_commands(tenant_id,command_id) DEFERRABLE INITIALLY DEFERRED;
ALTER TABLE doobr_private.dispatch_offers ADD CONSTRAINT dispatch_offer_binding UNIQUE(tenant_id,offer_id,order_id,courier_id,requested_units);
ALTER TABLE doobr_private.dispatch_assignments ADD CONSTRAINT dispatch_assignment_binding
 FOREIGN KEY(tenant_id,offer_id,order_id,courier_id,reserved_units)
 REFERENCES doobr_private.dispatch_offers(tenant_id,offer_id,order_id,courier_id,requested_units);

CREATE FUNCTION doobr_private.assert_lifecycle_control(t uuid) RETURNS void
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $guard$
DECLARE stopped boolean;
BEGIN
 IF t IS DISTINCT FROM nullif(current_setting('doobr.tenant_id',true),'')::uuid THEN
  RAISE EXCEPTION 'lifecycle tenant mismatch';
 END IF;
 SELECT suspended INTO stopped FROM doobr_private.lifecycle_control WHERE tenant_id=t FOR SHARE;
 IF stopped IS DISTINCT FROM false THEN RAISE EXCEPTION 'lifecycle suspended or not provisioned'; END IF;
END $guard$;
CREATE FUNCTION doobr_private.guard_order_state() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $guard$
BEGIN
 IF NEW.state=OLD.state THEN
  IF NEW.revision<>OLD.revision OR NEW.retailer_order_ref IS DISTINCT FROM OLD.retailer_order_ref THEN
   RAISE EXCEPTION 'revision or retailer binding without transition';
  END IF;
  RETURN NEW;
 END IF;
 PERFORM doobr_private.assert_lifecycle_control(NEW.tenant_id);
 IF NEW.revision<>OLD.revision+1 OR NOT (
  (OLD.state='DRAFT' AND NEW.state IN ('ELIGIBILITY_PENDING','CANCELLED','EXPIRED')) OR
  (OLD.state='ELIGIBILITY_PENDING' AND NEW.state IN ('ELIGIBLE','CANCELLED','EXPIRED')) OR
  (OLD.state='ELIGIBLE' AND NEW.state IN ('RETAILER_READY','CANCELLED')) OR
  (OLD.state='RETAILER_READY' AND NEW.state='OFFERED') OR
  (OLD.state='OFFERED' AND NEW.state IN ('ASSIGNED','RETAILER_READY')) OR
  (OLD.state='ASSIGNED' AND NEW.state IN ('PICKED_UP','RETAILER_READY')) OR
  (OLD.state='PICKED_UP' AND NEW.state='IN_TRANSIT') OR
  (OLD.state='IN_TRANSIT' AND NEW.state='HANDOFF_PENDING') OR
  (OLD.state='HANDOFF_PENDING' AND NEW.state IN ('DELIVERED','DELIVERY_FAILED')) OR
  (OLD.state='DELIVERED' AND NEW.state IN ('CLOSED','DISPUTED')) OR
  (OLD.state='DELIVERY_FAILED' AND NEW.state='RETURN_REQUIRED') OR
  (OLD.state='RETURN_REQUIRED' AND NEW.state='RETURNED') OR
  (OLD.state='RETURNED' AND NEW.state='RECONCILED')
 ) THEN RAISE EXCEPTION 'illegal lifecycle edge or revision'; END IF;
 IF NEW.retailer_order_ref IS DISTINCT FROM OLD.retailer_order_ref AND
    NOT (OLD.state='DRAFT' AND NEW.state='ELIGIBILITY_PENDING' AND OLD.retailer_order_ref IS NULL AND NEW.retailer_order_ref IS NOT NULL) THEN
  RAISE EXCEPTION 'retailer binding immutable';
 END IF;
 -- Location is no longer usable after release, delivery or return. Capacity is
 -- held during unresolved return reconciliation, released on delivery/reconciliation.
 IF NEW.state NOT IN ('ASSIGNED','PICKED_UP','IN_TRANSIT','HANDOFF_PENDING','DELIVERY_FAILED','RETURN_REQUIRED') THEN
  UPDATE doobr_private.location_permissions SET state='REVOKED',revoked_at=clock_timestamp()
   WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id AND state='GRANTED';
 END IF;
 IF NEW.state IN ('DELIVERED','RECONCILED') THEN
  UPDATE doobr_private.dispatch_offers o SET state='RELEASED',decided_at=clock_timestamp()
   FROM doobr_private.dispatch_assignments a WHERE a.tenant_id=NEW.tenant_id AND a.order_id=NEW.order_id
    AND a.state='ACTIVE' AND o.tenant_id=a.tenant_id AND o.offer_id=a.offer_id AND o.state='ACCEPTED';
  UPDATE doobr_private.dispatch_assignments SET state='RELEASED',released_at=clock_timestamp()
   WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id AND state='ACTIVE';
 END IF;
 RETURN NEW;
END $guard$;
CREATE TRIGGER rm05_guard_order BEFORE UPDATE OF state,revision,retailer_order_ref
 ON doobr_private.delivery_orders FOR EACH ROW EXECUTE FUNCTION doobr_private.guard_order_state();

CREATE FUNCTION doobr_private.record_lifecycle_history() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $history$
BEGIN
 IF NEW.state<>OLD.state THEN
  INSERT INTO doobr_private.lifecycle_history(tenant_id,order_id,revision,prior_state,next_state)
   VALUES(NEW.tenant_id,NEW.order_id,NEW.revision,OLD.state,NEW.state);
 END IF;
 RETURN NEW;
END $history$;
CREATE TRIGGER rm05_history AFTER UPDATE OF state ON doobr_private.delivery_orders
 FOR EACH ROW EXECUTE FUNCTION doobr_private.record_lifecycle_history();
CREATE TRIGGER rm05_history_immutable BEFORE UPDATE OR DELETE ON doobr_private.lifecycle_history
 FOR EACH ROW EXECUTE FUNCTION doobr_private.block_audit_modification();

CREATE FUNCTION doobr_private.check_lifecycle_receipt() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $receipt$
DECLARE action_expected text; receipt doobr_private.order_commands%ROWTYPE;
BEGIN
 IF OLD.state=NEW.state THEN RETURN NEW; END IF;
 IF NEW.state='ELIGIBILITY_PENDING' THEN
  IF NOT EXISTS(SELECT 1 FROM doobr_private.retailer_prepaid_evidence p WHERE p.tenant_id=NEW.tenant_id AND p.order_id=NEW.order_id AND p.retailer_order_ref=NEW.retailer_order_ref)
   THEN RAISE EXCEPTION 'admission evidence absent'; END IF;
 ELSIF NEW.state='OFFERED' THEN
  IF NOT EXISTS(SELECT 1 FROM doobr_private.dispatch_offers o WHERE o.tenant_id=NEW.tenant_id AND o.order_id=NEW.order_id AND o.region_id=NEW.region_id AND o.state='OFFERED')
   THEN RAISE EXCEPTION 'offer evidence absent'; END IF;
 ELSIF NEW.state='ASSIGNED' THEN
  IF NOT EXISTS(SELECT 1 FROM doobr_private.dispatch_assignments a JOIN doobr_private.dispatch_offers o USING(tenant_id,offer_id)
   WHERE a.tenant_id=NEW.tenant_id AND a.order_id=NEW.order_id AND a.state='ACTIVE' AND o.state='ACCEPTED' AND o.region_id=NEW.region_id)
   THEN RAISE EXCEPTION 'assignment evidence absent'; END IF;
 ELSIF NEW.state='RETAILER_READY' AND OLD.state IN ('OFFERED','ASSIGNED') THEN
  IF EXISTS(SELECT 1 FROM doobr_private.dispatch_offers o WHERE o.tenant_id=NEW.tenant_id AND o.order_id=NEW.order_id AND o.state IN ('OFFERED','ACCEPTED'))
     OR EXISTS(SELECT 1 FROM doobr_private.dispatch_assignments a WHERE a.tenant_id=NEW.tenant_id AND a.order_id=NEW.order_id AND a.state='ACTIVE')
     OR NOT EXISTS(SELECT 1 FROM doobr_private.dispatch_offers o WHERE o.tenant_id=NEW.tenant_id AND o.order_id=NEW.order_id AND o.state IN ('DECLINED','EXPIRED','RELEASED'))
   THEN RAISE EXCEPTION 'release evidence inconsistent'; END IF;
 ELSE
  action_expected:=CASE NEW.state WHEN 'ELIGIBLE' THEN 'APPROVE_ELIGIBILITY' WHEN 'RETAILER_READY' THEN 'READY_PICKUP'
    WHEN 'PICKED_UP' THEN 'PICKUP' WHEN 'IN_TRANSIT' THEN 'START_TRANSIT' WHEN 'HANDOFF_PENDING' THEN 'START_HANDOFF'
    WHEN 'DELIVERED' THEN 'DELIVER' WHEN 'CLOSED' THEN 'CLOSE' WHEN 'DELIVERY_FAILED' THEN 'FAIL_DELIVERY'
    WHEN 'RETURN_REQUIRED' THEN 'REQUIRE_RETURN' WHEN 'RETURNED' THEN 'RETURN' WHEN 'RECONCILED' THEN 'RECONCILE'
    WHEN 'CANCELLED' THEN 'CANCEL' WHEN 'EXPIRED' THEN 'EXPIRE' WHEN 'DISPUTED' THEN 'DISPUTE' END;
  SELECT * INTO receipt FROM doobr_private.order_commands WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id
    AND applied_revision=NEW.revision AND expected_revision=OLD.revision AND target_state=NEW.state AND action=action_expected;
  IF NOT FOUND THEN RAISE EXCEPTION 'matching lifecycle command absent'; END IF;
  IF action_expected IN ('PICKUP','DELIVER') AND NOT EXISTS(
     SELECT 1 FROM doobr_private.custody_evidence e WHERE e.tenant_id=NEW.tenant_id AND e.order_id=NEW.order_id
      AND e.command_ref=receipt.command_id AND e.evidence_type=CASE action_expected WHEN 'PICKUP' THEN 'PICKUP' ELSE 'HANDOFF' END)
     THEN RAISE EXCEPTION 'matching custody proof absent'; END IF;
  IF action_expected IN ('FAIL_DELIVERY','REQUIRE_RETURN','RETURN','RECONCILE') AND NOT EXISTS(
    SELECT 1 FROM doobr_private.return_events e JOIN doobr_private.return_cases k USING(tenant_id,order_id)
    WHERE e.tenant_id=NEW.tenant_id AND e.order_id=NEW.order_id AND e.command_id=receipt.command_id
    AND e.action=action_expected AND e.actor_id=receipt.actor_id AND k.state=CASE action_expected WHEN 'FAIL_DELIVERY' THEN 'FAILED' ELSE NEW.state END)
    THEN RAISE EXCEPTION 'matching return evidence absent'; END IF;
  IF action_expected IN ('PICKUP','START_TRANSIT','START_HANDOFF','DELIVER','FAIL_DELIVERY','RETURN')
    AND NOT EXISTS(SELECT 1 FROM doobr_private.dispatch_assignments a WHERE a.tenant_id=NEW.tenant_id AND a.order_id=NEW.order_id
      AND a.courier_id=receipt.actor_id AND (a.state='ACTIVE' OR (NEW.state='DELIVERED' AND a.state='RELEASED')))
    THEN RAISE EXCEPTION 'command courier assignment mismatch'; END IF;
  IF action_expected='CANCEL' AND receipt.actor_id<>NEW.consumer_id THEN RAISE EXCEPTION 'consumer ownership mismatch'; END IF;
  IF action_expected='READY_PICKUP' AND receipt.actor_id<>NEW.retailer_id THEN RAISE EXCEPTION 'retailer ownership mismatch'; END IF;
 END IF;
 RETURN NEW;
END $receipt$;
CREATE CONSTRAINT TRIGGER rm05_receipt AFTER UPDATE ON doobr_private.delivery_orders
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION doobr_private.check_lifecycle_receipt();
CREATE FUNCTION doobr_private.check_command_history() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $receipt$
BEGIN
 IF NOT EXISTS(SELECT 1 FROM doobr_private.lifecycle_history h WHERE h.tenant_id=NEW.tenant_id AND h.order_id=NEW.order_id
  AND h.revision=NEW.applied_revision AND h.next_state=NEW.target_state) THEN
  RAISE EXCEPTION 'orphan lifecycle command';
 END IF;
 RETURN NEW;
END $receipt$;
CREATE CONSTRAINT TRIGGER rm05_command_history AFTER INSERT ON doobr_private.order_commands
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION doobr_private.check_command_history();
CREATE TRIGGER rm05_command_immutable BEFORE UPDATE OR DELETE ON doobr_private.order_commands
 FOR EACH ROW EXECUTE FUNCTION doobr_private.block_audit_modification();

CREATE FUNCTION doobr_private.guard_tracking_write() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $track$
BEGIN
 IF TG_TABLE_NAME='location_permissions' THEN
  IF TG_OP='UPDATE' AND OLD.state='REVOKED' THEN RAISE EXCEPTION 'tracking revocation immutable'; END IF;
  IF NEW.state='REVOKED' THEN RETURN NEW; END IF;
 END IF;
 PERFORM doobr_private.assert_lifecycle_control(NEW.tenant_id);
 IF NOT EXISTS(SELECT 1 FROM doobr_private.delivery_orders o JOIN doobr_private.dispatch_assignments a USING(tenant_id,order_id)
   WHERE o.tenant_id=NEW.tenant_id AND o.order_id=NEW.order_id AND o.state IN ('ASSIGNED','PICKED_UP','IN_TRANSIT','HANDOFF_PENDING','DELIVERY_FAILED','RETURN_REQUIRED')
     AND a.state='ACTIVE' AND a.courier_id=NEW.courier_id) THEN RAISE EXCEPTION 'tracking assignment not active'; END IF;
 RETURN NEW;
END $track$;
CREATE TRIGGER rm05_tracking_permission BEFORE INSERT OR UPDATE ON doobr_private.location_permissions
 FOR EACH ROW EXECUTE FUNCTION doobr_private.guard_tracking_write();
CREATE TRIGGER rm05_tracking_sample BEFORE INSERT ON doobr_private.location_samples
 FOR EACH ROW EXECUTE FUNCTION doobr_private.guard_tracking_write();
REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA doobr_private FROM PUBLIC;

-- Verify exact child records at commit, including child-only modifications.
CREATE FUNCTION doobr_private.guard_dispatch_consistency() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $dispatch$
DECLARE current_state text; active_offers integer; active_assignments integer;
BEGIN
 SELECT state INTO current_state FROM doobr_private.delivery_orders
  WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id;
 SELECT count(*) INTO active_offers FROM doobr_private.dispatch_offers
  WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id AND state IN ('OFFERED','ACCEPTED');
 SELECT count(*) INTO active_assignments FROM doobr_private.dispatch_assignments
  WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id AND state='ACTIVE';
 IF current_state='OFFERED' THEN
  IF active_offers<>1 OR active_assignments<>0 OR NOT EXISTS(
    SELECT 1 FROM doobr_private.dispatch_offers WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id AND state='OFFERED')
    THEN RAISE EXCEPTION 'offer state inconsistent'; END IF;
 ELSIF current_state IN ('ASSIGNED','PICKED_UP','IN_TRANSIT','HANDOFF_PENDING','DELIVERY_FAILED','RETURN_REQUIRED','RETURNED') THEN
  IF active_offers<>1 OR active_assignments<>1 OR NOT EXISTS(
    SELECT 1 FROM doobr_private.dispatch_assignments a JOIN doobr_private.dispatch_offers o USING(tenant_id,offer_id)
    WHERE a.tenant_id=NEW.tenant_id AND a.order_id=NEW.order_id AND a.state='ACTIVE' AND o.state='ACCEPTED')
    THEN RAISE EXCEPTION 'assignment state inconsistent'; END IF;
 ELSE
  IF active_offers<>0 OR active_assignments<>0 THEN RAISE EXCEPTION 'unexpected active dispatch record'; END IF;
 END IF;
 RETURN NEW;
END $dispatch$;
CREATE CONSTRAINT TRIGGER rm05_offer_consistency AFTER INSERT OR UPDATE ON doobr_private.dispatch_offers
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION doobr_private.guard_dispatch_consistency();
CREATE CONSTRAINT TRIGGER rm05_assignment_consistency AFTER INSERT OR UPDATE ON doobr_private.dispatch_assignments
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION doobr_private.guard_dispatch_consistency();
REVOKE EXECUTE ON FUNCTION doobr_private.guard_dispatch_consistency() FROM PUBLIC;
