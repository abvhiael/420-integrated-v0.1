-- Short-lived, shared admission counters. Never store raw IPs or account IDs.
CREATE TABLE IF NOT EXISTS hz_runtime_admission (
 namespace text NOT NULL REFERENCES hz_runtime_state(namespace),
 bucket bigint NOT NULL CHECK(bucket>=0),
 scope text NOT NULL CHECK(scope IN ('global','peer','actor')),
 subject text NOT NULL CHECK(subject ~ '^[0-9a-f]{64}$'),
 hits integer NOT NULL CHECK(hits BETWEEN 1 AND 100000),
 PRIMARY KEY(namespace,bucket,scope,subject)
);
