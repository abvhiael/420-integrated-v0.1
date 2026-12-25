-- R10: bound notification history and stable event reconstruction queries.
CREATE INDEX IF NOT EXISTS event_inbox_order_page ON event_inbox(chain_id,json_extract(payload,'$.fields.orderId'),block_number DESC,event_id DESC) WHERE canonical=1 AND finality='finalized';
CREATE INDEX IF NOT EXISTS event_inbox_canonical_position ON event_inbox(block_number,tx_index,log_index) WHERE canonical=1;
CREATE INDEX IF NOT EXISTS event_inbox_object_position ON event_inbox(json_extract(payload,'$.objectKey'),block_number,tx_index,log_index) WHERE canonical=1;
CREATE INDEX IF NOT EXISTS checkout_attempts_network_cart_page ON checkout_attempts(network_id,cart_id,attempt_id);
INSERT INTO migrations(version) VALUES(9);
