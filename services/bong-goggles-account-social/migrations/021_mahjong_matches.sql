-- MJ-6: private Mahjong state, immutable seating, append-only command journal.
CREATE TABLE IF NOT EXISTS bg_account_social.mahjong_matches (
 id uuid PRIMARY KEY,
 room_id uuid NOT NULL UNIQUE REFERENCES bg_account_social.classic_rooms(id),
 ruleset_blob text NOT NULL CHECK(ruleset_blob='d93a159a74e08ced2f2595b3838f1f449df022a3'),
 revision bigint NOT NULL CHECK(revision BETWEEN 1 AND 9007199254740991),
 phase text NOT NULL CHECK(phase IN ('playing','between-hands','complete')),
 state jsonb NOT NULL CHECK(jsonb_typeof(state)='object'),
 digest bytea NOT NULL CHECK(octet_length(digest)=32),
 claim_deadline timestamptz,
 work_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX IF NOT EXISTS mahjong_pending_work ON bg_account_social.mahjong_matches(work_at,id) WHERE work_at IS NOT NULL;
CREATE TABLE IF NOT EXISTS bg_account_social.mahjong_seats (
 match_id uuid NOT NULL REFERENCES bg_account_social.mahjong_matches(id),
 seat smallint NOT NULL CHECK(seat BETWEEN 0 AND 3),
 subject uuid REFERENCES bg_account_social.members(subject),
 difficulty text CHECK(difficulty IN ('easy','medium','hard')),
 PRIMARY KEY(match_id,seat),UNIQUE(match_id,subject),
 CHECK((subject IS NULL)<>(difficulty IS NULL))
);
CREATE INDEX IF NOT EXISTS mahjong_seat_subject ON bg_account_social.mahjong_seats(subject,match_id);
CREATE TABLE IF NOT EXISTS bg_account_social.mahjong_commands (
 match_id uuid NOT NULL REFERENCES bg_account_social.mahjong_matches(id),
 revision bigint NOT NULL CHECK(revision>=1),
 request_id uuid NOT NULL,
 actor_seat smallint CHECK(actor_seat BETWEEN 0 AND 3),
 kind text NOT NULL CHECK(kind IN ('start','human','computer','expire','next')),
 command jsonb NOT NULL,
 request_digest bytea NOT NULL CHECK(octet_length(request_digest)=32),
 before_digest bytea CHECK(octet_length(before_digest)=32),
 after_digest bytea NOT NULL CHECK(octet_length(after_digest)=32),
 accepted_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(match_id,revision), UNIQUE(match_id,request_id)
);
CREATE TABLE IF NOT EXISTS bg_account_social.mahjong_settlements (
 match_id uuid NOT NULL REFERENCES bg_account_social.mahjong_matches(id),
 hand_number integer NOT NULL CHECK(hand_number>=1),
 revision bigint NOT NULL,
 result jsonb NOT NULL,
 PRIMARY KEY(match_id,hand_number),
 FOREIGN KEY(match_id,revision) REFERENCES bg_account_social.mahjong_commands(match_id,revision)
);
