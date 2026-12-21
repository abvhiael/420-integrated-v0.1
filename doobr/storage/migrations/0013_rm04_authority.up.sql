-- RM04 persistent authority binding: no authority creation or raw tokens.
CREATE TABLE doobr_private.identity_devices (
 tenant_id uuid NOT NULL, device_id uuid NOT NULL, actor_id uuid NOT NULL,
 key_digest bytea NOT NULL CHECK(octet_length(key_digest)=32),
 enrolled_at timestamptz NOT NULL, expires_at timestamptz NOT NULL, revoked_at timestamptz,
 PRIMARY KEY(tenant_id,device_id), UNIQUE(tenant_id,device_id,actor_id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES doobr_private.actors(tenant_id,actor_id),
 CHECK(expires_at>enrolled_at), CHECK(revoked_at IS NULL OR revoked_at>=enrolled_at)
);
ALTER TABLE doobr_private.identity_sessions ADD CONSTRAINT identity_session_actor_unique UNIQUE(tenant_id,session_id,actor_id);
CREATE TABLE doobr_private.identity_session_bindings (
 tenant_id uuid NOT NULL, session_id uuid NOT NULL, device_id uuid NOT NULL, actor_id uuid NOT NULL,
 PRIMARY KEY(tenant_id,session_id),
 FOREIGN KEY(tenant_id,session_id,actor_id) REFERENCES doobr_private.identity_sessions(tenant_id,session_id,actor_id),
 FOREIGN KEY(tenant_id,device_id,actor_id) REFERENCES doobr_private.identity_devices(tenant_id,device_id,actor_id)
);
CREATE TABLE doobr_private.wallet_consent_refs (
 tenant_id uuid NOT NULL, session_id uuid NOT NULL,
 issuer_ref text NOT NULL CHECK(length(issuer_ref) BETWEEN 1 AND 256),
 consent_ref text NOT NULL CHECK(length(consent_ref) BETWEEN 1 AND 256),
 expires_at timestamptz NOT NULL,
 PRIMARY KEY(tenant_id,session_id),
 FOREIGN KEY(tenant_id,session_id) REFERENCES doobr_private.identity_sessions(tenant_id,session_id)
);
CREATE TABLE doobr_private.wallet_consent_nonces (
 tenant_id uuid NOT NULL, issuer_ref text NOT NULL CHECK(length(issuer_ref) BETWEEN 1 AND 256),
 consent_digest bytea NOT NULL CHECK(octet_length(consent_digest)=32),
 nonce_digest bytea NOT NULL CHECK(octet_length(nonce_digest)=32),
 consumed_at timestamptz NOT NULL,
 PRIMARY KEY(tenant_id,issuer_ref,consent_digest),
 UNIQUE(tenant_id,issuer_ref,nonce_digest),
 FOREIGN KEY(tenant_id) REFERENCES doobr_private.tenants(tenant_id)
);
DO $rm04$
DECLARE t text;
BEGIN
 FOREACH t IN ARRAY ARRAY['identity_devices','identity_session_bindings','wallet_consent_refs','wallet_consent_nonces'] LOOP
  EXECUTE format('ALTER TABLE doobr_private.%I ENABLE ROW LEVEL SECURITY',t);
  EXECUTE format('ALTER TABLE doobr_private.%I FORCE ROW LEVEL SECURITY',t);
  EXECUTE format('CREATE POLICY tenant_isolation ON doobr_private.%I USING (tenant_id=nullif(current_setting(''doobr.tenant_id'',true),'''')::uuid) WITH CHECK (tenant_id=nullif(current_setting(''doobr.tenant_id'',true),'''')::uuid)',t);
 END LOOP;
END $rm04$;
CREATE FUNCTION doobr_private.reject_identity_unrevoke() RETURNS trigger
 LANGUAGE plpgsql SET search_path=pg_catalog,doobr_private AS $rm04$
 BEGIN
  IF OLD.revoked_at IS NOT NULL AND NEW.revoked_at IS DISTINCT FROM OLD.revoked_at THEN
   RAISE EXCEPTION 'revocation immutable';
  END IF;
  RETURN NEW;
 END $rm04$;
CREATE TRIGGER device_revocation_immutable BEFORE UPDATE OF revoked_at ON doobr_private.identity_devices
 FOR EACH ROW EXECUTE FUNCTION doobr_private.reject_identity_unrevoke();
CREATE TRIGGER session_revocation_immutable BEFORE UPDATE OF revoked_at ON doobr_private.identity_sessions
 FOR EACH ROW EXECUTE FUNCTION doobr_private.reject_identity_unrevoke();
REVOKE ALL ON doobr_private.identity_devices,doobr_private.identity_session_bindings,doobr_private.wallet_consent_refs,doobr_private.wallet_consent_nonces FROM PUBLIC;
REVOKE EXECUTE ON FUNCTION doobr_private.reject_identity_unrevoke() FROM PUBLIC;
