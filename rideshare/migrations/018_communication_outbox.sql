-- Private durable trip-status delivery. Never persist text, credentials or a destination.
CREATE TABLE liftd.communication_outbox(
 delivery_key text PRIMARY KEY CHECK(delivery_key ~ '^[a-f0-9]{64}$'),
 trip_id text NOT NULL REFERENCES liftd.trips(trip_id),
 trip_revision bigint NOT NULL CHECK(trip_revision>=0),
 recipient text NOT NULL,
 account_id text NOT NULL,
 consent_revision bigint NOT NULL CHECK(consent_revision>=1),
 channel text NOT NULL CHECK(channel IN ('email','sms')),
 state text NOT NULL CHECK(state IN ('REQUESTED','ASSIGNED','ARRIVED','IN_PROGRESS','COMPLETED','CANCELLED')),
 status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','delivered','suppressed','failed')),
 attempts integer NOT NULL DEFAULT 0 CHECK(attempts>=0),
 next_attempt bigint NOT NULL,
 lease_id text,
 lease_until bigint,
 receipt_id text,
 UNIQUE(trip_id,trip_revision,recipient)
);
CREATE INDEX communication_outbox_due ON liftd.communication_outbox(next_attempt) WHERE status='pending';
REVOKE ALL ON liftd.communication_outbox FROM PUBLIC;
