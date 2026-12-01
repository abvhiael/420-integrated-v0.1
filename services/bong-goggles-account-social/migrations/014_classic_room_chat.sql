-- Room-only messages; append-only runtime grants, no client-supplied author.
CREATE TABLE IF NOT EXISTS bg_account_social.classic_room_chat (
 room_id uuid NOT NULL REFERENCES bg_account_social.classic_rooms(id),
 author uuid NOT NULL REFERENCES bg_account_social.members(subject),
 request_id uuid NOT NULL,
 body text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 280),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(room_id,author,request_id)
);
CREATE INDEX IF NOT EXISTS bg_classic_chat_room_time ON bg_account_social.classic_room_chat(room_id,created_at DESC,request_id);
-- Operator: GRANT SELECT,INSERT ON bg_account_social.classic_room_chat TO the existing serving role.
