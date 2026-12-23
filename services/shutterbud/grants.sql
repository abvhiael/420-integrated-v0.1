-- Run as operator in dedicated shutterbud database after migration. Do not share roles or central DB.
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT USAGE ON SCHEMA app420_sso,shutterbud TO shutterbud_runtime;
GRANT SELECT,INSERT,DELETE ON app420_sso.login_flows,app420_sso.sessions TO shutterbud_runtime;
GRANT SELECT,INSERT,UPDATE,DELETE ON app420_sso.rate_buckets TO shutterbud_runtime;
GRANT SELECT,INSERT ON shutterbud.profiles TO shutterbud_runtime;
GRANT UPDATE(handle,display_name,bio,classification,public,discoverable,status,updated_at) ON shutterbud.profiles TO shutterbud_runtime;

GRANT SELECT ON shutterbud.schema_versions TO shutterbud_runtime;
GRANT UPDATE(avatar,banner) ON shutterbud.profiles TO shutterbud_runtime;
GRANT SELECT,INSERT,DELETE ON shutterbud.follows,shutterbud.controls TO shutterbud_runtime;
GRANT UPDATE(state) ON shutterbud.follows TO shutterbud_runtime;
REVOKE EXECUTE ON FUNCTION shutterbud.blocked(text,text),shutterbud.can_view(text,text),shutterbud.can_interact(text,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION shutterbud.blocked(text,text),shutterbud.can_view(text,text),shutterbud.can_interact(text,text) TO shutterbud_runtime;
