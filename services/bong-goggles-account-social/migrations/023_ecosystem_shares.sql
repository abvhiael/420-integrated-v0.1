CREATE TABLE IF NOT EXISTS bg_account_social.ecosystem_shares(
 id uuid PRIMARY KEY,
 subject uuid NOT NULL REFERENCES bg_account_social.members(subject),
 session_digest bytea NOT NULL CHECK(octet_length(session_digest)=32),
 achievement text NOT NULL CHECK(achievement IN ('first-crown','double-trouble','triple-threat','royal-court','clean-sweep','against-odds','wrong-game','champion')),
 expires_at timestamptz NOT NULL,
 revoked boolean NOT NULL DEFAULT false
);
-- Runtime SELECT, INSERT and UPDATE(revoked) only. No public user identity.
