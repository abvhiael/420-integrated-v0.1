-- RM03: forward-only integrity correction. Existing invalid rows MUST be reconciled
-- before migration; no silent data deletion or fabricated encryption evidence.
ALTER TABLE doobr_private.role_grants DROP CONSTRAINT role_grants_role_check;
ALTER TABLE doobr_private.role_grants ADD CONSTRAINT role_grants_role_check
 CHECK (role IN ('CONSUMER','COURIER','RETAILER','OPERATOR','SAFETY','COMPLIANCE'));
ALTER TABLE doobr_private.private_delivery_data
 ADD CONSTRAINT address_envelope_v1 CHECK (octet_length(address_ciphertext)>=33 AND substring(address_ciphertext from 1 for 4)=decode('44425231','hex')),
 ADD CONSTRAINT recipient_envelope_v1 CHECK (recipient_ciphertext IS NULL OR (octet_length(recipient_ciphertext)>=33 AND substring(recipient_ciphertext from 1 for 4)=decode('44425231','hex') AND length(recipient_key_version)>0)),
 ADD CONSTRAINT location_envelope_v1 CHECK (location_ciphertext IS NULL OR (octet_length(location_ciphertext)>=33 AND substring(location_ciphertext from 1 for 4)=decode('44425231','hex') AND length(location_key_version)>0)),
 ADD CONSTRAINT private_retention_time CHECK (retention_until>created_at);
ALTER TABLE doobr_private.custody_evidence
 ADD CONSTRAINT custody_envelope_v1 CHECK (octet_length(evidence_ciphertext)>=33 AND substring(evidence_ciphertext from 1 for 4)=decode('44425231','hex') AND length(key_version)>0),
 ADD CONSTRAINT custody_retention_time CHECK (retention_until>recorded_at);
ALTER TABLE doobr_private.location_samples ADD CONSTRAINT tracking_envelope_v1
 CHECK (octet_length(ciphertext)>=33 AND substring(ciphertext from 1 for 4)=decode('44425231','hex'));
ALTER TABLE doobr_private.return_events ADD CONSTRAINT return_envelope_v1
 CHECK (octet_length(proof_ciphertext)>=33 AND substring(proof_ciphertext from 1 for 4)=decode('44425231','hex'));
-- Lock acquisition by runtime must not grant actual authority to change actor identity.
CREATE FUNCTION doobr_private.reject_actor_identity_change() RETURNS trigger
 LANGUAGE plpgsql SET search_path=pg_catalog,doobr_private AS $body$
 BEGIN
  IF NEW.actor_id IS DISTINCT FROM OLD.actor_id THEN
   RAISE EXCEPTION 'actor identity immutable';
  END IF;
  RETURN NEW;
 END $body$;
CREATE TRIGGER immutable_actor_identity BEFORE UPDATE OF actor_id ON doobr_private.actors
 FOR EACH ROW EXECUTE FUNCTION doobr_private.reject_actor_identity_change();
REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA doobr_private FROM PUBLIC;
