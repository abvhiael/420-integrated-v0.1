-- Disposable PostgreSQL 16 fixture. No production identities or secrets.
\set ON_ERROR_STOP on
CREATE ROLE grow_v2_test_runtime NOLOGIN NOBYPASSRLS;
GRANT USAGE ON SCHEMA grow_private TO grow_v2_test_runtime;
GRANT EXECUTE ON FUNCTION grow_private.current_tenant() TO grow_v2_test_runtime;
GRANT SELECT, INSERT ON ALL TABLES IN SCHEMA grow_private TO grow_v2_test_runtime;
REVOKE ALL ON grow_private.schema_migrations FROM grow_v2_test_runtime;
REVOKE INSERT ON grow_private.dashboard_account_bindings, grow_private.dashboard_identities, grow_private.memberships FROM grow_v2_test_runtime;
INSERT INTO grow_private.tenants(tenant_id,name,jurisdiction) VALUES
('aaaaaaaa-1111-4111-8111-111111111111','Identity A','CA-SK'),
('bbbbbbbb-2222-4222-8222-222222222222','Identity B','CA-SK');
INSERT INTO grow_private.facilities(tenant_id,facility_id,name)
VALUES('aaaaaaaa-1111-4111-8111-111111111111','aaaaaaaa-3333-4333-8333-333333333333','Test Facility');
INSERT INTO grow_private.zones(tenant_id,facility_id,zone_id,name)
VALUES('aaaaaaaa-1111-4111-8111-111111111111','aaaaaaaa-3333-4333-8333-333333333333','aaaaaaaa-4444-4444-8444-444444444444','Zone');
INSERT INTO grow_private.cultivars(tenant_id,cultivar_id,name)
VALUES('aaaaaaaa-1111-4111-8111-111111111111','aaaaaaaa-5555-4555-8555-555555555555','Test Cultivar');
INSERT INTO grow_private.plants(tenant_id,facility_id,zone_id,plant_id,label,state,cultivar_id)
VALUES('aaaaaaaa-1111-4111-8111-111111111111','aaaaaaaa-3333-4333-8333-333333333333','aaaaaaaa-4444-4444-8444-444444444444','aaaaaaaa-6666-4666-8666-666666666666','Mother','VEGETATIVE','aaaaaaaa-5555-4555-8555-555555555555');
CREATE ROLE grow_r03_account LOGIN PASSWORD 'ci-account-only' NOBYPASSRLS;
CREATE DATABASE growaccounttest;
