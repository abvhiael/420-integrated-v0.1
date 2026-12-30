-- Operator-only, no production activation in RUM-07.
GRANT SELECT,INSERT ON bg_account_social.rummy_config,bg_account_social.rummy_ready,bg_account_social.rummy_matches TO :"runtime_role";
GRANT UPDATE(variant,kind,target) ON bg_account_social.rummy_config TO :"runtime_role";
GRANT UPDATE(revision,ready,avatar) ON bg_account_social.rummy_ready TO :"runtime_role";
GRANT UPDATE(revision,status,state,digest,work_at,updated_at) ON bg_account_social.rummy_matches TO :"runtime_role";
GRANT SELECT,INSERT ON bg_account_social.rummy_seats,bg_account_social.rummy_events,bg_account_social.rummy_requests,bg_account_social.rummy_hands,bg_account_social.rummy_results,bg_account_social.rummy_statistics,bg_account_social.rummy_rematches TO :"runtime_role";
