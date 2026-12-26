\set ON_ERROR_STOP on
-- Run as non-BYPASSRLS migration owner, explicitly scope each transaction.
BEGIN;
SET LOCAL grow.tenant_id='aaaaaaaa-1111-4111-8111-111111111111';
INSERT INTO grow_private.tenants(tenant_id,name,jurisdiction) VALUES
('aaaaaaaa-1111-4111-8111-111111111111','Tenant A','CA-SK');
INSERT INTO grow_private.facilities(tenant_id,facility_id,name) VALUES
('aaaaaaaa-1111-4111-8111-111111111111','aaaaaaaa-3333-4333-8333-333333333333','Facility A');
INSERT INTO grow_private.zones(tenant_id,facility_id,zone_id,name) VALUES
('aaaaaaaa-1111-4111-8111-111111111111','aaaaaaaa-3333-4333-8333-333333333333','aaaaaaaa-4444-4444-8444-444444444444','Zone A'),
('aaaaaaaa-1111-4111-8111-111111111111','aaaaaaaa-3333-4333-8333-333333333333','aaaaaaaa-4444-4444-8444-444444444445','Zone A2');
INSERT INTO grow_private.plants(tenant_id,plant_id,facility_id,zone_id,label,state) VALUES
('aaaaaaaa-1111-4111-8111-111111111111','aaaaaaaa-6666-4666-8666-666666666666','aaaaaaaa-3333-4333-8333-333333333333','aaaaaaaa-4444-4444-8444-444444444444','Plant A','HARVESTED');
INSERT INTO grow_private.inventory_lots_v2(tenant_id,lot_id,facility_id,zone_id,kind,unit,label,created_by) VALUES
('aaaaaaaa-1111-4111-8111-111111111111','aaaaaaaa-0000-4000-8000-000000000321','aaaaaaaa-3333-4333-8333-333333333333','aaaaaaaa-4444-4444-8444-444444444444','INPUT','g','Lot A','operator');
COMMIT;
BEGIN;
SET LOCAL grow.tenant_id='bbbbbbbb-2222-4222-8222-222222222222';
INSERT INTO grow_private.tenants(tenant_id,name,jurisdiction) VALUES
('bbbbbbbb-2222-4222-8222-222222222222','Tenant B','CA-SK');
INSERT INTO grow_private.facilities(tenant_id,facility_id,name) VALUES
('bbbbbbbb-2222-4222-8222-222222222222','bbbbbbbb-3333-4333-8333-333333333333','Facility B');
COMMIT;
