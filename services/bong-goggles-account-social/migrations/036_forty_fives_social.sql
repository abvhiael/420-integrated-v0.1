-- FF-09: immutable facts from verified completed authority only.
CREATE TABLE IF NOT EXISTS bg_account_social.ff_player_results(
 match_id uuid NOT NULL REFERENCES bg_account_social.ff_results(match_id),
 subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 seat smallint NOT NULL CHECK(seat BETWEEN 0 AND 9),
 outcome text NOT NULL CHECK(outcome IN ('win','loss','tie','abandoned','substituted')),
 seats smallint NOT NULL CHECK(seats IN (2,3,4,5,6,8,10)),
 partnership boolean NOT NULL, hands integer NOT NULL CHECK(hands>=0),
 tricks integer NOT NULL CHECK(tricks>=0), sweep boolean NOT NULL,
 heart_bonus boolean NOT NULL, robbery boolean NOT NULL, renege boolean NOT NULL,
 comeback boolean NOT NULL, PRIMARY KEY(match_id,subject),
 FOREIGN KEY(match_id,seat) REFERENCES bg_account_social.ff_seats(match_id,seat)
);
CREATE INDEX IF NOT EXISTS ff_player_results_subject ON bg_account_social.ff_player_results(subject,match_id);
CREATE TABLE IF NOT EXISTS bg_account_social.ff_rematch_votes(
 match_id uuid NOT NULL REFERENCES bg_account_social.ff_results(match_id),
 subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 vote boolean NOT NULL, PRIMARY KEY(match_id,subject)
);
CREATE TABLE IF NOT EXISTS bg_account_social.ff_rematches(
 match_id uuid PRIMARY KEY REFERENCES bg_account_social.ff_results(match_id),
 room_id uuid NOT NULL UNIQUE REFERENCES bg_account_social.classic_rooms(id)
);
CREATE TABLE IF NOT EXISTS bg_account_social.ff_appearance(
 subject uuid PRIMARY KEY REFERENCES bg_account_social.members(subject),
 avatar smallint NOT NULL CHECK(avatar BETWEEN 0 AND 19),
 frame smallint NOT NULL CHECK(frame BETWEEN 0 AND 9)
);
