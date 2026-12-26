\set ON_ERROR_STOP on
DO $$ BEGIN
 IF NOT EXISTS(SELECT 1 FROM grow_private.dashboard_sessions WHERE subject_id='legacy' AND revoked_at IS NOT NULL AND account_subject IS NULL)
 THEN RAISE EXCEPTION 'pre-R03 session was not durably retired'; END IF;
 BEGIN
  UPDATE grow_private.dashboard_sessions SET revoked_at=NULL WHERE subject_id='legacy';
  RAISE EXCEPTION 'legacy session was revived';
 EXCEPTION WHEN check_violation THEN NULL;
 END;
 BEGIN
  INSERT INTO grow_private.dashboard_sessions(tenant_id,session_id,subject_id,token_hash,issued_at,expires_at,identity_fingerprint)
  VALUES('ffffffff-1111-4111-8111-111111111111','ffffffff-3333-4333-8333-333333333333','legacy',decode(repeat('de',32),'hex'),now(),now()+interval '1 hour',decode(repeat('ab',32),'hex'));
  RAISE EXCEPTION 'unbound new session accepted';
 EXCEPTION WHEN check_violation THEN NULL;
 END;
 IF (SELECT count(*) FROM grow_private.schema_migrations)<>14 THEN RAISE EXCEPTION 'migration inventory mismatch'; END IF;
END $$;
SELECT 'R03 legacy session invalidation and irreversible revocation: PASS';
