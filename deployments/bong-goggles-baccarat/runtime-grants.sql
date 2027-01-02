-- Operator-only; BAC-08 does not activate production.
GRANT SELECT,INSERT ON bg_account_social.bac_tables,bg_account_social.bac_requests,bg_account_social.bac_rounds TO :"runtime_role";
GRANT UPDATE(state,revision,due_at) ON bg_account_social.bac_tables TO :"runtime_role";

GRANT SELECT, INSERT ON bg_account_social.classic_table_messages TO :"runtime_role";
