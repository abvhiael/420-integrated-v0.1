-- SB-11: independently approved, operator-owned audience assertions.
CREATE TABLE IF NOT EXISTS shutterbud.sponsored_admissions(
 subject text NOT NULL REFERENCES shutterbud.profiles(subject),
 campaign text NOT NULL CHECK(campaign ~ '^0x[0-9a-f]{64}$'),
 wallet text NOT NULL CHECK(wallet ~ '^0x[0-9a-f]{40}$'),
 audience_key text NOT NULL CHECK(audience_key ~ '^0x[0-9a-f]{64}$'),
 approved_until timestamptz NOT NULL,
 policy text NOT NULL CHECK(policy ~ '^0x[0-9a-f]{64}$'),
 adult_verified boolean NOT NULL DEFAULT false,
 jurisdiction_approved boolean NOT NULL DEFAULT false,
 revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
 PRIMARY KEY(subject,campaign)
);
CREATE TABLE IF NOT EXISTS shutterbud.sponsored_opt_in(
 subject text NOT NULL REFERENCES shutterbud.profiles(subject),
 scope text NOT NULL CHECK(scope='all' OR scope ~ '^0x[0-9a-f]{64}$'),
 enabled boolean NOT NULL, revision bigint NOT NULL CHECK(revision>0),
 PRIMARY KEY(subject,scope)
);
CREATE TABLE IF NOT EXISTS shutterbud.sponsored_observations(
 engagement text PRIMARY KEY CHECK(engagement ~ '^0x[0-9a-f]{64}$'),
 subject text NOT NULL REFERENCES shutterbud.profiles(subject),
 campaign text NOT NULL CHECK(campaign ~ '^0x[0-9a-f]{64}$'),
 wallet text NOT NULL CHECK(wallet ~ '^0x[0-9a-f]{40}$'),
 revisions text NOT NULL,
 started_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 finished_at timestamptz,
 cancelled boolean NOT NULL DEFAULT false,
 last_sample_at timestamptz,
 foreground_ms integer NOT NULL DEFAULT 0 CHECK(foreground_ms BETWEEN 0 AND 900000),
 seen_mask integer NOT NULL DEFAULT 0 CHECK(seen_mask BETWEEN 0 AND 1023),
 canonical_engagement text UNIQUE CHECK(canonical_engagement ~ '^0x[0-9a-f]{64}$'),
 review_commitment text CHECK(review_commitment ~ '^0x[0-9a-f]{64}$'),
 CHECK((canonical_engagement IS NULL)=(review_commitment IS NULL)),
 CHECK(finished_at IS NULL OR finished_at>=started_at+interval '15 seconds')
);
CREATE INDEX IF NOT EXISTS sb_sponsored_observation_subject ON shutterbud.sponsored_observations(subject,started_at);
