CREATE TABLE IF NOT EXISTS smoke_signals.dm_preferences(
 subject text PRIMARY KEY REFERENCES smoke_signals.profiles(subject), mode text NOT NULL CHECK(mode IN ('off','public','followers'))
);
CREATE TABLE IF NOT EXISTS smoke_signals.dm_contexts(
 id uuid PRIMARY KEY, requester text NOT NULL REFERENCES smoke_signals.profiles(subject), recipient text NOT NULL REFERENCES smoke_signals.profiles(subject),
 state text NOT NULL DEFAULT 'prepared' CHECK(state IN ('prepared','requested','active','closed')), created_at timestamptz NOT NULL DEFAULT clock_timestamp(), CHECK(requester<>recipient)
);
CREATE UNIQUE INDEX IF NOT EXISTS dm_pair_open ON smoke_signals.dm_contexts(LEAST(requester,recipient),GREATEST(requester,recipient)) WHERE state<>'closed';
CREATE INDEX IF NOT EXISTS dm_requester_time ON smoke_signals.dm_contexts(requester,created_at);
CREATE INDEX IF NOT EXISTS dm_recipient_time ON smoke_signals.dm_contexts(recipient,created_at);
CREATE TABLE IF NOT EXISTS smoke_signals.dm_rate(subject text PRIMARY KEY REFERENCES smoke_signals.profiles(subject), hour bigint NOT NULL, attempts int NOT NULL CHECK(attempts BETWEEN 1 AND 1200));
