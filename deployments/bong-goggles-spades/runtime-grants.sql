-- Operator applies this to the existing restricted runtime role (psql -v runtime_role=...).
GRANT SELECT, INSERT ON bg_account_social.spades_matches TO :"runtime_role";
GRANT UPDATE(revision,phase,state,digest,work_at,updated_at) ON bg_account_social.spades_matches TO :"runtime_role";
GRANT SELECT,INSERT ON bg_account_social.spades_seats,bg_account_social.spades_events,bg_account_social.spades_hands,bg_account_social.spades_results TO :"runtime_role";
GRANT SELECT,INSERT ON bg_account_social.spades_ready TO :"runtime_role";
GRANT UPDATE(revision,ready) ON bg_account_social.spades_ready TO :"runtime_role";
