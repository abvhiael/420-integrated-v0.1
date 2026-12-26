-- GROW-R05: constrained tenant administration, no runtime credential enrollment.
BEGIN;
SELECT pg_advisory_xact_lock(420203);
CREATE FUNCTION grow_private.admin_change(actor text, sid uuid, operation text,
 target text, desired_role text, fid uuid, zid uuid, parent uuid, label text,
 expected bigint, request_id uuid) RETURNS void
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $admin$
DECLARE
 tenant uuid := grow_private.current_tenant();
 caller grow_private.memberships%ROWTYPE;
 member grow_private.memberships%ROWTYPE;
 kind text;
 entity uuid;
 actual_facility uuid;
 actual_zone uuid;
 next_state text;
 changed bigint;
BEGIN
 IF tenant IS NULL OR actor IS NULL OR request_id IS NULL OR sid IS NULL THEN
  RAISE EXCEPTION 'administration denied' USING ERRCODE='42501';
 END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended(tenant::text,420505));
 SELECT * INTO caller FROM grow_private.memberships
  WHERE tenant_id=tenant AND subject_id=actor AND state='ACTIVE' FOR SHARE;
 IF NOT FOUND OR NOT EXISTS (
  SELECT 1 FROM grow_private.dashboard_sessions s
  JOIN grow_private.dashboard_identities i ON i.tenant_id=s.tenant_id AND i.subject_id=s.subject_id
   AND i.cert_fingerprint=s.identity_fingerprint AND i.enabled AND i.revoked_at IS NULL
  JOIN grow_private.dashboard_account_bindings b ON b.tenant_id=s.tenant_id AND b.subject_id=s.subject_id
   AND b.app_subject=s.account_subject AND b.enabled AND b.revoked_at IS NULL
  WHERE s.tenant_id=tenant AND s.subject_id=actor AND s.session_id=sid
   AND s.revoked_at IS NULL AND s.expires_at>clock_timestamp()
 ) THEN RAISE EXCEPTION 'administration denied' USING ERRCODE='42501'; END IF;
 INSERT INTO grow_private.dashboard_action_requests(tenant_id,subject_id,request_id)
  VALUES(tenant,actor,request_id);
 IF operation='tenant.rename' THEN
  IF caller.role<>'OWNER' OR caller.facility_id IS NOT NULL OR caller.zone_id IS NOT NULL
   OR expected<1 OR label IS NULL OR label<>btrim(label) OR length(label) NOT BETWEEN 1 AND 160 THEN
   RAISE EXCEPTION 'tenant change denied' USING ERRCODE='42501';
  END IF;
  UPDATE grow_private.tenants SET name=label,revision=revision+1
   WHERE tenant_id=tenant AND revision=expected RETURNING revision INTO changed;
  target:=tenant::text;
 ELSIF operation IN ('member.invite','member.delegate','member.activate','member.suspend','member.revoke') THEN
  IF caller.role<>'OWNER' OR caller.facility_id IS NOT NULL OR caller.zone_id IS NOT NULL
   OR target IS NULL OR target !~ '^[A-Za-z0-9_.@:-]{1,180}$' OR target=actor THEN
   RAISE EXCEPTION 'membership change denied' USING ERRCODE='42501';
  END IF;
  PERFORM pg_advisory_xact_lock(hashtextextended(tenant::text || ':' || target,420303));
  IF operation IN ('member.invite','member.delegate') THEN
   IF desired_role IS NULL OR desired_role NOT IN ('OWNER','MANAGER','TECHNICIAN','REVIEWER','MAINTAINER')
    OR (desired_role='OWNER' AND (fid IS NOT NULL OR zid IS NOT NULL))
    OR (zid IS NOT NULL AND fid IS NULL)
    OR (fid IS NOT NULL AND NOT EXISTS(SELECT 1 FROM grow_private.facilities WHERE tenant_id=tenant AND facility_id=fid))
    OR (zid IS NOT NULL AND NOT EXISTS(SELECT 1 FROM grow_private.zones WHERE tenant_id=tenant AND facility_id=fid AND zone_id=zid)) THEN
    RAISE EXCEPTION 'invalid delegation' USING ERRCODE='42501';
   END IF;
  END IF;
  IF operation='member.invite' THEN
   IF expected<>0 THEN RAISE EXCEPTION 'invalid initial revision'; END IF;
   INSERT INTO grow_private.memberships(tenant_id,subject_id,role,state,facility_id,zone_id)
    VALUES(tenant,target,desired_role,'SUSPENDED',fid,zid) RETURNING revision INTO changed;
  ELSE
   SELECT * INTO member FROM grow_private.memberships WHERE tenant_id=tenant AND subject_id=target FOR UPDATE;
   IF NOT FOUND OR member.state='REVOKED' OR expected<1 OR member.revision<>expected THEN
    RAISE EXCEPTION 'membership revision or state denied' USING ERRCODE='42501';
   END IF;
   IF operation='member.delegate' THEN
    UPDATE grow_private.memberships SET role=desired_role,facility_id=fid,zone_id=zid,revision=revision+1
     WHERE tenant_id=tenant AND subject_id=target RETURNING revision INTO changed;
   ELSE
    next_state:=CASE operation WHEN 'member.activate' THEN 'ACTIVE' WHEN 'member.suspend' THEN 'SUSPENDED' ELSE 'REVOKED' END;
    IF next_state=member.state OR (next_state='ACTIVE' AND (
     NOT EXISTS(SELECT 1 FROM grow_private.dashboard_identities WHERE tenant_id=tenant AND subject_id=target AND enabled AND revoked_at IS NULL)
     OR NOT EXISTS(SELECT 1 FROM grow_private.dashboard_account_bindings WHERE tenant_id=tenant AND subject_id=target AND enabled AND revoked_at IS NULL)
    )) THEN RAISE EXCEPTION 'invalid membership transition or missing enrollment' USING ERRCODE='42501'; END IF;
    UPDATE grow_private.memberships SET state=next_state,revision=revision+1
     WHERE tenant_id=tenant AND subject_id=target RETURNING revision INTO changed;
   END IF;
  END IF;
 ELSIF operation IN ('facility.create','facility.rename','room.create','room.rename','zone.create','zone.rename') THEN
  IF caller.role NOT IN ('OWNER','MANAGER') OR label IS NULL OR label<>btrim(label)
   OR length(label) NOT BETWEEN 1 AND 160 THEN RAISE EXCEPTION 'hierarchy denied' USING ERRCODE='42501'; END IF;
  kind:=split_part(operation,'.',1);
  IF split_part(operation,'.',2)='create' THEN
   entity:=request_id;
   IF expected<>0 THEN RAISE EXCEPTION 'invalid initial revision'; END IF;
   IF kind='facility' THEN actual_facility:=entity;
   ELSIF kind='room' THEN actual_facility:=parent;
   ELSE
    SELECT facility_id INTO actual_facility FROM grow_private.rooms WHERE tenant_id=tenant AND room_id=parent;
    IF NOT FOUND OR actual_facility IS DISTINCT FROM fid THEN RAISE EXCEPTION 'invalid room parent'; END IF;
    actual_zone:=entity;
   END IF;
  ELSE
   entity:=target::uuid;
   IF expected<1 THEN RAISE EXCEPTION 'revision required'; END IF;
   IF kind='facility' THEN actual_facility:=entity;
   ELSIF kind='room' THEN
    SELECT facility_id INTO actual_facility FROM grow_private.rooms WHERE tenant_id=tenant AND room_id=entity;
    IF NOT FOUND THEN RAISE EXCEPTION 'invalid room'; END IF;
   ELSE
    SELECT facility_id INTO actual_facility FROM grow_private.zones
     WHERE tenant_id=tenant AND zone_id=entity AND (fid IS NULL OR facility_id=fid);
    IF NOT FOUND OR (SELECT count(*) FROM grow_private.zones WHERE tenant_id=tenant AND zone_id=entity AND (fid IS NULL OR facility_id=fid))<>1
     THEN RAISE EXCEPTION 'ambiguous or invalid zone'; END IF;
    actual_zone:=entity;
   END IF;
  END IF;
  IF actual_facility IS NULL OR (caller.facility_id IS NOT NULL AND caller.facility_id<>actual_facility)
   OR (caller.zone_id IS NOT NULL AND (actual_zone IS DISTINCT FROM caller.zone_id OR split_part(operation,'.',2)='create')) THEN
   RAISE EXCEPTION 'hierarchy scope denied' USING ERRCODE='42501';
  END IF;
  IF operation='facility.create' THEN
   INSERT INTO grow_private.facilities(tenant_id,facility_id,name) VALUES(tenant,entity,label) RETURNING revision INTO changed;
  ELSIF operation='room.create' THEN
   INSERT INTO grow_private.rooms(tenant_id,facility_id,room_id,name) VALUES(tenant,actual_facility,entity,label) RETURNING revision INTO changed;
  ELSIF operation='zone.create' THEN
   INSERT INTO grow_private.zones(tenant_id,facility_id,room_id,zone_id,name) VALUES(tenant,actual_facility,parent,entity,label) RETURNING revision INTO changed;
  ELSIF operation='facility.rename' THEN
   UPDATE grow_private.facilities SET name=label,revision=revision+1 WHERE tenant_id=tenant AND facility_id=entity AND revision=expected RETURNING revision INTO changed;
  ELSIF operation='room.rename' THEN
   UPDATE grow_private.rooms SET name=label,revision=revision+1 WHERE tenant_id=tenant AND room_id=entity AND revision=expected RETURNING revision INTO changed;
  ELSE
   UPDATE grow_private.zones SET name=label,revision=revision+1 WHERE tenant_id=tenant AND facility_id=actual_facility AND zone_id=entity AND revision=expected RETURNING revision INTO changed;
  END IF;
  target:=entity::text;
 ELSE
  RAISE EXCEPTION 'unknown administration operation' USING ERRCODE='42501';
 END IF;
 IF changed IS NULL THEN RAISE EXCEPTION 'administration revision conflict' USING ERRCODE='40001'; END IF;
 INSERT INTO grow_private.audit_events(tenant_id,event_id,actor_subject,action,resource_id,outcome,revision)
  VALUES(tenant,request_id,actor,operation,target,'APPLIED',changed);
END $admin$;
REVOKE ALL ON FUNCTION grow_private.admin_change(text,uuid,text,text,text,uuid,uuid,uuid,text,bigint,uuid) FROM PUBLIC;
ALTER TABLE grow_private.schema_attestation DROP CONSTRAINT schema_attestation_version_check;
DELETE FROM grow_private.schema_attestation WHERE version=15;
ALTER TABLE grow_private.schema_attestation ADD CONSTRAINT schema_attestation_version_check CHECK(version=16);
INSERT INTO grow_private.schema_attestation(version,fingerprint) VALUES(16,grow_private.schema_snapshot());
COMMIT;
