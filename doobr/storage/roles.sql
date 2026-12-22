-- Administrator-only bootstrap for an explicitly approved dedicated DOOBr database.
-- No passwords, shared-schema mutations, or provider superuser grants.
BEGIN;
DO $roles$
DECLARE r text;
BEGIN
 FOREACH r IN ARRAY ARRAY['doobr_owner','doobr_migrator','doobr_runtime','doobr_readonly','doobr_identity_writer','doobr_privacy_writer'] LOOP
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname=r) THEN
   EXECUTE format('CREATE ROLE %I NOLOGIN NOINHERIT NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS',r);
  END IF;
  IF EXISTS (SELECT FROM pg_roles WHERE rolname=r AND (rolcanlogin OR rolinherit OR rolsuper OR rolcreatedb OR rolcreaterole OR rolreplication OR rolbypassrls)) THEN
   RAISE EXCEPTION 'unsafe pre-existing role: %',r;
  END IF;
 END LOOP;
END $roles$;
GRANT doobr_owner TO doobr_migrator;
CREATE EXTENSION IF NOT EXISTS postgis;
COMMIT;
