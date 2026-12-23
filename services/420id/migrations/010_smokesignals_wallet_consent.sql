-- Optional, session-scoped disclosure of a verified wallet-link boolean.
-- No wallet address, chain authority, balance or payment permission.
ALTER TABLE account420.sso_codes ADD COLUMN IF NOT EXISTS ss_wallet_status_consent boolean NOT NULL DEFAULT false;
ALTER TABLE account420.sessions ADD COLUMN IF NOT EXISTS ss_wallet_status_consent boolean NOT NULL DEFAULT false;
ALTER TABLE account420.sso_codes DROP CONSTRAINT IF EXISTS ss_wallet_consent_app;
ALTER TABLE account420.sso_codes ADD CONSTRAINT ss_wallet_consent_app CHECK(NOT ss_wallet_status_consent OR client_app IN ('smoke-signals','shutterbud'));
ALTER TABLE account420.sessions DROP CONSTRAINT IF EXISTS ss_wallet_consent_app;
ALTER TABLE account420.sessions ADD CONSTRAINT ss_wallet_consent_app CHECK(NOT ss_wallet_status_consent OR (app_id IN ('smoke-signals','shutterbud') AND method='sso'));
