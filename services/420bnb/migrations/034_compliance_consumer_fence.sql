-- COMP-R10: an independently signed property approval must identify the exact
-- current jurisdiction publication and independently bound location proof.
-- No historical row is silently upgraded into current production authority.
ALTER TABLE bnb_compliance_eligibility
 ADD COLUMN jurisdiction_policy_revision bigint CHECK(jurisdiction_policy_revision>0),
 ADD COLUMN jurisdiction_policy_jti text,
 ADD COLUMN location_proof_jti text,
 ADD COLUMN approved_place_id text,
 ADD CHECK ((jurisdiction_policy_revision IS NULL AND jurisdiction_policy_jti IS NULL AND location_proof_jti IS NULL AND approved_place_id IS NULL)
 OR (jurisdiction_policy_revision IS NOT NULL AND jurisdiction_policy_jti IS NOT NULL AND location_proof_jti IS NOT NULL AND approved_place_id IS NOT NULL));
ALTER TABLE bnb_booking_request ADD COLUMN guest_eligibility_fence jsonb;

CREATE OR REPLACE FUNCTION bnb_current_legal_authority(pid uuid) RETURNS boolean
LANGUAGE sql VOLATILE SET search_path=public,pg_temp AS $$
 SELECT EXISTS(
 SELECT 1 FROM bnb_property p
 JOIN bnb_current_property_controller a ON a.property_id=p.id
 JOIN bnb_travel_place_binding b ON b.property_id=p.id
 JOIN bnb_compliance_eligibility e ON e.property_id=p.id
 JOIN bnb_travel_jurisdiction_policy j ON j.jurisdiction_id=b.jurisdiction_id
 WHERE p.id=pid AND a.controller_subject=p.host_subject AND a.property_version=p.version
 AND a.decision='allowed' AND a.effective_at<=clock_timestamp() AND a.expires_at>clock_timestamp()
 AND a.place_id=b.place_id AND a.jurisdiction_id=b.jurisdiction_id
 AND b.property_version=p.version AND b.revoked_at IS NULL AND b.proof_expires_at>clock_timestamp()
 AND e.property_version=p.version AND e.jurisdiction_id=b.jurisdiction_id AND e.decision='allowed'
 AND e.revoked_at IS NULL AND e.effective_at<=clock_timestamp() AND e.expires_at>clock_timestamp()
 AND e.jurisdiction_policy_revision=j.revision AND e.jurisdiction_policy_jti=j.proof_jti
 AND e.location_proof_jti=b.proof_jti AND e.approved_place_id=b.place_id
 AND j.decision='allowed' AND j.revoked_at IS NULL AND j.effective_at<=clock_timestamp() AND j.expires_at>clock_timestamp())
$$;
-- Immediately invalidate historical public caches. The existing source triggers
-- continue to queue refresh on every jurisdiction, location or eligibility change.
UPDATE bnb_availability_projection SET invalidated_at=clock_timestamp() WHERE invalidated_at IS NULL;
UPDATE bnb_projection_work SET requested_revision=requested_revision+1,next_refresh_at=clock_timestamp();
