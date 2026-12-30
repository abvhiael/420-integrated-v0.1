-- Run as the dedicated schema owner after migration. The database operator
-- provisions LOGIN roles doobtube_owner, doobtube_runtime, doobtube_backup
-- with independent secret-provider credentials and no SUPERUSER/CREATEDB/
-- CREATEROLE/BYPASSRLS. No credential belongs in this file.
REVOKE ALL ON SCHEMA doobtube FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA doobtube FROM PUBLIC;
REVOKE ALL ON SCHEMA doobtube FROM doobtube_runtime, doobtube_backup;
REVOKE ALL ON ALL TABLES IN SCHEMA doobtube FROM doobtube_runtime, doobtube_backup;
GRANT USAGE ON SCHEMA doobtube TO doobtube_runtime, doobtube_backup;
GRANT SELECT ON ALL TABLES IN SCHEMA doobtube TO doobtube_backup;
GRANT SELECT ON doobtube.meta TO doobtube_runtime;
GRANT SELECT, INSERT ON doobtube.idempotency TO doobtube_runtime;
GRANT SELECT, INSERT, UPDATE ON doobtube.preferences, doobtube.jobs, doobtube.job_effects, doobtube.media_sessions TO doobtube_runtime;
GRANT SELECT, INSERT ON doobtube.dead_letters TO doobtube_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE ON doobtube.projection_blocks, doobtube.feed_items TO doobtube_runtime;
GRANT SELECT, INSERT, DELETE ON doobtube.edge_nonces TO doobtube_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE ON doobtube.projection_events, doobtube.projection_state, doobtube.feed_snapshots TO doobtube_runtime;

GRANT SELECT, INSERT, UPDATE, DELETE ON doobtube.relay_abuse_windows TO doobtube_runtime;
