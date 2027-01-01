CREATE INDEX record_lifecycle_state ON record_lifecycle ((value::jsonb->>'state'));
CREATE INDEX record_relationship_left ON record_relationship ((value::jsonb->>'left_profile_id'));
CREATE INDEX record_relationship_right ON record_relationship ((value::jsonb->>'right_profile_id'));
CREATE INDEX media_owner ON private_media(profile);
CREATE INDEX evidence_owner ON private_evidence(profile);
CREATE INDEX replay_expiry ON replay(expires);
CREATE INDEX rate_expiry ON rate(bucket);
CREATE INDEX audit_expiry ON audit(stamp);
