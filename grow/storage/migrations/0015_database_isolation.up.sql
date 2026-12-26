-- GROW-R04: strengthen relational scope and attest the migrated schema.
BEGIN;
SELECT pg_advisory_xact_lock(420203);
ALTER TABLE grow_private.harvest_records ADD CONSTRAINT harvest_plant_scope_fk
 FOREIGN KEY(tenant_id,plant_id,facility_id,zone_id)
 REFERENCES grow_private.plants(tenant_id,plant_id,facility_id,zone_id);
ALTER TABLE grow_private.harvest_plans ADD CONSTRAINT harvest_plan_plant_scope_fk
 FOREIGN KEY(tenant_id,plant_id,facility_id,zone_id)
 REFERENCES grow_private.plants(tenant_id,plant_id,facility_id,zone_id);
ALTER TABLE grow_private.harvest_plan_events ADD CONSTRAINT harvest_plan_event_plant_scope_fk
 FOREIGN KEY(tenant_id,plant_id,facility_id,zone_id)
 REFERENCES grow_private.plants(tenant_id,plant_id,facility_id,zone_id);
ALTER TABLE grow_private.inventory_lots_v2 ADD CONSTRAINT inventory_lot_scope_unique
 UNIQUE(tenant_id,lot_id,facility_id,zone_id);
ALTER TABLE grow_private.inventory_ledger_v2 ADD CONSTRAINT inventory_ledger_lot_scope_fk
 FOREIGN KEY(tenant_id,lot_id,facility_id,zone_id)
 REFERENCES grow_private.inventory_lots_v2(tenant_id,lot_id,facility_id,zone_id);
ALTER TABLE grow_private.ai_consents ADD CONSTRAINT ai_consent_scope_unique
 UNIQUE(tenant_id,consent_id,facility_id,zone_id);
ALTER TABLE grow_private.ai_advice_jobs ADD CONSTRAINT ai_job_consent_scope_fk
 FOREIGN KEY(tenant_id,consent_id,facility_id,zone_id)
 REFERENCES grow_private.ai_consents(tenant_id,consent_id,facility_id,zone_id);

-- Expose only immutable version/checksum metadata, not the private migration ledger.
CREATE VIEW grow_private.migration_readiness WITH (security_barrier=true) AS
 SELECT DISTINCT version,checksum FROM grow_private.schema_migrations;

-- Operator-owned metadata, never tenant records; runtime read only.
CREATE TABLE grow_private.schema_attestation(
 version integer PRIMARY KEY CHECK(version=15),
 fingerprint text NOT NULL CHECK(fingerprint ~ '^[0-9a-f]{64}$')
);

-- OID-independent, data-free catalog fingerprint, stable across logical
-- restore on the same supported PostgreSQL major. No elevated privileges.
CREATE FUNCTION grow_private.schema_snapshot() RETURNS text
 LANGUAGE sql STABLE SET search_path=pg_catalog AS $snapshot$
 WITH relations AS (
  SELECT c.* FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
  WHERE n.nspname='grow_private' AND c.relkind IN ('r','p','v','m','f','S')
 ), objects AS (
  SELECT jsonb_build_array('relation',relname,relkind,relrowsecurity,relforcerowsecurity,relpersistence)::text AS item FROM relations
  UNION ALL
  SELECT jsonb_build_array('view',r.relname,pg_get_viewdef(r.oid,false),r.reloptions)::text FROM relations r WHERE r.relkind='v'
  UNION ALL
  SELECT jsonb_build_array('column',r.relname,a.attnum,a.attname,format_type(a.atttypid,a.atttypmod),
   a.attnotnull,a.attidentity,a.attgenerated,pg_get_expr(d.adbin,d.adrelid))::text
  FROM relations r JOIN pg_attribute a ON a.attrelid=r.oid
  LEFT JOIN pg_attrdef d ON d.adrelid=a.attrelid AND d.adnum=a.attnum
  WHERE a.attnum>0 AND NOT a.attisdropped
  UNION ALL
  SELECT jsonb_build_array('constraint',r.relname,c.conname,c.contype,c.convalidated,
   pg_get_constraintdef(c.oid,false))::text FROM relations r JOIN pg_constraint c ON c.conrelid=r.oid
  UNION ALL
  SELECT jsonb_build_array('index',r.relname,i.indisvalid,i.indisready,pg_get_indexdef(i.indexrelid))::text
  FROM relations r JOIN pg_index i ON i.indrelid=r.oid
  UNION ALL
  SELECT jsonb_build_array('policy',r.relname,p.polname,p.polcmd,p.polpermissive,
   ARRAY(SELECT CASE WHEN roleid=0 THEN 'PUBLIC' ELSE pg_get_userbyid(roleid) END FROM unnest(p.polroles) AS roleid ORDER BY 1),
   pg_get_expr(p.polqual,p.polrelid),pg_get_expr(p.polwithcheck,p.polrelid))::text
  FROM relations r JOIN pg_policy p ON p.polrelid=r.oid
  UNION ALL
  SELECT jsonb_build_array('trigger',r.relname,t.tgname,t.tgenabled,pg_get_triggerdef(t.oid,false))::text
  FROM relations r JOIN pg_trigger t ON t.tgrelid=r.oid WHERE NOT t.tgisinternal
  UNION ALL
  SELECT jsonb_build_array('function',p.proname,pg_get_function_identity_arguments(p.oid),
   pg_get_functiondef(p.oid))::text
  FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace
  WHERE n.nspname='grow_private' AND p.prokind='f'
 )
 SELECT encode(sha256(convert_to(string_agg(item,E'\n' ORDER BY item COLLATE "C"),'UTF8')),'hex') FROM objects
$snapshot$;
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA grow_private FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA grow_private FROM PUBLIC;
INSERT INTO grow_private.schema_attestation(version,fingerprint)
 VALUES(15,grow_private.schema_snapshot());
COMMIT;
