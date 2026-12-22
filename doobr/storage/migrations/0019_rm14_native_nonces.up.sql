-- RM14: one-time native device request proofs, independent of command deduplication.
CREATE TABLE doobr_private.native_request_nonces (
 tenant_id uuid NOT NULL,
 device_id uuid NOT NULL,
 nonce uuid NOT NULL,
 expires_at timestamptz NOT NULL,
 PRIMARY KEY (tenant_id,device_id,nonce)
);
CREATE INDEX native_nonce_expiry ON doobr_private.native_request_nonces(tenant_id,device_id,expires_at);
ALTER TABLE doobr_private.native_request_nonces ENABLE ROW LEVEL SECURITY;
ALTER TABLE doobr_private.native_request_nonces FORCE ROW LEVEL SECURITY;
CREATE POLICY native_request_nonce_tenant ON doobr_private.native_request_nonces
 USING (tenant_id = nullif(current_setting('doobr.tenant_id',true),'')::uuid)
 WITH CHECK (tenant_id = nullif(current_setting('doobr.tenant_id',true),'')::uuid);
-- Runtime cannot delete current proofs or shorten their lifetime. Cleanup uses
-- trusted database time; even future-skewed proofs expire before reclamation.
CREATE FUNCTION doobr_private.rm14_prune_native_nonces(device uuid) RETURNS void
 LANGUAGE sql SECURITY INVOKER SET search_path=pg_catalog,doobr_private AS $$
 DELETE FROM doobr_private.native_request_nonces
 WHERE tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid
 AND device_id=device AND expires_at < clock_timestamp()
 $$;
-- Restrict deletion by policy to expired rows, in addition to the tenant policy.
CREATE POLICY native_nonce_expired_delete ON doobr_private.native_request_nonces
 AS RESTRICTIVE FOR DELETE USING (expires_at < clock_timestamp());
