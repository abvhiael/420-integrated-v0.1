-- RM11: preserve immutable evidence metadata while allowing independently approved
-- cryptographic rotation and expired-payload erasure. Historical migrations unchanged.
ALTER TABLE doobr_private.private_delivery_data
 DROP CONSTRAINT address_envelope_v1, DROP CONSTRAINT recipient_envelope_v1, DROP CONSTRAINT location_envelope_v1,
 ALTER COLUMN address_ciphertext DROP NOT NULL, ALTER COLUMN address_key_version DROP NOT NULL,
 ADD COLUMN erased_at timestamptz;
ALTER TABLE doobr_private.custody_evidence DROP CONSTRAINT custody_envelope_v1,
 ALTER COLUMN evidence_ciphertext DROP NOT NULL, ALTER COLUMN key_version DROP NOT NULL,
 ADD COLUMN erased_at timestamptz;
ALTER TABLE doobr_private.location_samples DROP CONSTRAINT tracking_envelope_v1,
 ALTER COLUMN ciphertext DROP NOT NULL, ALTER COLUMN key_version DROP NOT NULL,
 ADD COLUMN legal_hold boolean NOT NULL DEFAULT false, ADD COLUMN erased_at timestamptz;
ALTER TABLE doobr_private.return_events DROP CONSTRAINT return_envelope_v1,
 ALTER COLUMN proof_ciphertext DROP NOT NULL, ALTER COLUMN key_version DROP NOT NULL,
 ADD COLUMN legal_hold boolean NOT NULL DEFAULT false, ADD COLUMN erased_at timestamptz;

CREATE FUNCTION doobr_private.rm11_envelope(cipher bytea, version text) RETURNS boolean
 LANGUAGE sql IMMUTABLE SET search_path=pg_catalog AS $$
 SELECT CASE WHEN cipher IS NULL THEN version IS NULL ELSE
  version IS NOT NULL AND version ~ '^[A-Za-z0-9_.-]{1,128}$' AND octet_length(cipher)>=33
  AND substring(cipher FROM 1 FOR 4) IN (decode('44425231','hex'),decode('44425232','hex')) END
$$;
ALTER TABLE doobr_private.private_delivery_data ADD CONSTRAINT rm11_private_envelope CHECK (
 doobr_private.rm11_envelope(address_ciphertext,address_key_version) AND
 doobr_private.rm11_envelope(recipient_ciphertext,recipient_key_version) AND
 doobr_private.rm11_envelope(location_ciphertext,location_key_version) AND
 ((erased_at IS NULL AND address_ciphertext IS NOT NULL) OR
 (erased_at IS NOT NULL AND address_ciphertext IS NULL AND recipient_ciphertext IS NULL AND location_ciphertext IS NULL)));
ALTER TABLE doobr_private.custody_evidence ADD CONSTRAINT rm11_custody_envelope CHECK (
 doobr_private.rm11_envelope(evidence_ciphertext,key_version) AND ((erased_at IS NULL)=(evidence_ciphertext IS NOT NULL)));
ALTER TABLE doobr_private.location_samples ADD CONSTRAINT rm11_location_envelope CHECK (
 doobr_private.rm11_envelope(ciphertext,key_version) AND ((erased_at IS NULL)=(ciphertext IS NOT NULL)));
ALTER TABLE doobr_private.return_events ADD CONSTRAINT rm11_return_envelope CHECK (
 doobr_private.rm11_envelope(proof_ciphertext,key_version) AND ((erased_at IS NULL)=(proof_ciphertext IS NOT NULL)));

CREATE TABLE doobr_private.privacy_actions(
 tenant_id uuid NOT NULL, operation_id uuid NOT NULL, order_id uuid NOT NULL,
 object_kind text NOT NULL CHECK(object_kind IN ('DELIVERY','CUSTODY','LOCATION','RETURN')),
 object_ref text NOT NULL CHECK(length(object_ref) BETWEEN 1 AND 64),
 action text NOT NULL CHECK(action IN ('READ','ROTATE','ERASE')),
 actor_id uuid NOT NULL, issuer text NOT NULL, proof_id text NOT NULL,
 proof_digest text NOT NULL CHECK(proof_digest ~ '^[0-9a-f]{64}$'),
 before_digest text NOT NULL CHECK(before_digest ~ '^[0-9a-f]{64}$'),
 after_digest text NOT NULL CHECK(after_digest ~ '^[0-9a-f]{64}$'),
 recorded_at timestamptz NOT NULL,
 PRIMARY KEY(tenant_id,operation_id), UNIQUE(issuer,proof_id),
 FOREIGN KEY(tenant_id,order_id) REFERENCES doobr_private.delivery_orders(tenant_id,order_id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES doobr_private.actors(tenant_id,actor_id)
);
ALTER TABLE doobr_private.privacy_actions ENABLE ROW LEVEL SECURITY;
ALTER TABLE doobr_private.privacy_actions FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON doobr_private.privacy_actions
 USING(tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid)
 WITH CHECK(tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid);
CREATE TRIGGER rm11_receipt_immutable BEFORE UPDATE OR DELETE ON doobr_private.privacy_actions
 FOR EACH ROW EXECUTE FUNCTION doobr_private.block_audit_modification();
CREATE TRIGGER rm11_retention_audit_immutable BEFORE UPDATE OR DELETE ON doobr_private.retention_audit
 FOR EACH ROW EXECUTE FUNCTION doobr_private.block_audit_modification();

-- No erasure by the application role; even the privacy writer cannot bypass holds,
-- expiry, or reintroduce erased data. Historical metadata is not physically deleted.
CREATE FUNCTION doobr_private.rm11_guard_payload() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'private evidence metadata is immutable'; END IF;
 IF TG_OP='INSERT' THEN
  IF NEW.erased_at IS NOT NULL THEN RAISE EXCEPTION 'invalid new tombstone'; END IF;
  RETURN NEW;
 END IF;
 IF OLD.erased_at IS NOT NULL AND NEW IS DISTINCT FROM OLD THEN RAISE EXCEPTION 'erased record immutable'; END IF;
 IF NEW.erased_at IS NOT NULL AND OLD.erased_at IS NULL THEN
  IF OLD.legal_hold OR NEW.legal_hold OR OLD.retention_until>clock_timestamp() OR
    NEW.erased_at>clock_timestamp() OR EXISTS(
      SELECT 1 FROM doobr_private.private_delivery_data d
       WHERE d.tenant_id=OLD.tenant_id AND d.order_id=OLD.order_id AND d.legal_hold)
   THEN RAISE EXCEPTION 'retention or legal hold blocks erasure'; END IF;
  IF TG_TABLE_NAME<>'location_samples' AND NOT EXISTS(
    SELECT 1 FROM doobr_private.delivery_orders o WHERE o.tenant_id=OLD.tenant_id
    AND o.order_id=OLD.order_id AND o.state IN ('CLOSED','CANCELLED','EXPIRED','RECONCILED'))
   THEN RAISE EXCEPTION 'active case blocks erasure'; END IF;
 END IF;
 RETURN NEW;
END $$;
DO $$
DECLARE t text;
BEGIN
 FOREACH t IN ARRAY ARRAY['private_delivery_data','custody_evidence','location_samples','return_events'] LOOP
  EXECUTE format('CREATE TRIGGER rm11_payload_guard BEFORE INSERT OR UPDATE OR DELETE ON doobr_private.%I FOR EACH ROW EXECUTE FUNCTION doobr_private.rm11_guard_payload()',t);
 END LOOP;
END $$;
REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA doobr_private FROM PUBLIC;

-- Bind each payload mutation to its durable receipt in the same transaction.
CREATE FUNCTION doobr_private.rm11_payload_digest(row_data jsonb, kind text) RETURNS text
 LANGUAGE sql IMMUTABLE SET search_path=pg_catalog AS $$
 SELECT encode(sha256(convert_to((CASE kind
 WHEN 'DELIVERY' THEN jsonb_build_array(row_data->'address_ciphertext',row_data->'address_key_version',
  row_data->'recipient_ciphertext',row_data->'recipient_key_version',row_data->'location_ciphertext',row_data->'location_key_version')
 WHEN 'CUSTODY' THEN jsonb_build_array(row_data->'evidence_ciphertext',row_data->'key_version')
 WHEN 'LOCATION' THEN jsonb_build_array(row_data->'ciphertext',row_data->'key_version')
 WHEN 'RETURN' THEN jsonb_build_array(row_data->'proof_ciphertext',row_data->'key_version')
 END)::text,'UTF8')),'hex')
$$;
CREATE FUNCTION doobr_private.rm11_receipt_guard() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private SET bytea_output='hex' AS $$
DECLARE kind text; ref text; before_hash text; after_hash text; op text;
BEGIN
 kind:=CASE TG_TABLE_NAME WHEN 'private_delivery_data' THEN 'DELIVERY' WHEN 'custody_evidence' THEN 'CUSTODY'
       WHEN 'location_samples' THEN 'LOCATION' ELSE 'RETURN' END;
 ref:=CASE kind WHEN 'DELIVERY' THEN OLD.order_id::text
  WHEN 'CUSTODY' THEN to_jsonb(OLD)->>'evidence_id' WHEN 'LOCATION' THEN to_jsonb(OLD)->>'sequence'
  ELSE to_jsonb(OLD)->>'event_id' END;
 before_hash:=doobr_private.rm11_payload_digest(to_jsonb(OLD),kind);
 after_hash:=doobr_private.rm11_payload_digest(to_jsonb(NEW),kind);
 IF before_hash=after_hash THEN RETURN NEW; END IF;
 op:=CASE WHEN NEW.erased_at IS NOT NULL THEN 'ERASE' ELSE 'ROTATE' END;
 IF NOT EXISTS(SELECT 1 FROM doobr_private.privacy_actions a WHERE a.tenant_id=NEW.tenant_id AND a.order_id=NEW.order_id
  AND a.object_kind=kind AND a.object_ref=ref AND a.action=op AND a.before_digest=before_hash AND a.after_digest=after_hash
  AND a.recorded_at>=transaction_timestamp()) THEN
  RAISE EXCEPTION 'matching private data mutation receipt absent';
 END IF;
 RETURN NEW;
END $$;
DO $$
DECLARE t text;
BEGIN
 FOREACH t IN ARRAY ARRAY['private_delivery_data','custody_evidence','location_samples','return_events'] LOOP
  EXECUTE format('CREATE CONSTRAINT TRIGGER rm11_receipt_guard AFTER UPDATE ON doobr_private.%I DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION doobr_private.rm11_receipt_guard()',t);
 END LOOP;
END $$;
REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA doobr_private FROM PUBLIC;
