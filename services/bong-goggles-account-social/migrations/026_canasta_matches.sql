-- SP-6: server-only snapshots, immutable participants, idempotent event journal.
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_matches(
 id uuid PRIMARY KEY, room_id uuid NOT NULL UNIQUE REFERENCES bg_account_social.classic_rooms(id),
 revision bigint NOT NULL CHECK(revision BETWEEN 1 AND 12001),
 phase text NOT NULL CHECK(phase IN ('draw','meld','permission','hand','match')),
 state jsonb NOT NULL CHECK(jsonb_typeof(state)='object' AND octet_length(state::text)<=8388608),
 digest bytea NOT NULL CHECK(octet_length(digest)=32),
 work_at timestamptz, updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX IF NOT EXISTS canasta_work ON bg_account_social.canasta_matches(work_at,id) WHERE work_at IS NOT NULL;
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_seats(
 match_id uuid NOT NULL REFERENCES bg_account_social.canasta_matches(id),
 seat smallint NOT NULL CHECK(seat BETWEEN 0 AND 3),
 subject uuid REFERENCES bg_account_social.members(subject),
 difficulty text CHECK(difficulty IN ('easy','medium','hard')),
 avatar text NOT NULL CHECK(avatar ~ '^avatar-(0[1-9]|1[0-2])\\.png UNIQUE(match_id,subject),
 CHECK((subject IS NULL)<>(difficulty IS NULL))
);
CREATE INDEX IF NOT EXISTS canasta_seat_subject ON bg_account_social.canasta_seats(subject,match_id);
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_events(
 match_id uuid NOT NULL REFERENCES bg_account_social.canasta_matches(id),
 revision bigint NOT NULL CHECK(revision>=1), request_id uuid NOT NULL,
 actor_seat smallint NOT NULL CHECK(actor_seat BETWEEN 0 AND 3),
 kind text NOT NULL CHECK(kind IN ('start','human','computer','timeout')),
 command jsonb NOT NULL, request_digest bytea NOT NULL CHECK(octet_length(request_digest)=32),
 before_digest bytea CHECK(before_digest IS NULL OR octet_length(before_digest)=32),
 after_digest bytea NOT NULL CHECK(octet_length(after_digest)=32),
 accepted_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(match_id,revision), UNIQUE(match_id,request_id)
);
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_hands(
 match_id uuid NOT NULL, hand_number integer NOT NULL CHECK(hand_number BETWEEN 1 AND 200),
 revision bigint NOT NULL, result jsonb NOT NULL,
 PRIMARY KEY(match_id,hand_number), FOREIGN KEY(match_id,revision) REFERENCES bg_account_social.canasta_events(match_id,revision)
);
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_results(
 match_id uuid PRIMARY KEY, revision bigint NOT NULL,
 result jsonb NOT NULL, FOREIGN KEY(match_id,revision) REFERENCES bg_account_social.canasta_events(match_id,revision)
);

-- Human consent is bound to a specific room revision; roster changes invalidate it.
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_ready(
 room_id uuid NOT NULL REFERENCES bg_account_social.classic_rooms(id), subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 revision bigint NOT NULL CHECK(revision>=1), ready boolean NOT NULL, avatar text NOT NULL CHECK(avatar ~ '^avatar-(0[1-9]|1[0-2])\\.png
 PRIMARY KEY(room_id,subject)
);
),
 PRIMARY KEY(match_id,seat), UNIQUE(match_id,subject),
 CHECK((subject IS NULL)<>(difficulty IS NULL))
);
CREATE INDEX IF NOT EXISTS canasta_seat_subject ON bg_account_social.canasta_seats(subject,match_id);
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_events(
 match_id uuid NOT NULL REFERENCES bg_account_social.canasta_matches(id),
 revision bigint NOT NULL CHECK(revision>=1), request_id uuid NOT NULL,
 actor_seat smallint NOT NULL CHECK(actor_seat BETWEEN 0 AND 3),
 kind text NOT NULL CHECK(kind IN ('start','human','computer')),
 command jsonb NOT NULL, request_digest bytea NOT NULL CHECK(octet_length(request_digest)=32),
 before_digest bytea CHECK(before_digest IS NULL OR octet_length(before_digest)=32),
 after_digest bytea NOT NULL CHECK(octet_length(after_digest)=32),
 accepted_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(match_id,revision), UNIQUE(match_id,request_id)
);
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_hands(
 match_id uuid NOT NULL, hand_number integer NOT NULL CHECK(hand_number BETWEEN 1 AND 200),
 revision bigint NOT NULL, result jsonb NOT NULL,
 PRIMARY KEY(match_id,hand_number), FOREIGN KEY(match_id,revision) REFERENCES bg_account_social.canasta_events(match_id,revision)
);
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_results(
 match_id uuid PRIMARY KEY, revision bigint NOT NULL, winner_team smallint NOT NULL CHECK(winner_team IN(0,1)),
 result jsonb NOT NULL, FOREIGN KEY(match_id,revision) REFERENCES bg_account_social.canasta_events(match_id,revision)
);

-- Human consent is bound to a specific room revision; roster changes invalidate it.
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_ready(
 room_id uuid NOT NULL REFERENCES bg_account_social.classic_rooms(id), subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 revision bigint NOT NULL CHECK(revision>=1), ready boolean NOT NULL,
 PRIMARY KEY(room_id,subject)
);
),
 PRIMARY KEY(room_id,subject)
);
),
 PRIMARY KEY(match_id,seat), UNIQUE(match_id,subject),
 CHECK((subject IS NULL)<>(difficulty IS NULL))
);
CREATE INDEX IF NOT EXISTS canasta_seat_subject ON bg_account_social.canasta_seats(subject,match_id);
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_events(
 match_id uuid NOT NULL REFERENCES bg_account_social.canasta_matches(id),
 revision bigint NOT NULL CHECK(revision>=1), request_id uuid NOT NULL,
 actor_seat smallint NOT NULL CHECK(actor_seat BETWEEN 0 AND 3),
 kind text NOT NULL CHECK(kind IN ('start','human','computer')),
 command jsonb NOT NULL, request_digest bytea NOT NULL CHECK(octet_length(request_digest)=32),
 before_digest bytea CHECK(before_digest IS NULL OR octet_length(before_digest)=32),
 after_digest bytea NOT NULL CHECK(octet_length(after_digest)=32),
 accepted_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(match_id,revision), UNIQUE(match_id,request_id)
);
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_hands(
 match_id uuid NOT NULL, hand_number integer NOT NULL CHECK(hand_number BETWEEN 1 AND 200),
 revision bigint NOT NULL, result jsonb NOT NULL,
 PRIMARY KEY(match_id,hand_number), FOREIGN KEY(match_id,revision) REFERENCES bg_account_social.canasta_events(match_id,revision)
);
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_results(
 match_id uuid PRIMARY KEY, revision bigint NOT NULL, winner_team smallint NOT NULL CHECK(winner_team IN(0,1)),
 result jsonb NOT NULL, FOREIGN KEY(match_id,revision) REFERENCES bg_account_social.canasta_events(match_id,revision)
);

-- Human consent is bound to a specific room revision; roster changes invalidate it.
CREATE TABLE IF NOT EXISTS bg_account_social.canasta_ready(
 room_id uuid NOT NULL REFERENCES bg_account_social.classic_rooms(id), subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 revision bigint NOT NULL CHECK(revision>=1), ready boolean NOT NULL,
 PRIMARY KEY(room_id,subject)
);
