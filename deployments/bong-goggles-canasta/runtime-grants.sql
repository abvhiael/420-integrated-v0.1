-- Operator applies this to the existing restricted runtime role (psql -v runtime_role=...).
GRANT SELECT, INSERT ON bg_account_social.canasta_matches TO :"runtime_role";
GRANT UPDATE(revision,phase,state,digest,work_at,updated_at) ON bg_account_social.canasta_matches TO :"runtime_role";
GRANT SELECT,INSERT ON bg_account_social.canasta_seats,bg_account_social.canasta_events,bg_account_social.canasta_hands,bg_account_social.canasta_results TO :"runtime_role";
GRANT SELECT,INSERT ON bg_account_social.canasta_ready TO :"runtime_role";
GRANT UPDATE(revision,ready,avatar) ON bg_account_social.canasta_ready TO :"runtime_role";

GRANT SELECT,INSERT ON bg_account_social.canasta_rematches TO :"runtime_role";
