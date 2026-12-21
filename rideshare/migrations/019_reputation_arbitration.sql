-- R10: private authority handoffs, durable acknowledgments and canonical case bindings.
CREATE TABLE liftd.reputation_outbox (
 review_id text NOT NULL REFERENCES liftd.trip_reviews(review_id),
 source_revision integer NOT NULL CHECK(source_revision>0),
 status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','acknowledged','superseded')),
 attempts integer NOT NULL DEFAULT 0 CHECK(attempts>=0),
 next_attempt bigint NOT NULL CHECK(next_attempt>=0),
 lease_id text,
 lease_until bigint,
 receipt jsonb,
 last_canonical_revision integer NOT NULL DEFAULT 0 CHECK(last_canonical_revision>=0),
 PRIMARY KEY(review_id,source_revision),
 CHECK ((status='acknowledged')=(receipt IS NOT NULL))
);
INSERT INTO liftd.reputation_outbox(review_id,source_revision,next_attempt)
 SELECT review_id,revision,0 FROM liftd.trip_reviews WHERE revision>0 AND moderation<>'PENDING' ON CONFLICT DO NOTHING;
ALTER TABLE liftd.support_events DROP CONSTRAINT support_events_action_check;
ALTER TABLE liftd.support_events ADD CONSTRAINT support_events_action_check CHECK(action IN ('open','evidence','escalate','decide','appeal','close','arbitration_prepare','arbitration_sync'));
CREATE INDEX reputation_outbox_due ON liftd.reputation_outbox(next_attempt) WHERE status='pending';
CREATE TABLE liftd.arbitration_links (
 support_id text PRIMARY KEY REFERENCES liftd.support_cases(case_id),
 trip_id text NOT NULL REFERENCES liftd.trips(trip_id),
 binding jsonb NOT NULL,
 binding_hash text NOT NULL CHECK(binding_hash ~ '^[a-f0-9]{64}$'),
 chain_id bigint NOT NULL CHECK(chain_id>0),
 case_id text UNIQUE CHECK(case_id ~ '^0x[a-f0-9]{64}$'),
 observation jsonb,
 CHECK ((case_id IS NULL)=(observation IS NULL))
);
CREATE TABLE liftd.arbitration_observations (
 support_id text NOT NULL REFERENCES liftd.arbitration_links(support_id),
 block_number bigint NOT NULL CHECK(block_number>=0),
 block_hash text NOT NULL CHECK(block_hash ~ '^0x[a-f0-9]{64}$'),
 observation jsonb NOT NULL,
 PRIMARY KEY(support_id,block_number)
);
CREATE TRIGGER immutable_arbitration_observations BEFORE UPDATE OR DELETE ON liftd.arbitration_observations FOR EACH ROW EXECUTE FUNCTION liftd.immutable_history();
CREATE FUNCTION liftd.arbitration_binding_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' OR NEW.support_id<>OLD.support_id OR NEW.trip_id<>OLD.trip_id OR NEW.binding<>OLD.binding OR NEW.binding_hash<>OLD.binding_hash OR NEW.chain_id<>OLD.chain_id OR (OLD.case_id IS NOT NULL AND NEW.case_id IS DISTINCT FROM OLD.case_id) THEN
 RAISE EXCEPTION 'immutable arbitration binding' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER arbitration_binding_guard BEFORE UPDATE OR DELETE ON liftd.arbitration_links FOR EACH ROW EXECUTE FUNCTION liftd.arbitration_binding_guard();
REVOKE ALL ON liftd.reputation_outbox,liftd.arbitration_links,liftd.arbitration_observations FROM PUBLIC;
REVOKE ALL ON FUNCTION liftd.arbitration_binding_guard() FROM PUBLIC;
