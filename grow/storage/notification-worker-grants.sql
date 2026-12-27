-- Offline schema owner only. Supply an existing dedicated worker login and its one tenant UUID.
\set ON_ERROR_STOP on
BEGIN;
SELECT set_config('grow.worker_role', :'worker_role', true);
SELECT set_config('grow.tenant_id', :'tenant_id', true);
DO $grant$
DECLARE target text:=current_setting('grow.worker_role');
BEGIN
 IF NOT EXISTS(SELECT 1 FROM pg_roles r WHERE r.rolname=target AND r.rolcanlogin AND NOT(r.rolsuper OR r.rolbypassrls OR r.rolcreaterole OR r.rolcreatedb OR r.rolreplication) AND NOT EXISTS(SELECT 1 FROM pg_auth_members WHERE member=r.oid) AND NOT pg_has_role(target,current_user,'MEMBER'))
 OR target=current_user THEN RAISE EXCEPTION 'unsafe worker login'; END IF;
 IF EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='grow_private' AND c.relkind IN ('r','v') AND (has_any_column_privilege(target,c.oid,'SELECT,INSERT,UPDATE,REFERENCES') OR has_table_privilege(target,c.oid,'DELETE,TRUNCATE,TRIGGER'))) THEN RAISE EXCEPTION 'worker must have no private table grants'; END IF;
END $grant$;
SELECT format('REVOKE CREATE,TEMPORARY ON DATABASE %I FROM %I',current_database(), :'worker_role') \gexec
SELECT format('GRANT CONNECT ON DATABASE %I TO %I',current_database(), :'worker_role') \gexec
SELECT format('GRANT USAGE ON SCHEMA grow_private TO %I', :'worker_role') \gexec
SELECT format('GRANT EXECUTE ON FUNCTION grow_private.notification_worker_scope(),grow_private.notification_claim(),grow_private.notification_begin(uuid,text,uuid,uuid,text,uuid,text),grow_private.notification_complete(uuid,text,text,text,text,text) TO %I', :'worker_role') \gexec
INSERT INTO grow_private.notification_worker_bindings(tenant_id,login_role) VALUES(:'tenant_id'::uuid,:'worker_role'::name) ON CONFLICT(tenant_id,login_role) DO NOTHING;
COMMIT;
