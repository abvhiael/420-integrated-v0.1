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

GRANT SELECT,INSERT ON shutterbud.posts,shutterbud.publication_commands TO shutterbud_runtime;
GRANT UPDATE(state,audience,caption,hashtags,mentions,location_country,location_region,scheduled_at,published_at,revision) ON shutterbud.posts TO shutterbud_runtime;
GRANT SELECT,INSERT,DELETE ON shutterbud.post_images,shutterbud.collaborators,shutterbud.post_likes,shutterbud.post_comments,shutterbud.galleries,shutterbud.gallery_posts,shutterbud.collections,shutterbud.post_saves,shutterbud.collection_posts TO shutterbud_runtime;
GRANT UPDATE(alt) ON shutterbud.post_images TO shutterbud_runtime;
GRANT UPDATE(state) ON shutterbud.collaborators TO shutterbud_runtime;
REVOKE EXECUTE ON FUNCTION shutterbud.post_visible(uuid,text),shutterbud.gallery_visible(uuid,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION shutterbud.post_visible(uuid,text),shutterbud.gallery_visible(uuid,text) TO shutterbud_runtime;
