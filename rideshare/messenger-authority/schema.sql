-- Independently administered Messenger database; no public or LIFTd write access.
CREATE SCHEMA IF NOT EXISTS liftd_messenger;
CREATE TABLE IF NOT EXISTS liftd_messenger.messages(
 row_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 conversation_id text NOT NULL, sender_wallet text NOT NULL, command_id text NOT NULL,
 sequence bigint NOT NULL CHECK(sequence>0), envelope_hash text NOT NULL, storage_ref_hash text NOT NULL,
 envelope jsonb NOT NULL, message_id text UNIQUE, status text NOT NULL CHECK(status IN ('pending','committed')),
 UNIQUE(conversation_id,sender_wallet,command_id), UNIQUE(conversation_id,sender_wallet,sequence)
);
CREATE UNIQUE INDEX IF NOT EXISTS messenger_pending_sender ON liftd_messenger.messages(conversation_id,sender_wallet) WHERE status='pending';
CREATE INDEX IF NOT EXISTS messenger_read ON liftd_messenger.messages(conversation_id,row_id) WHERE status='committed';
REVOKE ALL ON SCHEMA liftd_messenger FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA liftd_messenger FROM PUBLIC;
