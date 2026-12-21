CREATE TABLE liftd.mobile_signins(
 state_hash text PRIMARY KEY CHECK(state_hash ~ '^[A-Za-z0-9_-]{43}$'),
 challenge text NOT NULL CHECK(challenge ~ '^[A-Za-z0-9_-]{43}$'),
 code_hash text CHECK(code_hash ~ '^[A-Za-z0-9_-]{43}$'),
 expires_at bigint NOT NULL CHECK(expires_at>=0)
);
CREATE INDEX mobile_signin_expiry ON liftd.mobile_signins(expires_at);
REVOKE ALL ON liftd.mobile_signins FROM PUBLIC;
