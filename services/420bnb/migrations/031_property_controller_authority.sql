-- BNB-R7: independently signed, monotonic controller history.
CREATE TABLE bnb_property_controller_revision (
 property_id uuid NOT NULL REFERENCES bnb_property(id) ON DELETE CASCADE,
 revision bigint NOT NULL CHECK(revision>0),
 controller_subject text NOT NULL,
 property_version bigint NOT NULL CHECK(property_version>0),
 issuer text NOT NULL, proof_jti text NOT NULL,
 place_id text NOT NULL, jurisdiction_id text NOT NULL,
 decision text NOT NULL CHECK(decision IN ('allowed','revoked')),
 evidence_reference text NOT NULL CHECK(length(evidence_reference) BETWEEN 1 AND 160),
 effective_at timestamptz NOT NULL, expires_at timestamptz NOT NULL,
 PRIMARY KEY(property_id,revision), UNIQUE(issuer,proof_jti),
 CHECK(expires_at>effective_at)
);
CREATE VIEW bnb_current_property_controller AS
 SELECT DISTINCT ON(property_id) * FROM bnb_property_controller_revision
 ORDER BY property_id,revision DESC;
CREATE TRIGGER bnb_projection_dirty AFTER INSERT ON bnb_property_controller_revision
 FOR EACH ROW EXECUTE FUNCTION bnb_projection_source_changed();
-- Existing reviewed claims are not silently promoted into new legal authority.
CREATE FUNCTION bnb_current_legal_authority(pid uuid) RETURNS boolean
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
 AND j.decision='allowed' AND j.revoked_at IS NULL AND j.effective_at<=clock_timestamp() AND j.expires_at>clock_timestamp())
$$;
