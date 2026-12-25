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
GRANT UPDATE(state,audience,caption,hashtags,mentions,location_country,location_region,scheduled_at,published_at,revision,schedule_attempts,schedule_retry_at) ON shutterbud.posts TO shutterbud_runtime;
REVOKE EXECUTE ON FUNCTION shutterbud.reset_schedule_retry() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION shutterbud.reset_schedule_retry() TO shutterbud_runtime;
GRANT SELECT,INSERT,DELETE ON shutterbud.post_images,shutterbud.collaborators,shutterbud.post_likes,shutterbud.post_comments,shutterbud.galleries,shutterbud.gallery_posts,shutterbud.collections,shutterbud.post_saves,shutterbud.collection_posts TO shutterbud_runtime;
GRANT UPDATE(alt) ON shutterbud.post_images TO shutterbud_runtime;
GRANT UPDATE(state) ON shutterbud.collaborators TO shutterbud_runtime;
REVOKE EXECUTE ON FUNCTION shutterbud.post_visible(uuid,text),shutterbud.gallery_visible(uuid,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION shutterbud.post_visible(uuid,text),shutterbud.gallery_visible(uuid,text) TO shutterbud_runtime;

GRANT SELECT,INSERT ON shutterbud.visuals TO shutterbud_runtime;
GRANT UPDATE(state,caption,published_at,expires_at) ON shutterbud.visuals TO shutterbud_runtime;
GRANT SELECT,INSERT,DELETE ON shutterbud.visual_frames,shutterbud.visual_uploads,shutterbud.visual_views,shutterbud.highlights,shutterbud.highlight_items TO shutterbud_runtime;
GRANT UPDATE(data,received,state,updated_at) ON shutterbud.visual_uploads TO shutterbud_runtime;
REVOKE EXECUTE ON FUNCTION shutterbud.visual_audience(text,text,text),shutterbud.visual_live(uuid,text),shutterbud.highlight_access(uuid,uuid,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION shutterbud.visual_audience(text,text,text),shutterbud.visual_live(uuid,text),shutterbud.highlight_access(uuid,uuid,text) TO shutterbud_runtime;

GRANT SELECT ON shutterbud.canonical_media_policy TO shutterbud_runtime;
GRANT SELECT,INSERT ON shutterbud.canonical_media TO shutterbud_runtime;
GRANT UPDATE(staged,target_hash,asset,plan,commitment,stage,withdrawn) ON shutterbud.canonical_media TO shutterbud_runtime;
REVOKE EXECUTE ON FUNCTION shutterbud.withdraw_canonical_frame() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION shutterbud.withdraw_canonical_frame() TO shutterbud_runtime;

GRANT SELECT,INSERT,DELETE ON shutterbud.feed_preferences,shutterbud.feed_snapshots,shutterbud.notice_preferences,shutterbud.notice_events TO shutterbud_runtime;
GRANT UPDATE(personalized,interests,excluded,hidden,revision) ON shutterbud.feed_preferences TO shutterbud_runtime;
GRANT UPDATE(in_app,push,email) ON shutterbud.notice_preferences TO shutterbud_runtime;
GRANT UPDATE(read_at) ON shutterbud.notice_events TO shutterbud_runtime;
GRANT SELECT,INSERT ON shutterbud.notice_delivery TO shutterbud_runtime;
GRANT UPDATE(status,attempts,next_attempt) ON shutterbud.notice_delivery TO shutterbud_runtime;
GRANT SELECT,INSERT ON shutterbud.dm_preferences,shutterbud.dm_contexts,shutterbud.dm_rate TO shutterbud_runtime;
GRANT UPDATE(mode) ON shutterbud.dm_preferences TO shutterbud_runtime;
GRANT UPDATE(state) ON shutterbud.dm_contexts TO shutterbud_runtime;
GRANT UPDATE(hour,attempts) ON shutterbud.dm_rate TO shutterbud_runtime;
REVOKE EXECUTE ON FUNCTION shutterbud.notice_current(text,text,text,uuid),shutterbud.queue_notice(text,text,text,uuid),shutterbud.notice_trigger() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION shutterbud.notice_current(text,text,text,uuid),shutterbud.queue_notice(text,text,text,uuid),shutterbud.notice_trigger() TO shutterbud_runtime;

GRANT SELECT,INSERT ON shutterbud.reward_consent,shutterbud.reward_requests TO shutterbud_runtime;
GRANT UPDATE(enabled,revision,changed_at) ON shutterbud.reward_consent TO shutterbud_runtime;

GRANT SELECT ON shutterbud.sponsored_admissions TO shutterbud_runtime;
GRANT SELECT,INSERT ON shutterbud.sponsored_opt_in TO shutterbud_runtime;
GRANT UPDATE(enabled,revision) ON shutterbud.sponsored_opt_in TO shutterbud_runtime;
GRANT SELECT,INSERT,DELETE ON shutterbud.sponsored_observations TO shutterbud_runtime;
GRANT UPDATE(finished_at,cancelled,canonical_engagement,review_commitment,last_sample_at,foreground_ms,seen_mask) ON shutterbud.sponsored_observations TO shutterbud_runtime;

-- SB-12: immutable commercial terms; no locally writable payment state.
GRANT SELECT,INSERT ON shutterbud.studio_business,shutterbud.studio_offers,shutterbud.studio_premium,shutterbud.studio_orders,shutterbud.studio_collaborations TO shutterbud_runtime;
GRANT UPDATE(label,enabled) ON shutterbud.studio_business TO shutterbud_runtime;
GRANT UPDATE(title,enabled) ON shutterbud.studio_offers TO shutterbud_runtime;
GRANT UPDATE(title,body,image,enabled) ON shutterbud.studio_premium TO shutterbud_runtime;
GRANT UPDATE(cancelled) ON shutterbud.studio_orders TO shutterbud_runtime;
GRANT UPDATE(state) ON shutterbud.studio_collaborations TO shutterbud_runtime;
GRANT UPDATE(sponsorship) ON shutterbud.posts,shutterbud.visuals TO shutterbud_runtime;

-- SB-13: original bytes, source hash and normalized baseline are immutable to the runtime.
GRANT SELECT,INSERT,DELETE ON shutterbud.darkroom_drafts TO shutterbud_runtime;
GRANT UPDATE(recipe,rendition,rendition_sha256,cover,duration_ms,captions,revision,updated_at) ON shutterbud.darkroom_drafts TO shutterbud_runtime;

-- SB-14: restricted membership and immutable contribution identity.
GRANT SELECT,INSERT ON shutterbud.communities,shutterbud.community_members,shutterbud.community_collections,shutterbud.community_entries,shutterbud.community_rsvps,shutterbud.community_activity,shutterbud.community_audit TO shutterbud_runtime;
GRANT UPDATE(state) ON shutterbud.communities,shutterbud.community_collections,shutterbud.community_entries,shutterbud.community_activity TO shutterbud_runtime;
GRANT UPDATE(role,state) ON shutterbud.community_members TO shutterbud_runtime;
GRANT DELETE ON shutterbud.community_rsvps TO shutterbud_runtime;
GRANT USAGE,SELECT ON SEQUENCE shutterbud.community_audit_id_seq TO shutterbud_runtime;
REVOKE EXECUTE ON FUNCTION shutterbud.community_role(uuid,text),shutterbud.community_visible(uuid,text),shutterbud.guard_restricted_publication() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION shutterbud.community_role(uuid,text),shutterbud.community_visible(uuid,text),shutterbud.guard_restricted_publication() TO shutterbud_runtime;

-- SB-15 immutable stream identity and independent review authority.
GRANT SELECT,INSERT ON shutterbud.live_rooms,shutterbud.live_viewers,shutterbud.live_roles,shutterbud.live_chat,shutterbud.live_segments,shutterbud.live_reports,shutterbud.live_audit TO shutterbud_runtime;
GRANT SELECT ON shutterbud.live_reviews TO shutterbud_runtime;
GRANT UPDATE(state,heartbeat,ended_at,next_seq,total_ms,peak,purged) ON shutterbud.live_rooms TO shutterbud_runtime;
GRANT UPDATE(lease_until,last_seen) ON shutterbud.live_viewers TO shutterbud_runtime;
GRANT UPDATE(role) ON shutterbud.live_roles TO shutterbud_runtime;
GRANT UPDATE(hidden) ON shutterbud.live_chat TO shutterbud_runtime;
GRANT USAGE,SELECT ON SEQUENCE shutterbud.live_chat_id_seq,shutterbud.live_audit_id_seq TO shutterbud_runtime;
REVOKE EXECUTE ON FUNCTION shutterbud.live_visible(uuid,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION shutterbud.live_visible(uuid,text) TO shutterbud_runtime;

-- SB-16: independent operator admissions, limited transitions and opaque audit.
GRANT SELECT ON shutterbud.safety_authority,shutterbud.safety_adults,shutterbud.safety_identity TO shutterbud_runtime;
GRANT SELECT,INSERT ON shutterbud.safety_cases,shutterbud.safety_restrictions,shutterbud.safety_disputes,shutterbud.safety_audit TO shutterbud_runtime;
GRANT UPDATE(state,reviewer,appeal,decision,revision,updated_at,detail) ON shutterbud.safety_cases TO shutterbud_runtime;
GRANT UPDATE(hidden,sensitive,revision) ON shutterbud.safety_restrictions TO shutterbud_runtime;
GRANT USAGE,SELECT ON SEQUENCE shutterbud.safety_audit_id_seq TO shutterbud_runtime;
REVOKE EXECUTE ON FUNCTION shutterbud.safety_visible(text,text,text),shutterbud.safety_hidden(text,text),shutterbud.safety_scope(text,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION shutterbud.safety_visible(text,text,text),shutterbud.safety_hidden(text,text),shutterbud.safety_scope(text,text) TO shutterbud_runtime;

REVOKE EXECUTE ON FUNCTION shutterbud.safety_delete_private(text),shutterbud.safety_prune() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION shutterbud.safety_delete_private(text),shutterbud.safety_prune() TO shutterbud_runtime;

-- SB-17: immutable scope and source identity, revocation only.
GRANT SELECT,INSERT ON shutterbud.ecosystem_exports,shutterbud.ecosystem_references TO shutterbud_runtime;
GRANT UPDATE(revoked) ON shutterbud.ecosystem_exports,shutterbud.ecosystem_references TO shutterbud_runtime;
REVOKE EXECUTE ON FUNCTION shutterbud.ecosystem_export_current(uuid,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION shutterbud.ecosystem_export_current(uuid,text) TO shutterbud_runtime;
