-- GROW-R03: explicit scoped 420ID mapping, dual credentials, durable replay denial.
BEGIN;
SELECT pg_advisory_xact_lock(420203);
CREATE TABLE grow_private.dashboard_account_bindings (
 tenant_id uuid NOT NULL,
 subject_id text NOT NULL,
 app_subject uuid NOT NULL CHECK(app_subject::text ~ '^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'),
 enabled boolean NOT NULL DEFAULT true,
 enrolled_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 revoked_at timestamptz,
 PRIMARY KEY(tenant_id,subject_id),
 UNIQUE(tenant_id,app_subject),
 FOREIGN KEY(tenant_id,subject_id) REFERENCES grow_private.memberships(tenant_id,subject_id)
);
ALTER TABLE grow_private.dashboard_account_bindings ENABLE ROW LEVEL SECURITY;
ALTER TABLE grow_private.dashboard_account_bindings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_scoped ON grow_private.dashboard_account_bindings
 USING(tenant_id=grow_private.current_tenant()) WITH CHECK(tenant_id=grow_private.current_tenant());
ALTER TABLE grow_private.dashboard_sessions ADD COLUMN account_subject uuid;
ALTER TABLE grow_private.dashboard_sessions ADD COLUMN account_session_hash bytea CHECK(octet_length(account_session_hash)=32);
-- Invalidate pre-R03 cookies; no automatic conversion from certificate-only sessions.
ALTER TABLE grow_private.dashboard_sessions NO FORCE ROW LEVEL SECURITY;
UPDATE grow_private.dashboard_sessions SET revoked_at=clock_timestamp() WHERE revoked_at IS NULL;
ALTER TABLE grow_private.dashboard_sessions FORCE ROW LEVEL SECURITY;
ALTER TABLE grow_private.dashboard_sessions ADD CONSTRAINT dashboard_dual_session_required
 CHECK(revoked_at IS NOT NULL OR (identity_fingerprint IS NOT NULL AND account_subject IS NOT NULL AND account_session_hash IS NOT NULL));
CREATE FUNCTION grow_private.prevent_dashboard_unrevocation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF OLD.revoked_at IS NOT NULL AND NEW.revoked_at IS DISTINCT FROM OLD.revoked_at THEN
  RAISE EXCEPTION 'retired Grow session cannot be revived' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END $$;
REVOKE ALL ON FUNCTION grow_private.prevent_dashboard_unrevocation() FROM PUBLIC;
CREATE TRIGGER dashboard_session_irrevocable BEFORE UPDATE OF revoked_at ON grow_private.dashboard_sessions
 FOR EACH ROW EXECUTE FUNCTION grow_private.prevent_dashboard_unrevocation();
CREATE TABLE grow_private.dashboard_action_requests (
 tenant_id uuid NOT NULL,
 subject_id text NOT NULL,
 request_id uuid NOT NULL,
 received_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(tenant_id,subject_id,request_id),
 FOREIGN KEY(tenant_id,subject_id) REFERENCES grow_private.memberships(tenant_id,subject_id)
);
ALTER TABLE grow_private.dashboard_action_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE grow_private.dashboard_action_requests FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_scoped ON grow_private.dashboard_action_requests
 USING(tenant_id=grow_private.current_tenant()) WITH CHECK(tenant_id=grow_private.current_tenant());
-- Changes to role, scope, membership, certificate or mapping permanently
-- retire existing cookies, even if a subject is subsequently reinstated.
CREATE FUNCTION grow_private.retire_dashboard_sessions() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 PERFORM pg_advisory_xact_lock(hashtextextended(OLD.tenant_id::text || ':' || OLD.subject_id,420303));
 UPDATE grow_private.dashboard_sessions SET revoked_at=clock_timestamp()
 WHERE tenant_id=OLD.tenant_id AND subject_id=OLD.subject_id AND revoked_at IS NULL;
 IF TG_OP='DELETE' THEN RETURN OLD; END IF;
 RETURN NEW;
END $$;
REVOKE ALL ON FUNCTION grow_private.retire_dashboard_sessions() FROM PUBLIC;
CREATE TRIGGER dashboard_membership_changed BEFORE UPDATE OF state,role,facility_id,zone_id OR DELETE ON grow_private.memberships
 FOR EACH ROW EXECUTE FUNCTION grow_private.retire_dashboard_sessions();
CREATE TRIGGER dashboard_certificate_changed BEFORE UPDATE OF enabled,revoked_at,cert_fingerprint OR DELETE ON grow_private.dashboard_identities
 FOR EACH ROW EXECUTE FUNCTION grow_private.retire_dashboard_sessions();
CREATE TRIGGER dashboard_mapping_changed BEFORE UPDATE OR DELETE ON grow_private.dashboard_account_bindings
 FOR EACH ROW EXECUTE FUNCTION grow_private.retire_dashboard_sessions();
COMMIT;
