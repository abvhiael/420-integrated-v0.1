-- CA-06: immutable link from a verified completed match to its fresh consent room.
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_rematches(
 source_match_id uuid PRIMARY KEY REFERENCES bg_account_social.canasta_results(match_id),
 room_id uuid NOT NULL UNIQUE REFERENCES bg_account_social.classic_rooms(id),
 actor uuid NOT NULL REFERENCES bg_account_social.members(subject),
 request_id uuid NOT NULL,
 UNIQUE(actor,request_id)
);
