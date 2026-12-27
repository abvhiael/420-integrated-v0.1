-- Run as the offline database/schema owner using psql -v runtime_role=...
-- A dedicated, already-created login; never create or embed passwords here.
\set ON_ERROR_STOP on
BEGIN;
SELECT set_config('grow.provision_role', :'runtime_role', true);
DO $grant$
DECLARE target text := current_setting('grow.provision_role');
BEGIN
 IF NOT EXISTS(SELECT 1 FROM pg_roles r WHERE r.rolname=target AND r.rolcanlogin
 AND NOT(r.rolsuper OR r.rolbypassrls OR r.rolcreaterole OR r.rolcreatedb OR r.rolreplication)
 AND NOT EXISTS(SELECT 1 FROM pg_auth_members WHERE member=r.oid)
 AND NOT pg_has_role(target,current_user,'MEMBER'))
 OR target=current_user THEN RAISE EXCEPTION 'unsafe dedicated Grow runtime role'; END IF;
END $grant$;
SELECT format('REVOKE CREATE,TEMPORARY,CONNECT ON DATABASE %I FROM PUBLIC',current_database()) \gexec
SELECT format('REVOKE CREATE,TEMPORARY ON DATABASE %I FROM %I',current_database(), :'runtime_role') \gexec
SELECT format('GRANT CONNECT ON DATABASE %I TO %I',current_database(), :'runtime_role') \gexec
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
REVOKE ALL ON SCHEMA grow_private FROM PUBLIC;
SELECT format('REVOKE ALL ON SCHEMA grow_private FROM %I', :'runtime_role') \gexec
SELECT format('REVOKE ALL ON ALL TABLES IN SCHEMA grow_private FROM %I', :'runtime_role') \gexec
-- Table REVOKE alone does not remove existing column-specific grants.
SELECT format('REVOKE ALL (%s) ON grow_private.%I FROM %I',string_agg(quote_ident(a.attname),',' ORDER BY a.attnum),c.relname, :'runtime_role')
FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace JOIN pg_attribute a ON a.attrelid=c.oid
WHERE n.nspname='grow_private' AND c.relkind IN ('r','v') AND a.attnum>0 AND NOT a.attisdropped GROUP BY c.relname \gexec
SELECT format('REVOKE ALL ON ALL FUNCTIONS IN SCHEMA grow_private FROM %I', :'runtime_role') \gexec
SELECT format('GRANT USAGE ON SCHEMA grow_private TO %I', :'runtime_role') \gexec
SELECT format('GRANT EXECUTE ON FUNCTION grow_private.current_tenant(), grow_private.schema_snapshot() TO %I', :'runtime_role') \gexec
SELECT format('GRANT EXECUTE ON FUNCTION grow_private.record_cultivation(text,uuid,uuid,uuid,text,text,double precision,text,timestamptz,text,text,text) TO %I', :'runtime_role') \gexec
SELECT format('GRANT EXECUTE ON FUNCTION grow_private.plant_write(text,text,uuid,uuid,uuid,text,text,uuid,uuid,text,bigint,text) TO %I', :'runtime_role') \gexec
SELECT format('GRANT EXECUTE ON FUNCTION grow_private.admin_change(text,uuid,text,text,text,uuid,uuid,uuid,text,bigint,uuid) TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.migration_readiness TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.schema_attestation TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.tenants TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.memberships TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.facilities TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.rooms TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.zones TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.plants TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.cultivars TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.plant_lineage TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.plant_events TO %I', :'runtime_role') \gexec
SELECT format('GRANT EXECUTE ON FUNCTION grow_private.sensor_change(text,text,uuid,uuid,uuid,uuid,text,text,text,bytea,text,timestamptz,timestamptz,integer) TO %I', :'runtime_role') \gexec
SELECT format('GRANT EXECUTE ON FUNCTION grow_private.record_signed_observation(uuid,uuid,uuid,uuid,bigint,text,text,double precision,timestamptz,bytea,bytea) TO %I', :'runtime_role') \gexec
SELECT format('GRANT EXECUTE ON FUNCTION grow_private.record_manual_observation(text,uuid,uuid,uuid,text,text,text,double precision,timestamptz) TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.sensor_registry TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.observations TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.equipment TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.cultivation_events TO %I', :'runtime_role') \gexec
SELECT format('GRANT EXECUTE ON FUNCTION grow_private.record_harvest(text,uuid,uuid,uuid,uuid,double precision,timestamptz,text,text) TO %I', :'runtime_role') \gexec
SELECT format('GRANT EXECUTE ON FUNCTION grow_private.inventory_change(text,text,uuid,uuid,uuid,uuid,text,text,text,double precision,text,text,text,text,timestamptz) TO %I', :'runtime_role') \gexec
SELECT format('GRANT EXECUTE ON FUNCTION grow_private.inventory_transfer(text,uuid,uuid,uuid,uuid,uuid,uuid,uuid,uuid,double precision,text,text,text,text,text,timestamptz) TO %I', :'runtime_role') \gexec
SELECT format('GRANT EXECUTE ON FUNCTION grow_private.save_harvest_plan(text,uuid,uuid,uuid,uuid,timestamptz,timestamptz,text) TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.harvest_plans TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.harvest_plan_events TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.harvest_records TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.inventory_lots_v2 TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.inventory_ledger_v2 TO %I', :'runtime_role') \gexec
SELECT format('GRANT EXECUTE ON FUNCTION grow_private.dashboard_local_workflow(text,text,uuid,uuid,uuid,uuid,uuid,text) TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.audit_events TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.ai_consent_events TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.ai_consents TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.ai_advice_jobs TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.integration_opt_ins TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.ai_recommendations TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.ai_reviews TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.integration_outbox TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.dashboard_sessions TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.dashboard_identities TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.dashboard_account_bindings TO %I', :'runtime_role') \gexec
SELECT format('GRANT SELECT ON grow_private.dashboard_action_requests TO %I', :'runtime_role') \gexec
SELECT format('GRANT INSERT ON grow_private.facilities TO %I', :'runtime_role') \gexec
SELECT format('GRANT INSERT ON grow_private.rooms TO %I', :'runtime_role') \gexec
SELECT format('GRANT INSERT ON grow_private.zones TO %I', :'runtime_role') \gexec
SELECT format('GRANT INSERT ON grow_private.ai_reviews TO %I', :'runtime_role') \gexec
SELECT format('GRANT INSERT ON grow_private.dashboard_sessions TO %I', :'runtime_role') \gexec
SELECT format('GRANT INSERT ON grow_private.dashboard_action_requests TO %I', :'runtime_role') \gexec
SELECT format('GRANT UPDATE (name,revision) ON grow_private.facilities TO %I', :'runtime_role') \gexec
SELECT format('GRANT UPDATE (name,revision) ON grow_private.rooms TO %I', :'runtime_role') \gexec
SELECT format('GRANT UPDATE (name,revision) ON grow_private.zones TO %I', :'runtime_role') \gexec
SELECT format('GRANT UPDATE (revoked_at) ON grow_private.dashboard_sessions TO %I', :'runtime_role') \gexec
COMMIT;
