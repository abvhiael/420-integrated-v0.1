-- Disposable R02 qualification only: non-owner, non-superuser role.
\set ON_ERROR_STOP on
CREATE ROLE grow_r02_runtime LOGIN PASSWORD 'ci-private-only' NOBYPASSRLS;
GRANT USAGE ON SCHEMA grow_private TO grow_r02_runtime;
GRANT EXECUTE ON FUNCTION grow_private.current_tenant() TO grow_r02_runtime;
GRANT SELECT, INSERT ON ALL TABLES IN SCHEMA grow_private TO grow_r02_runtime;
REVOKE ALL ON grow_private.schema_migrations FROM grow_r02_runtime;
GRANT UPDATE(revoked_at) ON grow_private.dashboard_sessions TO grow_r02_runtime;
INSERT INTO grow_private.tenants(tenant_id,name,jurisdiction)
VALUES('aaaaaaaa-1111-4111-8111-111111111111','R02 private tenant','CA-SK');
INSERT INTO grow_private.memberships(tenant_id,subject_id,role,state)
VALUES('aaaaaaaa-1111-4111-8111-111111111111','ci-owner','OWNER','ACTIVE');
INSERT INTO grow_private.dashboard_identities(tenant_id,subject_id,cert_fingerprint)
VALUES('aaaaaaaa-1111-4111-8111-111111111111','ci-owner',sha256(convert_to('grow-ci-cert-owner','UTF8')));
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM pg_roles WHERE rolname='grow_r02_runtime' AND (rolsuper OR rolbypassrls OR rolcreaterole OR rolcreatedb)) THEN
   RAISE EXCEPTION 'privileged runtime role';
 END IF;
 IF EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace JOIN pg_roles r ON r.oid=c.relowner WHERE n.nspname='grow_private' AND r.rolname='grow_r02_runtime') THEN
   RAISE EXCEPTION 'runtime owns private tables';
 END IF;
END $$;
