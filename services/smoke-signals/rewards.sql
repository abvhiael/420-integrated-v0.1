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

-- Canonical reward notices are separate from social actor-to-recipient notices.
-- No amount, wallet address or content is passed to external delivery providers.
CREATE TABLE IF NOT EXISTS smoke_signals.reward_notice_preferences(
 subject text NOT NULL REFERENCES smoke_signals.profiles(subject),
 channel text NOT NULL CHECK(channel IN ('email','push')),
 PRIMARY KEY(subject,channel)
);
CREATE TABLE IF NOT EXISTS smoke_signals.reward_notice_events(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 subject text NOT NULL REFERENCES smoke_signals.profiles(subject),
 reward_id text NOT NULL CHECK(reward_id ~ '^0x[0-9a-f]{64}$'),
 state text NOT NULL CHECK(state IN ('reserved','paid')),
 tx_hash text NOT NULL CHECK(tx_hash ~ '^0x[0-9a-f]{64}$'),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(subject,reward_id,state,tx_hash)
);
CREATE TABLE IF NOT EXISTS smoke_signals.reward_notice_delivery(
 event_id uuid NOT NULL REFERENCES smoke_signals.reward_notice_events(id),
 channel text NOT NULL CHECK(channel IN ('email','push')),
 status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','delivered','suppressed','dead')),
 attempts integer NOT NULL DEFAULT 0 CHECK(attempts BETWEEN 0 AND 6),
 next_attempt timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(event_id,channel)
);
CREATE INDEX IF NOT EXISTS ss_reward_delivery_due ON smoke_signals.reward_notice_delivery(next_attempt,event_id) WHERE status='pending';
CREATE TABLE IF NOT EXISTS smoke_signals.reward_notice_scan(
 subject text PRIMARY KEY REFERENCES smoke_signals.profiles(subject),
 last_checked timestamptz NOT NULL DEFAULT '-infinity'
);
