\set ON_ERROR_STOP on
INSERT INTO grow_private.tenants(tenant_id,name,jurisdiction)
VALUES('ffffffff-1111-4111-8111-111111111111','Pre-R03 synthetic tenant','CA-SK');
INSERT INTO grow_private.memberships(tenant_id,subject_id,role,state)
VALUES('ffffffff-1111-4111-8111-111111111111','legacy','OWNER','ACTIVE');
INSERT INTO grow_private.dashboard_identities(tenant_id,subject_id,cert_fingerprint)
VALUES('ffffffff-1111-4111-8111-111111111111','legacy',decode(repeat('ab',32),'hex'));
INSERT INTO grow_private.dashboard_sessions(tenant_id,session_id,subject_id,token_hash,issued_at,expires_at,identity_fingerprint)
VALUES('ffffffff-1111-4111-8111-111111111111','ffffffff-2222-4222-8222-222222222222','legacy',decode(repeat('cd',32),'hex'),now(),now()+interval '1 hour',decode(repeat('ab',32),'hex'));
