CREATE SCHEMA puffbuddies;
REVOKE ALL ON SCHEMA puffbuddies FROM PUBLIC;
SET LOCAL search_path TO puffbuddies, pg_catalog;
CREATE TABLE schema_migrations(version integer PRIMARY KEY CHECK(version>0), digest text NOT NULL CHECK(length(digest)=64));
CREATE TABLE recovery_head(singleton integer PRIMARY KEY CHECK(singleton=1), identity text NOT NULL, revision bigint NOT NULL CHECK(revision>=0), token text NOT NULL);
CREATE TABLE records(tab text NOT NULL, key text NOT NULL CHECK(length(key) BETWEEN 1 AND 512), version bigint NOT NULL CHECK(version>0),
 value text NOT NULL CHECK(length(value)<=65536 AND jsonb_typeof(value::jsonb)='object'), PRIMARY KEY(tab,key)) PARTITION BY LIST(tab);
CREATE TABLE record_profile PARTITION OF records FOR VALUES IN ('profile');
CREATE TABLE record_eligibility_projection PARTITION OF records FOR VALUES IN ('eligibility_projection');
CREATE TABLE record_preferences PARTITION OF records FOR VALUES IN ('preferences');
CREATE TABLE record_visibility PARTITION OF records FOR VALUES IN ('visibility');
CREATE TABLE record_verification PARTITION OF records FOR VALUES IN ('verification');
CREATE TABLE record_entitlement PARTITION OF records FOR VALUES IN ('entitlement');
CREATE TABLE record_relationship PARTITION OF records FOR VALUES IN ('relationship');
CREATE TABLE record_safety PARTITION OF records FOR VALUES IN ('safety');
CREATE TABLE record_lifecycle PARTITION OF records FOR VALUES IN ('lifecycle');
CREATE TABLE record_location PARTITION OF records FOR VALUES IN ('location');
CREATE TABLE record_cannabis PARTITION OF records FOR VALUES IN ('cannabis');
CREATE TABLE record_matching_input PARTITION OF records FOR VALUES IN ('matching_input');
CREATE TABLE subjects(subject text PRIMARY KEY CHECK(length(subject)=64), profile text UNIQUE NOT NULL,
 generation bigint NOT NULL CHECK(generation>0), upstream_generation bigint NOT NULL CHECK(upstream_generation>=0),
 reason text NOT NULL CHECK(length(reason) BETWEEN 1 AND 64), deleted integer NOT NULL DEFAULT 0 CHECK(deleted IN (0,1)));
CREATE TABLE replay(session text NOT NULL,key text NOT NULL,fingerprint text NOT NULL,expires bigint NOT NULL,PRIMARY KEY(session,key));
CREATE TABLE rate(session text NOT NULL,route text NOT NULL,bucket bigint NOT NULL,count bigint NOT NULL CHECK(count>0),PRIMARY KEY(session,route,bucket));
CREATE TABLE audit(request text PRIMARY KEY,route text NOT NULL,status integer NOT NULL CHECK(status BETWEEN 100 AND 599),stamp bigint NOT NULL);
CREATE TABLE private_media(ref text PRIMARY KEY,profile text NOT NULL REFERENCES subjects(profile),mime text NOT NULL CHECK(mime='image/jpeg'),
 data bytea NOT NULL CHECK(octet_length(data) BETWEEN 1 AND 5242880));
CREATE TABLE private_evidence(ref text PRIMARY KEY,profile text NOT NULL REFERENCES subjects(profile),data text NOT NULL CHECK(length(data)<=600));
CREATE TABLE settings(key text PRIMARY KEY,value text NOT NULL);
