-- GROW-R09: expose only approved, local consent and reference-queue operations.
BEGIN;
SELECT pg_advisory_xact_lock(420203);
-- No provider credentials, claims, worker permissions, media uploads or
-- external dispatch. Existing consent and source triggers remain mandatory.
CREATE FUNCTION grow_private.dashboard_local_workflow(op text, actor text, rid uuid, fid uuid, zid uuid,
 target uuid, parent uuid, source_kind text) RETURNS boolean
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $fn$
DECLARE tenant uuid; changed integer;
BEGIN
 tenant:=grow_private.inventory_authorize(actor,fid,zid,true);
 IF rid IS NULL THEN RAISE EXCEPTION 'request identity required' USING ERRCODE='23514'; END IF;
 INSERT INTO grow_private.dashboard_action_requests(tenant_id,subject_id,request_id) VALUES(tenant,actor,rid);
 IF op='advice.consent' THEN
  INSERT INTO grow_private.ai_consents(tenant_id,consent_id,facility_id,zone_id,actor_subject,purpose,granted)
  VALUES(tenant,rid,fid,zid,actor,'CULTIVATION_ADVICE',true);
 ELSIF op='advice.withdraw' THEN
  UPDATE grow_private.ai_consents SET granted=false,updated_at=clock_timestamp()
   WHERE tenant_id=tenant AND consent_id=target AND facility_id=fid AND zone_id=zid AND actor_subject=actor AND granted;
  GET DIAGNOSTICS changed=ROW_COUNT;
  IF changed<>1 THEN RAISE EXCEPTION 'consent unavailable' USING ERRCODE='42501'; END IF;
 ELSIF op='advice.submit' THEN
  IF source_kind NOT IN ('PLANT','OBSERVATION') OR target IS NULL OR parent IS NULL THEN
   RAISE EXCEPTION 'invalid advice source' USING ERRCODE='23514'; END IF;
  PERFORM 1 FROM grow_private.ai_consents WHERE tenant_id=tenant AND consent_id=parent AND facility_id=fid AND zone_id=zid
  AND actor_subject=actor AND purpose='CULTIVATION_ADVICE' AND granted FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'consent unavailable' USING ERRCODE='42501'; END IF;
  INSERT INTO grow_private.ai_advice_jobs(tenant_id,job_id,facility_id,zone_id,consent_id,source_kind,source_id,requested_by,requested_at)
  VALUES(tenant,rid,fid,zid,parent,source_kind,target,actor,clock_timestamp());
 ELSIF op IN ('notifications.opt_in','notifications.opt_out') THEN
  INSERT INTO grow_private.integration_opt_ins(tenant_id,facility_id,zone_id,actor_subject,enabled)
   VALUES(tenant,fid,zid,actor,op='notifications.opt_in')
   ON CONFLICT(tenant_id,facility_id,zone_id,actor_subject) DO UPDATE SET enabled=EXCLUDED.enabled,updated_at=clock_timestamp();
 ELSIF op='notifications.queue' THEN
  IF source_kind NOT IN ('HARVEST_RECORDED','EQUIPMENT_ALERT','AI_REVIEW_READY') OR target IS NULL THEN
   RAISE EXCEPTION 'invalid event reference' USING ERRCODE='23514'; END IF;
  PERFORM 1 FROM grow_private.integration_opt_ins WHERE tenant_id=tenant AND facility_id=fid AND zone_id=zid AND actor_subject=actor AND enabled FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'notification opt-in unavailable' USING ERRCODE='42501'; END IF;
  INSERT INTO grow_private.integration_outbox(tenant_id,event_id,facility_id,zone_id,kind,source_id,requested_by,created_at)
  VALUES(tenant,rid,fid,zid,source_kind,target,actor,clock_timestamp());
 ELSE RAISE EXCEPTION 'unsupported local workflow' USING ERRCODE='42501';
 END IF;
 RETURN true;
END $fn$;
REVOKE ALL ON FUNCTION grow_private.dashboard_local_workflow(text,text,uuid,uuid,uuid,uuid,uuid,text) FROM PUBLIC;
-- Index access paths for scoped chronological history and reference navigation.
CREATE INDEX dashboard_r09_observation_scope ON grow_private.observations(tenant_id,facility_id,zone_id,kind,measured_at,observation_id);
CREATE INDEX dashboard_r09_plant_scope ON grow_private.plants(tenant_id,facility_id,zone_id,plant_id);
CREATE INDEX dashboard_r09_advice_jobs ON grow_private.ai_advice_jobs(tenant_id,requested_by,facility_id,zone_id,requested_at,job_id);
CREATE INDEX dashboard_r09_advice_consents ON grow_private.ai_consents(tenant_id,actor_subject,facility_id,zone_id,consent_id);
CREATE INDEX dashboard_r09_notification_history ON grow_private.integration_outbox(tenant_id,facility_id,zone_id,created_at,event_id);
ALTER TABLE grow_private.schema_attestation DROP CONSTRAINT schema_attestation_version_check;
DELETE FROM grow_private.schema_attestation WHERE version=19;
ALTER TABLE grow_private.schema_attestation ADD CONSTRAINT schema_attestation_version_check CHECK(version=20);
INSERT INTO grow_private.schema_attestation(version,fingerprint) VALUES(20,grow_private.schema_snapshot());
COMMIT;
