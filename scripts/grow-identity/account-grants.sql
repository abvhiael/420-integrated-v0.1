\set ON_ERROR_STOP on
GRANT USAGE ON SCHEMA app420_sso TO grow_r03_account;
GRANT SELECT,INSERT,DELETE ON app420_sso.login_flows,app420_sso.sessions TO grow_r03_account;
GRANT SELECT,INSERT,UPDATE,DELETE ON app420_sso.rate_buckets TO grow_r03_account;
