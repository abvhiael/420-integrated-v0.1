-- Executed as doobr_owner after complete migration or isolated restore.
REVOKE ALL ON SCHEMA doobr_private FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA doobr_private FROM PUBLIC,doobr_runtime,doobr_readonly,doobr_identity_writer,doobr_privacy_writer;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA doobr_private FROM PUBLIC,doobr_runtime,doobr_readonly,doobr_identity_writer,doobr_privacy_writer;
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA doobr_private FROM PUBLIC,doobr_runtime,doobr_readonly,doobr_identity_writer,doobr_privacy_writer;
GRANT USAGE ON SCHEMA doobr_private TO doobr_runtime,doobr_readonly;
ALTER DEFAULT PRIVILEGES IN SCHEMA doobr_private REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
GRANT SELECT ON ALL TABLES IN SCHEMA doobr_private TO doobr_runtime;
GRANT SELECT ON doobr_private.schema_migrations,doobr_private.instance_heartbeats,
 doobr_private.operation_audit,doobr_private.order_commands,doobr_private.event_outbox,
 doobr_private.event_receipts,doobr_private.mobile_replay_receipts TO doobr_readonly;
GRANT INSERT ON doobr_private.retailer_prepaid_evidence,doobr_private.order_commands,
 doobr_private.dispatch_offers,doobr_private.dispatch_assignments,doobr_private.custody_evidence,
 doobr_private.location_permissions,doobr_private.location_samples,doobr_private.return_cases,
 doobr_private.return_events,doobr_private.console_cases,doobr_private.console_case_events,
 doobr_private.courier_region_presence,doobr_private.event_receipts,
 doobr_private.mobile_replay_receipts,doobr_private.instance_heartbeats TO doobr_runtime;
GRANT UPDATE (state,revision,updated_at,retailer_order_ref) ON doobr_private.delivery_orders TO doobr_runtime;
GRANT UPDATE (state,decided_at) ON doobr_private.dispatch_offers TO doobr_runtime;
GRANT UPDATE (state,released_at) ON doobr_private.dispatch_assignments TO doobr_runtime;
GRANT UPDATE (state,revoked_at,last_sequence,last_observed_at) ON doobr_private.location_permissions TO doobr_runtime;
GRANT UPDATE (state,closed_at) ON doobr_private.return_cases TO doobr_runtime;
GRANT UPDATE (state,revision,approver_id,approver_subject,reviewed_at,executed_at) ON doobr_private.console_cases TO doobr_runtime;
GRANT UPDATE (region_id,capacity,eligibility_verified_at,updated_at,expires_at) ON doobr_private.courier_region_presence TO doobr_runtime;
GRANT UPDATE (status,attempt_count,next_attempt_at,lease_owner,lease_until,last_error_code,delivered_at) ON doobr_private.event_outbox TO doobr_runtime;
GRANT UPDATE (last_seen_at) ON doobr_private.instance_heartbeats TO doobr_runtime;
GRANT UPDATE (actor_id) ON doobr_private.actors TO doobr_runtime;
-- The immutable actor trigger permits the privilege required for SELECT FOR UPDATE
-- but rejects identity changes. No direct authorization/session or audit mutation grants.

-- RM04: session writer isolated from ordinary runtime and role provisioning.
GRANT USAGE ON SCHEMA doobr_private TO doobr_identity_writer;
GRANT SELECT ON doobr_private.schema_migrations,doobr_private.actors,doobr_private.role_grants,
 doobr_private.identity_sessions,doobr_private.identity_devices,doobr_private.identity_session_bindings,
 doobr_private.wallet_consent_refs TO doobr_identity_writer;
GRANT INSERT ON doobr_private.identity_sessions,doobr_private.identity_devices,
 doobr_private.identity_session_bindings TO doobr_identity_writer;
GRANT UPDATE (revoked_at,wallet_consent,wallet_consent_expires_at) ON doobr_private.identity_sessions TO doobr_identity_writer;
GRANT UPDATE (revoked_at) ON doobr_private.identity_devices TO doobr_identity_writer;
GRANT INSERT ON doobr_private.wallet_consent_nonces TO doobr_runtime;

GRANT INSERT ON doobr_private.wallet_consent_refs TO doobr_identity_writer;
GRANT UPDATE (issuer_ref,consent_ref,expires_at) ON doobr_private.wallet_consent_refs TO doobr_identity_writer;

-- RM05: lifecycle_control and lifecycle_history are owner-managed/trigger-written only.
GRANT SELECT ON doobr_private.lifecycle_history,doobr_private.lifecycle_control TO doobr_readonly;

-- RM06: only trusted runtime may append scoped receipts; immutable, no policy/approval provisioning.
GRANT INSERT ON doobr_private.compliance_receipts TO doobr_runtime;
GRANT SELECT ON doobr_private.compliance_receipts TO doobr_readonly;
GRANT SELECT ON doobr_private.compliance_publications TO doobr_readonly;

-- RM07 append-only observations; claim tables are trigger-written only.
GRANT INSERT ON doobr_private.financial_observations TO doobr_runtime;
GRANT SELECT ON doobr_private.financial_observations,doobr_private.financial_claims,doobr_private.financial_vault_claims TO doobr_readonly;

-- RM10 append-only evidence and canonical linkage, no update/delete.
GRANT INSERT ON doobr_private.case_authority_receipts,doobr_private.arbitration_links,doobr_private.arbitration_observations TO doobr_runtime;

-- RM11: separate non-owner privacy maintenance login; no role/session/policy provisioning.
GRANT USAGE ON SCHEMA doobr_private TO doobr_privacy_writer;
GRANT SELECT ON doobr_private.schema_migrations,doobr_private.delivery_orders,doobr_private.private_delivery_data,
 doobr_private.custody_evidence,doobr_private.location_samples,doobr_private.return_events,
 doobr_private.privacy_actions TO doobr_privacy_writer;
GRANT UPDATE (address_ciphertext,address_key_version,recipient_ciphertext,recipient_key_version,location_ciphertext,location_key_version,erased_at)
 ON doobr_private.private_delivery_data TO doobr_privacy_writer;
GRANT UPDATE (evidence_ciphertext,key_version,erased_at) ON doobr_private.custody_evidence TO doobr_privacy_writer;
GRANT UPDATE (ciphertext,key_version,erased_at) ON doobr_private.location_samples TO doobr_privacy_writer;
GRANT UPDATE (proof_ciphertext,key_version,erased_at) ON doobr_private.return_events TO doobr_privacy_writer;
GRANT INSERT ON doobr_private.privacy_actions TO doobr_privacy_writer;
GRANT SELECT ON doobr_private.privacy_actions TO doobr_readonly;
GRANT EXECUTE ON FUNCTION doobr_private.rm11_envelope(bytea,text) TO doobr_runtime,doobr_privacy_writer;
GRANT EXECUTE ON FUNCTION doobr_private.rm11_payload_digest(jsonb,text) TO doobr_privacy_writer;

-- RM14: append one-time device proof, and reclaim expired proofs only (RLS).
GRANT INSERT,DELETE ON doobr_private.native_request_nonces TO doobr_runtime;
GRANT EXECUTE ON FUNCTION doobr_private.rm14_prune_native_nonces(uuid) TO doobr_runtime;
