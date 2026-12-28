-- TB-08: append-only room-scoped reports and participant mute preferences.
CREATE TABLE IF NOT EXISTS bg_account_social.tarabish_chat_reports (
 room_id uuid NOT NULL,
 sequence bigint NOT NULL,
 actor uuid NOT NULL REFERENCES bg_account_social.members(subject),
 reason text NOT NULL CHECK(reason IN ('table-talk','harassment','spam','privacy','other')),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(room_id,sequence,actor),
 FOREIGN KEY(room_id,sequence) REFERENCES bg_account_social.classic_room_messages(room_id,sequence) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS bg_account_social.tarabish_chat_mutes (
 room_id uuid NOT NULL REFERENCES bg_account_social.classic_rooms(id) ON DELETE CASCADE,
 actor uuid NOT NULL REFERENCES bg_account_social.members(subject),
 target uuid NOT NULL REFERENCES bg_account_social.members(subject),
 sequence bigint NOT NULL CHECK(sequence>0),
 request_id uuid NOT NULL,
 muted boolean NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK(actor<>target),
 PRIMARY KEY(room_id,actor,sequence),
 UNIQUE(room_id,actor,request_id)
);
CREATE INDEX IF NOT EXISTS tarabish_chat_mutes_latest ON bg_account_social.tarabish_chat_mutes(room_id,actor,target,sequence DESC);
-- Operator grants SELECT, INSERT only on these tables to the existing runtime role.
