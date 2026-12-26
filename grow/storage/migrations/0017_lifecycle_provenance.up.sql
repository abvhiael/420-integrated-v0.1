-- GROW-R06: immutable lifecycle/genetics provenance; preserve legacy records.
BEGIN;
SELECT pg_advisory_xact_lock(420203);
ALTER TABLE grow_private.plants ADD COLUMN created_by text NOT NULL DEFAULT 'LEGACY_UNATTRIBUTED' CHECK(length(created_by) BETWEEN 1 AND 180);
ALTER TABLE grow_private.cultivars ADD COLUMN created_by text NOT NULL DEFAULT 'LEGACY_UNATTRIBUTED' CHECK(length(created_by) BETWEEN 1 AND 180);
ALTER TABLE grow_private.plant_lineage ADD COLUMN actor_subject text NOT NULL DEFAULT 'LEGACY_UNATTRIBUTED' CHECK(length(actor_subject) BETWEEN 1 AND 180);
-- Historical links have no reliable creation timestamp.
ALTER TABLE grow_private.plant_lineage ADD COLUMN occurred_at timestamptz;
CREATE FUNCTION grow_private.reject_plant_provenance_mutation() RETURNS trigger
 LANGUAGE plpgsql SET search_path=pg_catalog AS $guard$
BEGIN RAISE EXCEPTION 'plant provenance is immutable'; END $guard$;
CREATE TRIGGER plant_origin_immutable BEFORE DELETE ON grow_private.plants
 FOR EACH ROW EXECUTE FUNCTION grow_private.reject_plant_provenance_mutation();
CREATE TRIGGER plant_event_immutable BEFORE UPDATE OR DELETE ON grow_private.plant_events
 FOR EACH ROW EXECUTE FUNCTION grow_private.reject_plant_provenance_mutation();
CREATE TRIGGER lineage_immutable BEFORE UPDATE OR DELETE ON grow_private.plant_lineage
 FOR EACH ROW EXECUTE FUNCTION grow_private.reject_plant_provenance_mutation();
CREATE TRIGGER cultivar_immutable BEFORE UPDATE OR DELETE ON grow_private.cultivars
 FOR EACH ROW EXECUTE FUNCTION grow_private.reject_plant_provenance_mutation();
CREATE FUNCTION grow_private.guard_plant_transition() RETURNS trigger
 LANGUAGE plpgsql SET search_path=pg_catalog AS $guard$
BEGIN
 IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id OR NEW.plant_id IS DISTINCT FROM OLD.plant_id
 OR NEW.facility_id IS DISTINCT FROM OLD.facility_id OR NEW.zone_id IS DISTINCT FROM OLD.zone_id
 OR NEW.label IS DISTINCT FROM OLD.label OR NEW.cultivar_id IS DISTINCT FROM OLD.cultivar_id
 OR NEW.created_by IS DISTINCT FROM OLD.created_by OR NEW.recorded_at IS DISTINCT FROM OLD.recorded_at
 OR NEW.revision<>OLD.revision+1 OR NOT (
 (OLD.state IN ('SEED','CLONE') AND NEW.state IN ('VEGETATIVE','RETIRED')) OR
 (OLD.state='VEGETATIVE' AND NEW.state IN ('FLOWERING','RETIRED')) OR
 (OLD.state='FLOWERING' AND NEW.state IN ('HARVESTED','RETIRED')) OR
 (OLD.state='HARVESTED' AND NEW.state='RETIRED')) THEN
 RAISE EXCEPTION 'invalid plant transition or immutable origin' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END $guard$;
CREATE TRIGGER plant_transition_guard BEFORE UPDATE ON grow_private.plants
 FOR EACH ROW EXECUTE FUNCTION grow_private.guard_plant_transition();
CREATE FUNCTION grow_private.guard_cultivation_timestamp() RETURNS trigger
 LANGUAGE plpgsql SET search_path=pg_catalog AS $guard$
BEGIN
 NEW.recorded_at:=clock_timestamp();
 IF NEW.occurred_at>NEW.recorded_at+interval '5 minutes'
 OR NEW.occurred_at<NEW.recorded_at-interval '2 years' THEN
  RAISE EXCEPTION 'cultivation occurrence outside accepted window' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END $guard$;
CREATE TRIGGER cultivation_timestamp_guard BEFORE INSERT ON grow_private.cultivation_events
 FOR EACH ROW EXECUTE FUNCTION grow_private.guard_cultivation_timestamp();
CREATE FUNCTION grow_private.plant_write(op text, actor text, entity uuid, fid uuid, zid uuid,
 label text, stage text, cultivar uuid, parent uuid, relation_kind text, expected bigint, description text)
 RETURNS bigint LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $write$
DECLARE
 tenant uuid:=grow_private.current_tenant();
 caller grow_private.memberships%ROWTYPE;
 child grow_private.plants%ROWTYPE;
 ancestor grow_private.plants%ROWTYPE;
 stamp timestamptz;
 changed bigint;
BEGIN
 IF tenant IS NULL OR actor IS NULL OR entity IS NULL THEN
  RAISE EXCEPTION 'plant mutation denied' USING ERRCODE='42501'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended(tenant::text,420505));
 SELECT * INTO caller FROM grow_private.memberships WHERE tenant_id=tenant AND subject_id=actor
 AND state='ACTIVE' AND role IN ('OWNER','MANAGER','TECHNICIAN') FOR SHARE;
 IF NOT FOUND THEN RAISE EXCEPTION 'plant mutation denied' USING ERRCODE='42501'; END IF;
 IF op='cultivar' THEN
  IF caller.facility_id IS NOT NULL OR caller.zone_id IS NOT NULL OR label IS NULL
   OR label<>btrim(label) OR length(label) NOT BETWEEN 1 AND 160 OR description IS NULL OR length(description)>1000
  THEN RAISE EXCEPTION 'cultivar registration denied' USING ERRCODE='42501'; END IF;
  INSERT INTO grow_private.cultivars(tenant_id,cultivar_id,name,description,created_by,created_at)
   VALUES(tenant,entity,label,description,actor,clock_timestamp());
  RETURN 1;
 END IF;
 IF op IN ('transition','link') THEN
  SELECT * INTO child FROM grow_private.plants WHERE tenant_id=tenant AND plant_id=entity FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'plant unavailable' USING ERRCODE='42501'; END IF;
  fid:=child.facility_id; zid:=child.zone_id;
 ELSIF op NOT IN ('create','clone') THEN
  RAISE EXCEPTION 'unknown plant mutation' USING ERRCODE='42501';
 END IF;
 IF fid IS NULL OR zid IS NULL OR (caller.facility_id IS NOT NULL AND caller.facility_id<>fid)
  OR (caller.zone_id IS NOT NULL AND caller.zone_id<>zid) THEN
  RAISE EXCEPTION 'plant scope denied' USING ERRCODE='42501';
 END IF;
 IF op IN ('clone','link') THEN
  SELECT * INTO ancestor FROM grow_private.plants WHERE tenant_id=tenant AND plant_id=parent FOR SHARE;
  IF NOT FOUND OR parent=entity OR (caller.facility_id IS NOT NULL AND caller.facility_id<>ancestor.facility_id)
   OR (caller.zone_id IS NOT NULL AND caller.zone_id<>ancestor.zone_id) THEN
   RAISE EXCEPTION 'parent scope denied' USING ERRCODE='42501';
  END IF;
 END IF;
 stamp:=clock_timestamp();
 IF op IN ('create','clone') THEN
  IF label IS NULL OR label<>btrim(label) OR length(label) NOT BETWEEN 1 AND 160 OR expected<>0
   OR (op='create' AND (stage IS NULL OR stage NOT IN ('SEED','CLONE'))) THEN
   RAISE EXCEPTION 'invalid initial plant state' USING ERRCODE='23514';
  END IF;
  IF op='clone' THEN
   stage:='CLONE'; cultivar:=ancestor.cultivar_id;
   IF stamp<ancestor.recorded_at THEN RAISE EXCEPTION 'clock regression'; END IF;
  END IF;
  INSERT INTO grow_private.plants(tenant_id,plant_id,facility_id,zone_id,label,state,cultivar_id,created_by,recorded_at)
   VALUES(tenant,entity,fid,zid,label,stage,cultivar,actor,stamp);
  IF op='clone' THEN
   INSERT INTO grow_private.plant_lineage(tenant_id,child_id,parent_id,relation,actor_subject,occurred_at)
    VALUES(tenant,entity,parent,'CLONE_PARENT',actor,stamp);
  END IF;
  RETURN 1;
 ELSIF op='link' THEN
  IF relation_kind IS NULL OR relation_kind NOT IN ('CLONE_PARENT','SEED_PARENT')
   OR (relation_kind='CLONE_PARENT' AND (child.state<>'CLONE' OR child.cultivar_id IS DISTINCT FROM ancestor.cultivar_id
    OR EXISTS(SELECT 1 FROM grow_private.plant_lineage WHERE tenant_id=tenant AND child_id=entity AND relation='CLONE_PARENT')))
   OR (relation_kind='SEED_PARENT' AND child.state<>'SEED')
   OR stamp<child.recorded_at OR stamp<ancestor.recorded_at THEN
    RAISE EXCEPTION 'invalid lineage provenance' USING ERRCODE='23514';
  END IF;
  INSERT INTO grow_private.plant_lineage(tenant_id,child_id,parent_id,relation,actor_subject,occurred_at)
   VALUES(tenant,entity,parent,relation_kind,actor,stamp);
  RETURN child.revision;
 ELSE
  IF expected<1 OR child.revision<>expected OR stamp<child.recorded_at
   OR EXISTS(SELECT 1 FROM grow_private.plant_events WHERE tenant_id=tenant AND plant_id=entity AND occurred_at>stamp) THEN
   RAISE EXCEPTION 'revision or timestamp conflict' USING ERRCODE='40001';
  END IF;
  UPDATE grow_private.plants SET state=stage,revision=revision+1 WHERE tenant_id=tenant AND plant_id=entity
   AND revision=expected RETURNING revision INTO changed;
  INSERT INTO grow_private.plant_events(tenant_id,event_id,plant_id,actor_subject,from_state,to_state,expected_revision,occurred_at)
   VALUES(tenant,gen_random_uuid(),entity,actor,child.state,stage,expected,stamp);
  RETURN changed;
 END IF;
END $write$;
-- Append-only journal: check the current scoped membership in the same
-- transaction as the insert, serialized against R05 membership changes.
CREATE FUNCTION grow_private.record_cultivation(actor text, entity uuid, fid uuid, zid uuid,
 kind_name text, metric_name text, quantity double precision, unit_name text,
 occurrence timestamptz, source_name text, idempotency text, note_text text)
 RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $record$
DECLARE
 tenant uuid:=grow_private.current_tenant();
 caller grow_private.memberships%ROWTYPE;
 inserted integer;
BEGIN
 IF tenant IS NULL OR actor IS NULL OR entity IS NULL OR fid IS NULL OR zid IS NULL THEN
  RAISE EXCEPTION 'journal mutation denied' USING ERRCODE='42501'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended(tenant::text,420505));
 SELECT * INTO caller FROM grow_private.memberships WHERE tenant_id=tenant AND subject_id=actor
 AND state='ACTIVE' AND role IN ('OWNER','MANAGER','TECHNICIAN') FOR SHARE;
 IF NOT FOUND OR (caller.facility_id IS NOT NULL AND caller.facility_id<>fid)
 OR (caller.zone_id IS NOT NULL AND caller.zone_id<>zid) THEN
  RAISE EXCEPTION 'journal scope denied' USING ERRCODE='42501'; END IF;
 IF quantity='NaN'::float8 OR quantity='Infinity'::float8 OR quantity='-Infinity'::float8 THEN
  RAISE EXCEPTION 'nonfinite record' USING ERRCODE='23514'; END IF;
 INSERT INTO grow_private.cultivation_events
 (tenant_id,event_id,facility_id,zone_id,kind,metric,amount,unit,occurred_at,actor_subject,source,idempotency_key,notes)
 VALUES(tenant,entity,fid,zid,kind_name,metric_name,quantity,unit_name,occurrence,actor,source_name,idempotency,note_text)
 ON CONFLICT(tenant_id,idempotency_key) DO NOTHING;
 GET DIAGNOSTICS inserted=ROW_COUNT;
 RETURN inserted=1;
END $record$;
REVOKE ALL ON FUNCTION grow_private.record_cultivation(text,uuid,uuid,uuid,text,text,double precision,text,timestamptz,text,text,text) FROM PUBLIC;
REVOKE ALL ON FUNCTION grow_private.reject_plant_provenance_mutation(),grow_private.guard_plant_transition(),grow_private.guard_cultivation_timestamp(),grow_private.plant_write(text,text,uuid,uuid,uuid,text,text,uuid,uuid,text,bigint,text) FROM PUBLIC;
ALTER TABLE grow_private.schema_attestation DROP CONSTRAINT schema_attestation_version_check;
DELETE FROM grow_private.schema_attestation WHERE version=16;
ALTER TABLE grow_private.schema_attestation ADD CONSTRAINT schema_attestation_version_check CHECK(version=17);
INSERT INTO grow_private.schema_attestation(version,fingerprint) VALUES(17,grow_private.schema_snapshot());
COMMIT;
