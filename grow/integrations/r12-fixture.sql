\set ON_ERROR_STOP on
INSERT INTO grow_private.tenants(tenant_id,name,jurisdiction) VALUES('aaaaaaaa-1111-4111-8111-111111111111','R12 tenant','CA-SK'),('bbbbbbbb-2222-4222-8222-222222222222','R12 other','CA-SK');
INSERT INTO grow_private.facilities(tenant_id,facility_id,name) VALUES('aaaaaaaa-1111-4111-8111-111111111111','aaaaaaaa-3333-4333-8333-333333333333','Facility');
INSERT INTO grow_private.zones(tenant_id,facility_id,zone_id,name) VALUES('aaaaaaaa-1111-4111-8111-111111111111','aaaaaaaa-3333-4333-8333-333333333333','aaaaaaaa-4444-4444-8444-444444444444','Zone');
INSERT INTO grow_private.memberships(tenant_id,subject_id,role,state) VALUES('aaaaaaaa-1111-4111-8111-111111111111','operator','OWNER','ACTIVE');
