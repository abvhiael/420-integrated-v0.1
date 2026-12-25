-- One immutable, independently governed refund request per bound Market case/order.
-- This is not an approval or transfer; HSM-R05 finalized Pay proofs remain authoritative.
CREATE TABLE arbitration_refund_links (
 case_id TEXT PRIMARY KEY CHECK(length(case_id)=66),
 round INTEGER NOT NULL CHECK(round BETWEEN 0 AND 255),
 order_id TEXT NOT NULL UNIQUE CHECK(length(order_id)=66),
 request_id TEXT NOT NULL UNIQUE REFERENCES refund_requests(request_id),
 ruling_hash TEXT NOT NULL CHECK(length(ruling_hash)=66),
 remedy_commitment TEXT NOT NULL UNIQUE CHECK(length(remedy_commitment)=66)
);
INSERT INTO migrations(version) VALUES(8);
