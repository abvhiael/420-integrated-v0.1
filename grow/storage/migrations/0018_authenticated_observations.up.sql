-- GROW-R07: authenticated observation-only telemetry; no actuator authority.
BEGIN;
SELECT pg_advisory_xact_lock(420203);
ALTER TABLE grow_private.equipment ADD CONSTRAINT equipment_observation_scope UNIQUE(tenant_id,facility_id,zone_id,device_id);
CREATE TABLE grow_private.sensor_registry (
 tenant_id uuid NOT NULL, facility_id uuid NOT NULL, zone_id uuid NOT NULL, sensor_id uuid NOT NULL,
 equipment_id uuid, label text NOT NULL CHECK(length(label) BETWEEN 1 AND 160),
 kind text NOT NULL, unit text NOT NULL, public_key bytea NOT NULL CHECK(octet_length(public_key)=32),
 calibration_reference text NOT NULL CHECK(length(calibration_reference) BETWEEN 1 AND 160),
 calibrated_at timestamptz NOT NULL, calibration_due_at timestamptz NOT NULL,
 expected_interval_seconds integer NOT NULL CHECK(expected_interval_seconds BETWEEN 10 AND 3600),
 registered_by text NOT NULL CHECK(length(registered_by) BETWEEN 1 AND 180), registered_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 revoked_at timestamptz, revoked_by text,
 last_sequence bigint NOT NULL DEFAULT 0 CHECK(last_sequence>=0),
 last_measured_at timestamptz, last_received_at timestamptz,
 PRIMARY KEY(tenant_id,sensor_id), UNIQUE(tenant_id,facility_id,zone_id,sensor_id),
 FOREIGN KEY(tenant_id,facility_id,zone_id) REFERENCES grow_private.zones(tenant_id,facility_id,zone_id),
 FOREIGN KEY(tenant_id,facility_id,zone_id,equipment_id) REFERENCES grow_private.equipment(tenant_id,facility_id,zone_id,device_id),
 CHECK(calibration_due_at>calibrated_at AND calibration_due_at<=calibrated_at+interval '2 years'),
 CHECK((revoked_at IS NULL)=(revoked_by IS NULL)),
 CHECK((last_sequence=0 AND last_measured_at IS NULL AND last_received_at IS NULL) OR (last_sequence>0 AND last_measured_at IS NOT NULL AND last_received_at IS NOT NULL)),
 CHECK((kind,unit) IN (('temperature','C'),('humidity','%'),('light','lux'),('ph','pH'),('conductivity','mS/cm'),('water_level','cm')))
);
CREATE UNIQUE INDEX sensor_key_unique ON grow_private.sensor_registry(tenant_id,public_key);
CREATE UNIQUE INDEX one_active_equipment_sensor ON grow_private.sensor_registry(tenant_id,equipment_id) WHERE equipment_id IS NOT NULL AND revoked_at IS NULL;
ALTER TABLE grow_private.sensor_registry ENABLE ROW LEVEL SECURITY;
ALTER TABLE grow_private.sensor_registry FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_scoped ON grow_private.sensor_registry USING(tenant_id=grow_private.current_tenant()) WITH CHECK(tenant_id=grow_private.current_tenant());
ALTER TABLE grow_private.observations ADD COLUMN registered_sensor_id uuid;
ALTER TABLE grow_private.observations ADD COLUMN sensor_sequence bigint;
ALTER TABLE grow_private.observations ADD COLUMN calibration_reference text;
ALTER TABLE grow_private.observations ADD COLUMN device_signature bytea;
ALTER TABLE grow_private.observations ADD COLUMN actor_subject text;
ALTER TABLE grow_private.observations ADD CONSTRAINT observation_registered_sensor FOREIGN KEY(tenant_id,facility_id,zone_id,registered_sensor_id)
 REFERENCES grow_private.sensor_registry(tenant_id,facility_id,zone_id,sensor_id);
ALTER TABLE grow_private.observations ADD CONSTRAINT signed_observation_provenance CHECK(
 (registered_sensor_id IS NULL AND sensor_sequence IS NULL AND calibration_reference IS NULL AND device_signature IS NULL)
 OR (registered_sensor_id IS NOT NULL AND sensor_id=registered_sensor_id::text AND sensor_sequence IS NOT NULL AND sensor_sequence>0
 AND calibration_reference IS NOT NULL AND device_signature IS NOT NULL AND octet_length(device_signature)=64 AND source='device-ed25519'));
CREATE UNIQUE INDEX observation_sensor_sequence ON grow_private.observations(tenant_id,registered_sensor_id,sensor_sequence) WHERE registered_sensor_id IS NOT NULL;
CREATE INDEX observation_sensor_latest ON grow_private.observations(tenant_id,registered_sensor_id,sensor_sequence DESC) WHERE registered_sensor_id IS NOT NULL;
CREATE TRIGGER observation_immutable BEFORE UPDATE OR DELETE ON grow_private.observations
 FOR EACH ROW EXECUTE FUNCTION grow_private.reject_plant_provenance_mutation();

-- Only authenticated private owner/manager membership may register/revoke a sensor.
-- Device keys and calibration declarations are immutable; rotation requires a new registration.
CREATE FUNCTION grow_private.sensor_change(op text, actor text, sid uuid, fid uuid, zid uuid, eid uuid,
 sensor_label text, metric text, metric_unit text, key_bytes bytea, calibration text, calibrated timestamptz, due timestamptz, interval_seconds integer)
 RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $fn$
DECLARE
 tenant uuid:=grow_private.current_tenant();
 caller grow_private.memberships%ROWTYPE;
 sensor grow_private.sensor_registry%ROWTYPE;
 stamp timestamptz:=clock_timestamp();
BEGIN
 IF tenant IS NULL OR actor IS NULL OR sid IS NULL THEN RAISE EXCEPTION 'sensor denied' USING ERRCODE='42501'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended(tenant::text,420505));
 SELECT * INTO caller FROM grow_private.memberships WHERE tenant_id=tenant AND subject_id=actor AND state='ACTIVE' AND role IN ('OWNER','MANAGER') FOR SHARE;
 IF NOT FOUND THEN RAISE EXCEPTION 'sensor denied' USING ERRCODE='42501'; END IF;
 IF op='revoke' THEN
  SELECT * INTO sensor FROM grow_private.sensor_registry WHERE tenant_id=tenant AND sensor_id=sid AND revoked_at IS NULL FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'sensor unavailable' USING ERRCODE='42501'; END IF;
  fid:=sensor.facility_id; zid:=sensor.zone_id;
 ELSIF op<>'register' THEN RAISE EXCEPTION 'sensor operation denied' USING ERRCODE='42501'; END IF;
 IF fid IS NULL OR zid IS NULL OR (caller.facility_id IS NOT NULL AND caller.facility_id<>fid)
 OR (caller.zone_id IS NOT NULL AND caller.zone_id<>zid) THEN RAISE EXCEPTION 'sensor scope denied' USING ERRCODE='42501'; END IF;
 IF op='register' THEN
  IF calibrated IS NULL OR due IS NULL OR calibrated>stamp OR due<=stamp OR key_bytes IS NULL OR octet_length(key_bytes)<>32
   OR key_bytes=decode(repeat('00',32),'hex') THEN RAISE EXCEPTION 'invalid calibration or key' USING ERRCODE='23514'; END IF;
  INSERT INTO grow_private.sensor_registry(tenant_id,facility_id,zone_id,sensor_id,equipment_id,label,kind,unit,public_key,calibration_reference,calibrated_at,calibration_due_at,expected_interval_seconds,registered_by)
   VALUES(tenant,fid,zid,sid,eid,sensor_label,metric,metric_unit,key_bytes,calibration,calibrated,due,interval_seconds,actor);
 ELSE
  UPDATE grow_private.sensor_registry SET revoked_at=stamp,revoked_by=actor WHERE tenant_id=tenant AND sensor_id=sid;
 END IF;
 RETURN true;
END $fn$;
-- Signature verification takes place in the trusted server using the immutable
-- registered key. This function rechecks that same key and all authority/time
-- conditions atomically, serializing revocation and concurrent device requests.
CREATE FUNCTION grow_private.record_signed_observation(sid uuid, oid uuid, fid uuid, zid uuid, seq bigint,
 metric text, metric_unit text, val double precision, measured timestamptz, verified_key bytea, signature bytea)
 RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $fn$
DECLARE
 tenant uuid:=grow_private.current_tenant();
 sensor grow_private.sensor_registry%ROWTYPE;
 stamp timestamptz;
BEGIN
 SELECT * INTO sensor FROM grow_private.sensor_registry WHERE tenant_id=tenant AND sensor_id=sid FOR UPDATE;
 stamp:=clock_timestamp();
 IF NOT FOUND OR sensor.revoked_at IS NOT NULL OR sensor.facility_id IS DISTINCT FROM fid OR sensor.zone_id IS DISTINCT FROM zid
 OR sensor.kind IS DISTINCT FROM metric OR sensor.unit IS DISTINCT FROM metric_unit OR sensor.public_key IS DISTINCT FROM verified_key
 OR signature IS NULL OR octet_length(signature)<>64 THEN RAISE EXCEPTION 'device denied' USING ERRCODE='42501'; END IF;
 IF seq IS NULL OR seq<=sensor.last_sequence OR measured IS NULL OR measured>stamp+interval '30 seconds'
 OR measured<stamp-make_interval(secs=>greatest(30,3*sensor.expected_interval_seconds))
 OR (sensor.last_measured_at IS NOT NULL AND measured<=sensor.last_measured_at)
 OR measured<sensor.calibrated_at OR measured>=sensor.calibration_due_at OR stamp>=sensor.calibration_due_at
 OR val IS NULL OR val='NaN'::float8 OR val='Infinity'::float8 OR val='-Infinity'::float8 THEN
  RAISE EXCEPTION 'invalid or replayed observation' USING ERRCODE='23514';
 END IF;
 INSERT INTO grow_private.observations(tenant_id,observation_id,facility_id,zone_id,kind,reading,unit,measured_at,source,recorded_at,sensor_id,registered_sensor_id,sensor_sequence,calibration_reference,device_signature)
 VALUES(tenant,oid,fid,zid,metric,val,metric_unit,measured,'device-ed25519',stamp,sid::text,sid,seq,sensor.calibration_reference,signature);
 UPDATE grow_private.sensor_registry SET last_sequence=seq,last_measured_at=measured,last_received_at=stamp WHERE tenant_id=tenant AND sensor_id=sid;
 RETURN true;
END $fn$;
CREATE FUNCTION grow_private.record_manual_observation(actor text, oid uuid, fid uuid, zid uuid, sid text, metric text, metric_unit text, val double precision, measured timestamptz)
 RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $fn$
DECLARE
 tenant uuid:=grow_private.current_tenant();
 caller grow_private.memberships%ROWTYPE;
 stamp timestamptz;
BEGIN
 PERFORM pg_advisory_xact_lock(hashtextextended(tenant::text,420505));
 SELECT * INTO caller FROM grow_private.memberships WHERE tenant_id=tenant AND subject_id=actor AND state='ACTIVE' AND role IN ('OWNER','MANAGER','TECHNICIAN') FOR SHARE;
 stamp:=clock_timestamp();
 IF NOT FOUND OR fid IS NULL OR zid IS NULL OR (caller.facility_id IS NOT NULL AND caller.facility_id<>fid) OR (caller.zone_id IS NOT NULL AND caller.zone_id<>zid)
 THEN RAISE EXCEPTION 'manual observation denied' USING ERRCODE='42501'; END IF;
 IF measured IS NULL OR measured>stamp+interval '5 minutes' OR measured<stamp-interval '2 years'
 OR val IS NULL OR val='NaN'::float8 OR val='Infinity'::float8 OR val='-Infinity'::float8 THEN RAISE EXCEPTION 'invalid manual observation' USING ERRCODE='23514'; END IF;
 INSERT INTO grow_private.observations(tenant_id,observation_id,facility_id,zone_id,kind,reading,unit,measured_at,source,recorded_at,sensor_id,actor_subject)
 VALUES(tenant,oid,fid,zid,metric,val,metric_unit,measured,'manual',stamp,sid,actor);
 RETURN true;
END $fn$;
REVOKE ALL ON FUNCTION grow_private.sensor_change(text,text,uuid,uuid,uuid,uuid,text,text,text,bytea,text,timestamptz,timestamptz,integer),
 grow_private.record_signed_observation(uuid,uuid,uuid,uuid,bigint,text,text,double precision,timestamptz,bytea,bytea),
 grow_private.record_manual_observation(text,uuid,uuid,uuid,text,text,text,double precision,timestamptz) FROM PUBLIC;
ALTER TABLE grow_private.schema_attestation DROP CONSTRAINT schema_attestation_version_check;
DELETE FROM grow_private.schema_attestation WHERE version=17;
ALTER TABLE grow_private.schema_attestation ADD CONSTRAINT schema_attestation_version_check CHECK(version=18);
INSERT INTO grow_private.schema_attestation(version,fingerprint) VALUES(18,grow_private.schema_snapshot());
COMMIT;
