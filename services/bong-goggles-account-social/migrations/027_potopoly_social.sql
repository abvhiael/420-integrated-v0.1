-- PT-12: immutable server-derived game facts, completed results and moderated social channels.
CREATE TABLE IF NOT EXISTS bg_account_social.potopoly_social_facts (
 room_id uuid NOT NULL, revision bigint NOT NULL, match_id uuid NOT NULL,
 subject uuid NOT NULL REFERENCES bg_account_social.members(subject), seat integer NOT NULL CHECK(seat BETWEEN 0 AND 7),
 purchases integer NOT NULL CHECK(purchases>=0), grow_rooms integer NOT NULL CHECK(grow_rooms>=0),
 complexes integer NOT NULL CHECK(complexes>=0), networks boolean NOT NULL, utilities boolean NOT NULL,
 jackpots integer NOT NULL CHECK(jackpots>=0), jackpot_cash bigint NOT NULL CHECK(jackpot_cash>=0),
 fees bigint NOT NULL CHECK(fees>=0), trades integer NOT NULL CHECK(trades>=0),
 trade_given bigint NOT NULL CHECK(trade_given>=0), trade_received bigint NOT NULL CHECK(trade_received>=0),
 low_cash boolean NOT NULL, eliminations integer NOT NULL CHECK(eliminations>=0),
 PRIMARY KEY(room_id,revision,seat),
 FOREIGN KEY(room_id,revision) REFERENCES bg_account_social.potopoly_events(room_id,revision)
);
CREATE INDEX IF NOT EXISTS potopoly_facts_subject ON bg_account_social.potopoly_social_facts(subject,match_id);
CREATE TABLE IF NOT EXISTS bg_account_social.potopoly_results (
 match_id uuid NOT NULL, subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 room_id uuid NOT NULL, revision bigint NOT NULL, seat integer NOT NULL CHECK(seat BETWEEN 0 AND 7),
 mode text NOT NULL CHECK(mode IN ('Classic','Quick Hit')), visibility text NOT NULL CHECK(visibility IN ('public','private')),
 seats integer NOT NULL CHECK(seats BETWEEN 2 AND 8), humans integer NOT NULL CHECK(humans BETWEEN 1 AND seats),
 won boolean NOT NULL, cash bigint NOT NULL CHECK(cash>=0), worth bigint NOT NULL,
 reason text NOT NULL CHECK(reason IN ('last-solvent','round-limit')), hard_seven boolean NOT NULL,
 comeback boolean NOT NULL, corporate boolean NOT NULL, pacifist boolean NOT NULL,
 completed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(match_id,subject), UNIQUE(match_id,seat),
 FOREIGN KEY(room_id,revision) REFERENCES bg_account_social.potopoly_events(room_id,revision)
);
CREATE INDEX IF NOT EXISTS potopoly_results_subject ON bg_account_social.potopoly_results(subject,completed_at DESC,match_id);
CREATE TABLE IF NOT EXISTS bg_account_social.potopoly_chat (
 room_id uuid NOT NULL REFERENCES bg_account_social.potopoly_rooms(id), sequence bigint NOT NULL CHECK(sequence>0),
 sender uuid NOT NULL REFERENCES bg_account_social.members(subject), target uuid REFERENCES bg_account_social.members(subject),
 match_id uuid, request_id uuid NOT NULL, body text NOT NULL CHECK(char_length(body) BETWEEN 1 AND 500),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK((target IS NULL AND match_id IS NULL) OR (target IS NOT NULL AND target<>sender AND match_id IS NOT NULL)),
 PRIMARY KEY(room_id,sequence), UNIQUE(room_id,sender,request_id)
);
CREATE TABLE IF NOT EXISTS bg_account_social.potopoly_chat_reports (
 room_id uuid NOT NULL, sequence bigint NOT NULL, actor uuid NOT NULL REFERENCES bg_account_social.members(subject),
 reason text NOT NULL CHECK(reason IN ('spam','harassment','privacy','other')), created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(room_id,sequence,actor), FOREIGN KEY(room_id,sequence) REFERENCES bg_account_social.potopoly_chat(room_id,sequence)
);
CREATE TABLE IF NOT EXISTS bg_account_social.potopoly_chat_hidden (
 room_id uuid NOT NULL, sequence bigint NOT NULL, actor uuid NOT NULL REFERENCES bg_account_social.members(subject),
 global_hide boolean NOT NULL, created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(room_id,sequence,actor), FOREIGN KEY(room_id,sequence) REFERENCES bg_account_social.potopoly_chat(room_id,sequence)
);
CREATE TABLE IF NOT EXISTS bg_account_social.potopoly_rank_consent (
 subject uuid PRIMARY KEY REFERENCES bg_account_social.members(subject), enabled boolean NOT NULL
);
CREATE TABLE IF NOT EXISTS bg_account_social.potopoly_shares (
 match_id uuid NOT NULL, subject uuid NOT NULL, post_id uuid NOT NULL UNIQUE REFERENCES bg_account_social.posts(id),
 PRIMARY KEY(match_id,subject), FOREIGN KEY(match_id,subject) REFERENCES bg_account_social.potopoly_results(match_id,subject)
);
