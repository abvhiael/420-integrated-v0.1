-- Run as operator in dedicated shutterbud database after migration. Do not share roles or central DB.
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT USAGE ON SCHEMA app420_sso,shutterbud TO shutterbud_runtime;
GRANT SELECT,INSERT,DELETE ON app420_sso.login_flows,app420_sso.sessions TO shutterbud_runtime;
GRANT SELECT,INSERT,UPDATE,DELETE ON app420_sso.rate_buckets TO shutterbud_runtime;
GRANT SELECT,INSERT ON shutterbud.profiles TO shutterbud_runtime;
GRANT UPDATE(handle,display_name,bio,classification,public,discoverable,status,updated_at) ON shutterbud.profiles TO shutterbud_runtime;
