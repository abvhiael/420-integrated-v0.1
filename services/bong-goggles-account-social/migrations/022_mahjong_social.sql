-- MJ-7: immutable roster-derived rematches and explicit unanimous abandonment.
CREATE TABLE IF NOT EXISTS bg_account_social.mahjong_room_avatars (
 room_id uuid NOT NULL REFERENCES bg_account_social.classic_rooms(id),
 subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 avatar smallint NOT NULL CHECK(avatar BETWEEN 1 AND 16),
 PRIMARY KEY(room_id,subject)
);
CREATE TABLE IF NOT EXISTS bg_account_social.mahjong_abandon_votes (
 match_id uuid NOT NULL REFERENCES bg_account_social.mahjong_matches(id),
 subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(match_id,subject),
 FOREIGN KEY(match_id,subject) REFERENCES bg_account_social.mahjong_seats(match_id,subject)
);
CREATE TABLE IF NOT EXISTS bg_account_social.mahjong_abandoned (
 match_id uuid PRIMARY KEY REFERENCES bg_account_social.mahjong_matches(id),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE IF NOT EXISTS bg_account_social.mahjong_rematches (
 source_match_id uuid PRIMARY KEY REFERENCES bg_account_social.mahjong_matches(id),
 room_id uuid NOT NULL UNIQUE REFERENCES bg_account_social.classic_rooms(id),
 actor uuid NOT NULL REFERENCES bg_account_social.members(subject),
 request_id uuid NOT NULL,
 UNIQUE(actor,request_id),
 FOREIGN KEY(source_match_id,actor) REFERENCES bg_account_social.mahjong_seats(match_id,subject)
);
