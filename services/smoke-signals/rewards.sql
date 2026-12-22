-- Private consent and source-request journal. Not a reward balance ledger.
CREATE TABLE IF NOT EXISTS smoke_signals.reward_consent(
 subject text PRIMARY KEY REFERENCES smoke_signals.profiles(subject),
 enabled boolean NOT NULL, revision bigint NOT NULL CHECK(revision>0),
 changed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE IF NOT EXISTS smoke_signals.reward_requests(
 publication_id uuid PRIMARY KEY REFERENCES smoke_signals.publications(id),
 subject text NOT NULL REFERENCES smoke_signals.profiles(subject),
 source_key text UNIQUE NOT NULL CHECK(source_key ~ '^0x[0-9a-f]{64}$'),
 requested_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX IF NOT EXISTS ss_reward_subject ON smoke_signals.reward_requests(subject,requested_at DESC,publication_id);
CREATE TABLE IF NOT EXISTS smoke_signals.reward_notice_reads(
 subject text NOT NULL REFERENCES smoke_signals.profiles(subject),
 reward_id text NOT NULL CHECK(reward_id ~ '^0x[0-9a-f]{64}$'),
 state text NOT NULL CHECK(state IN ('reserved','paid')),
 PRIMARY KEY(subject,reward_id,state)
);
