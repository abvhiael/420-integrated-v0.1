-- FF-08: private authoritative match storage; generic lobby limits stay unchanged for other games.
ALTER TABLE bg_account_social.classic_rooms DROP CONSTRAINT IF EXISTS classic_rooms_seat_count_check;
ALTER TABLE bg_account_social.classic_rooms ADD CONSTRAINT classic_rooms_seat_count_check CHECK (
 (game_id='45s' AND seat_count IN (2,3,4,5,6,8,10)) OR (game_id<>'45s' AND seat_count BETWEEN 2 AND 4));
ALTER TABLE bg_account_social.classic_room_seats DROP CONSTRAINT IF EXISTS classic_room_seats_seat_index_check;
ALTER TABLE bg_account_social.classic_room_seats ADD CONSTRAINT classic_room_seats_seat_index_check CHECK(seat_index BETWEEN 0 AND 9);
ALTER TABLE bg_account_social.classic_room_seats DROP CONSTRAINT IF EXISTS classic_room_seats_team_check;
ALTER TABLE bg_account_social.classic_room_seats ADD CONSTRAINT classic_room_seats_team_check CHECK(team BETWEEN 0 AND 9);
CREATE TABLE IF NOT EXISTS bg_account_social.ff_config(
 room_id uuid PRIMARY KEY REFERENCES bg_account_social.classic_rooms(id),
 rules jsonb NOT NULL CHECK(jsonb_typeof(rules)='object' AND octet_length(rules::text)<=4096),
 turn_seconds integer NOT NULL CHECK(turn_seconds IN (0,15,30,60,120,300))
);
CREATE TABLE IF NOT EXISTS bg_account_social.ff_ready(
 room_id uuid NOT NULL REFERENCES bg_account_social.classic_rooms(id),
 subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 revision bigint NOT NULL CHECK(revision>=1), ready boolean NOT NULL,
 PRIMARY KEY(room_id,subject)
);
CREATE TABLE IF NOT EXISTS bg_account_social.ff_matches(
 id uuid PRIMARY KEY, room_id uuid NOT NULL UNIQUE REFERENCES bg_account_social.classic_rooms(id),
 revision bigint NOT NULL CHECK(revision BETWEEN 1 AND 100000),
 status text NOT NULL CHECK(status IN ('active','complete','abandoned')),
 state jsonb NOT NULL CHECK(jsonb_typeof(state)='object' AND octet_length(state::text)<=33554432),
 digest bytea NOT NULL CHECK(octet_length(digest)=32), work_at timestamptz,
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX IF NOT EXISTS ff_due ON bg_account_social.ff_matches(work_at,id) WHERE work_at IS NOT NULL;
CREATE TABLE IF NOT EXISTS bg_account_social.ff_seats(
 match_id uuid NOT NULL REFERENCES bg_account_social.ff_matches(id),
 seat smallint NOT NULL CHECK(seat BETWEEN 0 AND 9),
 subject uuid REFERENCES bg_account_social.members(subject),
 difficulty text CHECK(difficulty IN ('easy','medium','hard')),
 team smallint NOT NULL CHECK(team BETWEEN 0 AND 9),
 PRIMARY KEY(match_id,seat), UNIQUE(match_id,subject), CHECK((subject IS NULL)<>(difficulty IS NULL))
);
CREATE TABLE IF NOT EXISTS bg_account_social.ff_events(
 match_id uuid NOT NULL REFERENCES bg_account_social.ff_matches(id),
 revision bigint NOT NULL CHECK(revision>=1), kind text NOT NULL,
 record jsonb NOT NULL, before_digest bytea, after_digest bytea NOT NULL CHECK(octet_length(after_digest)=32),
 PRIMARY KEY(match_id,revision)
);
CREATE TABLE IF NOT EXISTS bg_account_social.ff_requests(
 match_id uuid NOT NULL REFERENCES bg_account_social.ff_matches(id),
 subject uuid NOT NULL REFERENCES bg_account_social.members(subject), request_id uuid NOT NULL,
 fingerprint bytea NOT NULL CHECK(octet_length(fingerprint)=32), revision bigint NOT NULL,
 PRIMARY KEY(match_id,subject,request_id), FOREIGN KEY(match_id,revision) REFERENCES bg_account_social.ff_events(match_id,revision)
);
CREATE TABLE IF NOT EXISTS bg_account_social.ff_results(
 match_id uuid PRIMARY KEY REFERENCES bg_account_social.ff_matches(id),
 revision bigint NOT NULL, status text NOT NULL CHECK(status IN ('complete','abandoned')),
 result jsonb NOT NULL, completed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY(match_id,revision) REFERENCES bg_account_social.ff_events(match_id,revision)
);

-- Maintain the original per-room seat bounds despite widening the shared
-- physical seat index for Forty-Fives. All other games retain 0..3.
CREATE OR REPLACE FUNCTION bg_account_social.ff_guard_classic_seat() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE n integer; game text;
BEGIN
 SELECT seat_count,game_id INTO n,game FROM bg_account_social.classic_rooms WHERE id=NEW.room_id;
 IF NOT FOUND OR NEW.seat_index>=n OR (game<>'45s' AND (NEW.seat_index>3 OR NEW.team>3)) THEN
  RAISE EXCEPTION 'classic seat outside room bounds' USING ERRCODE='23514';
 END IF;
 IF game='45s' AND NEW.team<>(CASE WHEN n>=4 AND n%2=0 THEN NEW.seat_index%2 ELSE NEW.seat_index END) THEN
  RAISE EXCEPTION 'invalid Forty-Fives partnership' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END;
$$;
DROP TRIGGER IF EXISTS ff_classic_seat_bounds ON bg_account_social.classic_room_seats;
CREATE TRIGGER ff_classic_seat_bounds BEFORE INSERT OR UPDATE OF room_id,seat_index,team ON bg_account_social.classic_room_seats
FOR EACH ROW EXECUTE FUNCTION bg_account_social.ff_guard_classic_seat();
