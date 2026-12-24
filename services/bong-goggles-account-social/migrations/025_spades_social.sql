-- SP-7: immutable social events and explicit consent, never client-authored results.
CREATE TABLE IF NOT EXISTS bg_account_social.spades_chat(
 room_id uuid NOT NULL REFERENCES bg_account_social.classic_rooms(id),
 sequence bigint NOT NULL CHECK(sequence>0), sender uuid NOT NULL REFERENCES bg_account_social.members(subject),
 request_id uuid NOT NULL, body text NOT NULL CHECK(char_length(body) BETWEEN 1 AND 500),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(room_id,sequence), UNIQUE(room_id,sender,request_id)
);
CREATE TABLE IF NOT EXISTS bg_account_social.spades_reactions(
 room_id uuid NOT NULL, sequence bigint NOT NULL, actor uuid NOT NULL REFERENCES bg_account_social.members(subject),
 emoji text NOT NULL CHECK(emoji IN ('👍','❤️','😂','👏','♠️')),
 PRIMARY KEY(room_id,sequence,actor,emoji), FOREIGN KEY(room_id,sequence) REFERENCES bg_account_social.spades_chat(room_id,sequence)
);
CREATE TABLE IF NOT EXISTS bg_account_social.spades_chat_reports(
 room_id uuid NOT NULL, sequence bigint NOT NULL, actor uuid NOT NULL REFERENCES bg_account_social.members(subject),
 reason text NOT NULL CHECK(char_length(reason) BETWEEN 1 AND 120), created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(room_id,sequence,actor), FOREIGN KEY(room_id,sequence) REFERENCES bg_account_social.spades_chat(room_id,sequence)
);
CREATE TABLE IF NOT EXISTS bg_account_social.spades_chat_hidden(
 room_id uuid NOT NULL, sequence bigint NOT NULL, actor uuid NOT NULL REFERENCES bg_account_social.members(subject),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(room_id,sequence), FOREIGN KEY(room_id,sequence) REFERENCES bg_account_social.spades_chat(room_id,sequence)
);
CREATE TABLE IF NOT EXISTS bg_account_social.spades_rematch_votes(
 match_id uuid NOT NULL REFERENCES bg_account_social.spades_results(match_id), subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(), PRIMARY KEY(match_id,subject)
);
CREATE TABLE IF NOT EXISTS bg_account_social.spades_rematches(
 match_id uuid PRIMARY KEY REFERENCES bg_account_social.spades_results(match_id), room_id uuid NOT NULL UNIQUE REFERENCES bg_account_social.classic_rooms(id)
);
CREATE TABLE IF NOT EXISTS bg_account_social.spades_shares(
 match_id uuid NOT NULL REFERENCES bg_account_social.spades_results(match_id), subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 post_id uuid NOT NULL UNIQUE REFERENCES bg_account_social.posts(id), PRIMARY KEY(match_id,subject)
);
CREATE TABLE IF NOT EXISTS bg_account_social.spades_rank_consent(
 subject uuid PRIMARY KEY REFERENCES bg_account_social.members(subject), enabled boolean NOT NULL
);
