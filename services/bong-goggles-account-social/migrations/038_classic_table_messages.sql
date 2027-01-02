-- Shared classic communications storage for independent table authorities.
-- Identical message DTO, cursor, immutable sequence and idempotency contract.
CREATE TABLE IF NOT EXISTS bg_account_social.classic_table_messages (
 room_id uuid NOT NULL REFERENCES bg_account_social.bac_tables(id),
 sequence bigint NOT NULL CHECK(sequence BETWEEN 1 AND 9007199254740991),
 sender uuid NOT NULL REFERENCES bg_account_social.members(subject),
 request_id uuid NOT NULL,
 body text NOT NULL CHECK(char_length(body) BETWEEN 1 AND 500),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(room_id,sequence), UNIQUE(room_id,sender,request_id)
);
