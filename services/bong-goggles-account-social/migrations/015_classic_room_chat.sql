-- BG-7.1: room-scoped durable messages, immutable under the serving role.
CREATE TABLE IF NOT EXISTS bg_account_social.classic_room_messages (
 room_id uuid NOT NULL REFERENCES bg_account_social.classic_rooms(id) ON DELETE CASCADE,
 sequence bigint NOT NULL CHECK(sequence BETWEEN 1 AND 9007199254740991),
 sender uuid NOT NULL REFERENCES bg_account_social.members(subject),
 request_id uuid NOT NULL,
 body text NOT NULL CHECK(char_length(body) BETWEEN 1 AND 500),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(room_id,sequence),
 UNIQUE(room_id,sender,request_id)
);
-- Serving role requires SELECT, INSERT only. No update/delete.
