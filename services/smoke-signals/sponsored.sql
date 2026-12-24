-- SS-11 independent audience approval is operator-written, runtime read-only.
-- Store opaque subjects and expiry only: no date of birth, location or profile.
CREATE TABLE IF NOT EXISTS smoke_signals.sponsored_admissions(
 subject text NOT NULL REFERENCES smoke_signals.profiles(subject),
 campaign text NOT NULL CHECK(campaign ~ '^0x[0-9a-f]{64}$'),
 wallet text NOT NULL CHECK(wallet ~ '^0x[0-9a-f]{40}$'),
 audience_key text NOT NULL CHECK(audience_key ~ '^0x[0-9a-f]{64}$'),
 approved_until timestamptz NOT NULL,
 PRIMARY KEY(subject,campaign)
);
CREATE TABLE IF NOT EXISTS smoke_signals.sponsored_opt_in(
 subject text NOT NULL REFERENCES smoke_signals.profiles(subject),
 scope text NOT NULL CHECK(scope='all' OR scope ~ '^0x[0-9a-f]{64}$'),
 enabled boolean NOT NULL, revision bigint NOT NULL CHECK(revision>0),
 PRIMARY KEY(subject,scope)
);
CREATE TABLE IF NOT EXISTS smoke_signals.sponsored_observations(
 engagement text PRIMARY KEY CHECK(engagement ~ '^0x[0-9a-f]{64}$'),
 subject text NOT NULL REFERENCES smoke_signals.profiles(subject),
 campaign text NOT NULL CHECK(campaign ~ '^0x[0-9a-f]{64}$'),
 wallet text NOT NULL CHECK(wallet ~ '^0x[0-9a-f]{40}$'),
 revisions text NOT NULL,
 started_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 finished_at timestamptz,
 CHECK(finished_at IS NULL OR finished_at>=started_at+interval '15 seconds')
);
CREATE INDEX IF NOT EXISTS ss_sponsored_observation_subject ON smoke_signals.sponsored_observations(subject,started_at);

-- SB-11 common reviewer-issued identity in governed shared mode. Existing
-- observations are deliberately not backfilled with invented evidence.
ALTER TABLE smoke_signals.sponsored_observations ADD COLUMN IF NOT EXISTS common_engagement text CHECK(common_engagement ~ '^0x[0-9a-f]{64}$');
ALTER TABLE smoke_signals.sponsored_observations ADD COLUMN IF NOT EXISTS review_commitment text CHECK(review_commitment ~ '^0x[0-9a-f]{64}$');
CREATE UNIQUE INDEX IF NOT EXISTS ss_sponsored_common_engagement ON smoke_signals.sponsored_observations(common_engagement) WHERE common_engagement IS NOT NULL;
