-- GROW-R12: fenced notification worker, current consent and verifiable receipt state.
BEGIN;
SELECT pg_advisory_xact_lock(420203);
ALTER TABLE grow_private.integration_outbox DROP CONSTRAINT integration_outbox_state_check;
ALTER TABLE grow_private.integration_outbox ADD CONSTRAINT integration_outbox_state_check CHECK(state IN ('QUEUED','IN_FLIGHT','ACCEPTED','DELIVERED','DEAD','REVOKED'));
ALTER TABLE grow_private.integration_outbox ADD COLUMN receipt_status text NOT NULL DEFAULT '' CHECK(receipt_status IN ('','pending','delivered','permanent_failure','suppressed'));
ALTER TABLE grow_private.integration_outbox ADD COLUMN receipt_id text NOT NULL DEFAULT '' CHECK(length(receipt_id)<=128);
ALTER TABLE grow_private.integration_outbox ADD COLUMN receipt_proof text NOT NULL DEFAULT '' CHECK(length(receipt_proof)<=8192);
ALTER TABLE grow_private.integration_outbox ADD COLUMN receipt_signature text NOT NULL DEFAULT '' CHECK(length(receipt_signature)<=128);
ALTER TABLE grow_private.integration_outbox ADD COLUMN completed_at timestamptz;
ALTER TABLE grow_private.integration_outbox ADD COLUMN dispatch_xid xid8;
ALTER TABLE grow_private.integration_outbox ADD CONSTRAINT notification_delivery_proof CHECK(state<>'DELIVERED' OR (receipt_status='delivered' AND receipt_id<>'' AND receipt_proof<>'' AND receipt_signature<>'' AND completed_at IS NOT NULL));
-- Existing ACCEPTED rows are historical queue acknowledgement, not delivery.
CREATE TABLE grow_private.notification_worker_bindings(
 tenant_id uuid NOT NULL, login_role name NOT NULL,
 PRIMARY KEY(tenant_id,login_role), UNIQUE(login_role),
 FOREIGN KEY(tenant_id) REFERENCES grow_private.tenants(tenant_id)
);
ALTER TABLE grow_private.notification_worker_bindings ENABLE ROW LEVEL SECURITY;
ALTER TABLE grow_private.notification_worker_bindings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_scoped ON grow_private.notification_worker_bindings USING(tenant_id=grow_private.current_tenant()) WITH CHECK(tenant_id=grow_private.current_tenant());
CREATE FUNCTION grow_private.notification_worker_scope() RETURNS uuid LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $fn$
DECLARE tenant uuid:=grow_private.current_tenant();
BEGIN
 IF tenant IS NULL OR NOT EXISTS(SELECT 1 FROM grow_private.notification_worker_bindings b WHERE b.tenant_id=tenant AND b.login_role=session_user)
 OR NOT EXISTS(SELECT 1 FROM pg_roles WHERE rolname=session_user AND rolcanlogin AND NOT(rolsuper OR rolbypassrls OR rolcreaterole OR rolcreatedb OR rolreplication))
 OR EXISTS(SELECT 1 FROM pg_auth_members m JOIN pg_roles r ON r.oid=m.member WHERE r.rolname=session_user)
 THEN RAISE EXCEPTION 'notification worker denied' USING ERRCODE='42501'; END IF;
 RETURN tenant;
END $fn$;
CREATE FUNCTION grow_private.notification_claim()
 RETURNS TABLE(tenant_id text,facility_id text,zone_id text,event_id text,kind text,source_id text,requested_by text,claim_token text,lease_until timestamptz)
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $fn$
DECLARE tenant uuid:=grow_private.notification_worker_scope(); stamp timestamptz:=clock_timestamp();
BEGIN
 UPDATE grow_private.integration_outbox o SET state='DEAD',claim_token='',lease_until=NULL,dispatch_xid=NULL,completed_at=stamp
 WHERE o.tenant_id=tenant AND o.state='IN_FLIGHT' AND o.attempts>=4 AND o.lease_until<=stamp;
 RETURN QUERY WITH picked AS (
  SELECT o.tenant_id,o.event_id FROM grow_private.integration_outbox o
  WHERE o.tenant_id=tenant AND o.attempts<4 AND ((o.state='QUEUED' AND o.next_attempt_at<=stamp) OR (o.state='IN_FLIGHT' AND o.lease_until<=stamp))
  ORDER BY o.next_attempt_at,o.event_id FOR UPDATE SKIP LOCKED LIMIT 1
 )
 UPDATE grow_private.integration_outbox o SET state='IN_FLIGHT',attempts=o.attempts+1,claim_token=gen_random_uuid()::text,dispatch_xid=NULL,lease_until=clock_timestamp()+interval '5 minutes'
 FROM picked p WHERE o.tenant_id=p.tenant_id AND o.event_id=p.event_id
 RETURNING o.tenant_id::text,o.facility_id::text,o.zone_id::text,o.event_id::text,o.kind,o.source_id::text,o.requested_by,o.claim_token,o.lease_until;
END $fn$;
CREATE FUNCTION grow_private.notification_begin(eid uuid,token text,fid uuid,zid uuid,event_kind text,sid uuid,actor text) RETURNS boolean
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $fn$
DECLARE tenant uuid:=grow_private.notification_worker_scope(); authorized boolean; consent boolean;
BEGIN
 -- Lock the scoped membership, consent and outbox in that order.
 -- Do not hold a tenant-wide advisory lock across provider I/O.
 PERFORM 1 FROM grow_private.memberships m WHERE m.tenant_id=tenant AND m.subject_id=actor AND m.state='ACTIVE'
 AND m.role IN ('OWNER','MANAGER','TECHNICIAN') AND (m.facility_id IS NULL OR m.facility_id=fid)
 AND (m.zone_id IS NULL OR m.zone_id=zid) FOR SHARE;
 authorized:=FOUND;
 SELECT enabled INTO consent FROM grow_private.integration_opt_ins WHERE tenant_id=tenant AND facility_id=fid AND zone_id=zid AND actor_subject=actor FOR UPDATE;
 PERFORM 1 FROM grow_private.integration_outbox WHERE tenant_id=tenant AND event_id=eid AND facility_id=fid AND zone_id=zid AND kind=event_kind AND source_id=sid AND requested_by=actor AND claim_token=token AND state='IN_FLIGHT' AND lease_until>clock_timestamp() FOR UPDATE;
 IF NOT FOUND THEN RETURN false; END IF;
 IF NOT authorized OR consent IS DISTINCT FROM true THEN
  UPDATE grow_private.integration_outbox SET state='REVOKED',claim_token='',lease_until=NULL,dispatch_xid=NULL,completed_at=clock_timestamp() WHERE tenant_id=tenant AND event_id=eid;
  RETURN false;
 END IF;
 UPDATE grow_private.integration_outbox SET dispatch_xid=pg_current_xact_id() WHERE tenant_id=tenant AND event_id=eid;
 RETURN true;
END $fn$;
CREATE FUNCTION grow_private.notification_complete(eid uuid,token text,outcome text,rid text,proof text,sig text) RETURNS boolean
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $fn$
DECLARE tenant uuid:=grow_private.notification_worker_scope(); stamp timestamptz:=clock_timestamp(); changed integer;
BEGIN
 IF outcome NOT IN ('retry','pending','delivered','permanent_failure','suppressed') OR
 (outcome='retry' AND (rid<>'' OR proof<>'' OR sig<>'')) OR
 (outcome<>'retry' AND (length(rid) NOT BETWEEN 1 AND 128 OR length(proof) NOT BETWEEN 1 AND 8192 OR length(sig) NOT BETWEEN 1 AND 128))
 THEN RAISE EXCEPTION 'invalid notification receipt' USING ERRCODE='23514'; END IF;
 UPDATE grow_private.integration_outbox o SET
 state=CASE WHEN outcome='delivered' THEN 'DELIVERED' WHEN outcome='suppressed' THEN 'REVOKED' WHEN outcome='permanent_failure' OR attempts>=4 THEN 'DEAD' ELSE 'QUEUED' END,
 next_attempt_at=CASE WHEN outcome IN ('retry','pending') THEN stamp+(attempts*attempts)*interval '1 minute' ELSE next_attempt_at END,
 accepted_at=CASE WHEN outcome IN ('pending','delivered') THEN coalesce(accepted_at,stamp) ELSE accepted_at END,
 receipt_status=CASE WHEN outcome='retry' THEN receipt_status ELSE outcome END,
 receipt_id=CASE WHEN outcome='retry' THEN receipt_id ELSE rid END,
 receipt_proof=CASE WHEN outcome='retry' THEN receipt_proof ELSE proof END,
 receipt_signature=CASE WHEN outcome='retry' THEN receipt_signature ELSE sig END,
 completed_at=CASE WHEN outcome IN ('delivered','suppressed','permanent_failure') OR attempts>=4 THEN stamp ELSE NULL END,
 claim_token='',lease_until=NULL,dispatch_xid=NULL
 WHERE o.tenant_id=tenant AND o.event_id=eid AND o.claim_token=token AND o.state='IN_FLIGHT' AND o.lease_until>stamp AND o.dispatch_xid=pg_current_xact_id()
 AND EXISTS(SELECT 1 FROM grow_private.integration_opt_ins i WHERE i.tenant_id=o.tenant_id AND i.facility_id=o.facility_id AND i.zone_id=o.zone_id AND i.actor_subject=o.requested_by AND i.enabled);
 GET DIAGNOSTICS changed=ROW_COUNT;
 RETURN changed=1;
END $fn$;
REVOKE ALL ON FUNCTION grow_private.notification_worker_scope(),grow_private.notification_claim(),grow_private.notification_begin(uuid,text,uuid,uuid,text,uuid,text),grow_private.notification_complete(uuid,text,text,text,text,text) FROM PUBLIC;
CREATE OR REPLACE FUNCTION grow_private.revoke_integration_events() RETURNS trigger LANGUAGE plpgsql AS $fn$
BEGIN
 IF NOT NEW.enabled THEN
  UPDATE grow_private.integration_outbox SET state='REVOKED',claim_token='',lease_until=NULL,dispatch_xid=NULL,completed_at=clock_timestamp()
  WHERE tenant_id=NEW.tenant_id AND facility_id=NEW.facility_id AND zone_id=NEW.zone_id
  AND requested_by=NEW.actor_subject AND state IN ('QUEUED','IN_FLIGHT');
 END IF;
 RETURN NEW;
END $fn$;
ALTER TABLE grow_private.schema_attestation DROP CONSTRAINT schema_attestation_version_check;
DELETE FROM grow_private.schema_attestation WHERE version=20;
ALTER TABLE grow_private.schema_attestation ADD CONSTRAINT schema_attestation_version_check CHECK(version=21);
INSERT INTO grow_private.schema_attestation(version,fingerprint) VALUES(21,grow_private.schema_snapshot());
COMMIT;
