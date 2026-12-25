-- Immutable request IDs stay in the existing outbox. Observations are separate,
-- versioned finalized projections, not authorizations, and survive restart.
CREATE TABLE refund_reconciliations (
 request_id TEXT PRIMARY KEY REFERENCES refund_requests(request_id),
 state TEXT NOT NULL,
 block_number INTEGER NOT NULL,
 block_hash TEXT NOT NULL,
 delivered TEXT,
 authorized TEXT NOT NULL,
 escrow TEXT,
 funds_returned INTEGER NOT NULL CHECK(funds_returned IN (0,1)),
 observed_at INTEGER NOT NULL
);
CREATE INDEX refund_requests_payment ON refund_requests(payment_id,created_at);
INSERT INTO migrations(version) VALUES(7);
