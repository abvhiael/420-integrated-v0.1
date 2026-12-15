-- Install on the approved Identity database only. Each reader gets its own view.
BEGIN;
CREATE SCHEMA IF NOT EXISTS bnb_directory;
REVOKE ALL ON SCHEMA bnb_directory FROM PUBLIC;
-- Only the owning delivery service may maintain its verified subscription records.
-- Re-enrollment or an account revision change invalidates old consent.
CREATE TABLE IF NOT EXISTS bnb_directory.subscription (
 subject_id text NOT NULL,service text NOT NULL CHECK(service IN ('420Mail','420Notifications')),
 account_revision bigint NOT NULL,destination text NOT NULL,consent boolean NOT NULL DEFAULT false,
 verified_at timestamptz NOT NULL,expires_at timestamptz NOT NULL,revoked_at timestamptz,
 PRIMARY KEY(subject_id,service),CHECK(expires_at>verified_at)
);
CREATE OR REPLACE VIEW bnb_directory.mail WITH(security_barrier=true) AS
 SELECT s.subject_id,s.destination,s.consent,s.expires_at
 FROM bnb_directory.subscription s JOIN account420.app_subjects p ON p.subject_id::text=s.subject_id
 JOIN account420.accounts a ON a.id=p.account_id

 WHERE p.app_id='420bnb' AND a.status='active' AND a.revision=s.account_revision
 AND s.service='420Mail' AND s.revoked_at IS NULL AND s.verified_at<=now() AND s.expires_at>now()

 AND EXISTS (SELECT 1 FROM account420.app_subjects m WHERE m.account_id=a.id AND m.app_id='420mail' AND m.subject_id::text=s.destination);
CREATE OR REPLACE VIEW bnb_directory.push WITH(security_barrier=true) AS
 SELECT s.subject_id,s.destination,s.consent,s.expires_at
 FROM bnb_directory.subscription s JOIN account420.app_subjects p ON p.subject_id::text=s.subject_id
 JOIN account420.accounts a ON a.id=p.account_id
 WHERE p.app_id='420bnb' AND a.status='active' AND a.revision=s.account_revision
 AND s.service='420Notifications' AND s.revoked_at IS NULL AND s.verified_at<=now() AND s.expires_at>now();
REVOKE ALL ON ALL TABLES IN SCHEMA bnb_directory FROM PUBLIC;
COMMIT;
