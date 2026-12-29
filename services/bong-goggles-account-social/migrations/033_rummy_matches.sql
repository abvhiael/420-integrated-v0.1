-- RUM-07: existing classic rooms; immutable configuration once started.
ALTER TABLE bg_account_social.classic_rooms DROP CONSTRAINT IF EXISTS classic_rooms_game_id_check;
ALTER TABLE bg_account_social.classic_rooms ADD CONSTRAINT classic_rooms_game_id_check CHECK (game_id IN ('cribbage','russian-cribbage','chess','scrabble','checkers','backgammon','dominoes','crazy-eights','euchre','yahtzee','rollin-stoned','go-fish','hearts','go','mahjong','spades','500','canasta','tarabish','45s','120s','deux-cents','hola','rook','nines','kaiser','labyrinth-cribbage','rummy'));
CREATE TABLE IF NOT EXISTS bg_account_social.rummy_config(
 room_id uuid PRIMARY KEY REFERENCES bg_account_social.classic_rooms(id),
 variant text NOT NULL CHECK(variant IN ('classic','joker')), kind text NOT NULL,
 target integer NOT NULL CHECK((kind='hands' AND target IN (1,3,5,10)) OR (kind='points' AND target IN (100,250,500)))
);
CREATE TABLE IF NOT EXISTS bg_account_social.rummy_ready(
 room_id uuid NOT NULL REFERENCES bg_account_social.classic_rooms(id),
 subject uuid NOT NULL REFERENCES bg_account_social.members(subject), revision bigint NOT NULL CHECK(revision>=1),
 ready boolean NOT NULL, avatar text NOT NULL CHECK(avatar ~ '^avatar-(0[1-9]|1[0-9]|2[0-5])$'), PRIMARY KEY(room_id,subject)
);
CREATE TABLE IF NOT EXISTS bg_account_social.rummy_matches(
 id uuid PRIMARY KEY, room_id uuid NOT NULL UNIQUE REFERENCES bg_account_social.classic_rooms(id),
 revision bigint NOT NULL CHECK(revision BETWEEN 1 AND 100000), status text NOT NULL CHECK(status IN ('active','hand_complete','complete','abandoned')),
 state jsonb NOT NULL CHECK(jsonb_typeof(state)='object' AND octet_length(state::text)<=33554432),
 digest bytea NOT NULL CHECK(octet_length(digest)=32),
 work_at timestamptz, updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX IF NOT EXISTS rummy_due ON bg_account_social.rummy_matches(work_at,id) WHERE work_at IS NOT NULL;
CREATE TABLE IF NOT EXISTS bg_account_social.rummy_seats(
 match_id uuid NOT NULL REFERENCES bg_account_social.rummy_matches(id), seat smallint NOT NULL CHECK(seat BETWEEN 0 AND 3),
 subject uuid REFERENCES bg_account_social.members(subject), difficulty text CHECK(difficulty IN ('easy','medium','hard')),
 avatar text NOT NULL CHECK(avatar ~ '^avatar-(0[1-9]|1[0-9]|2[0-5])$'),
 PRIMARY KEY(match_id,seat), UNIQUE(match_id,subject), CHECK((subject IS NULL)<>(difficulty IS NULL))
);
CREATE INDEX IF NOT EXISTS rummy_subject ON bg_account_social.rummy_seats(subject,match_id);
CREATE TABLE IF NOT EXISTS bg_account_social.rummy_events(
 match_id uuid NOT NULL REFERENCES bg_account_social.rummy_matches(id), revision bigint NOT NULL CHECK(revision>=1),
 record jsonb NOT NULL, before_digest bytea, after_digest bytea NOT NULL CHECK(octet_length(after_digest)=32),
 PRIMARY KEY(match_id,revision)
);
CREATE TABLE IF NOT EXISTS bg_account_social.rummy_requests(
 match_id uuid NOT NULL REFERENCES bg_account_social.rummy_matches(id), subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 request_id uuid NOT NULL, fingerprint bytea NOT NULL CHECK(octet_length(fingerprint)=32), revision bigint NOT NULL,
 PRIMARY KEY(match_id,subject,request_id), FOREIGN KEY(match_id,revision) REFERENCES bg_account_social.rummy_events(match_id,revision)
);
CREATE TABLE IF NOT EXISTS bg_account_social.rummy_hands(
 match_id uuid NOT NULL REFERENCES bg_account_social.rummy_matches(id), hand_number integer NOT NULL CHECK(hand_number BETWEEN 1 AND 100),
 revision bigint NOT NULL, result jsonb NOT NULL, PRIMARY KEY(match_id,hand_number),
 FOREIGN KEY(match_id,revision) REFERENCES bg_account_social.rummy_events(match_id,revision)
);
CREATE TABLE IF NOT EXISTS bg_account_social.rummy_results(
 match_id uuid PRIMARY KEY REFERENCES bg_account_social.rummy_matches(id), revision bigint NOT NULL,
 status text NOT NULL CHECK(status IN ('complete','abandoned')), result jsonb NOT NULL, completed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY(match_id,revision) REFERENCES bg_account_social.rummy_events(match_id,revision)
);
CREATE TABLE IF NOT EXISTS bg_account_social.rummy_statistics(
 match_id uuid NOT NULL REFERENCES bg_account_social.rummy_results(match_id), subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 result text NOT NULL CHECK(result IN ('win','loss','tie','abandoned')), points integer NOT NULL CHECK(points>=0), hands integer NOT NULL CHECK(hands BETWEEN 0 AND 100),
 PRIMARY KEY(match_id,subject)
);
