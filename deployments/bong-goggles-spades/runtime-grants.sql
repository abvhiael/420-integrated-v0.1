-- Operator applies this to the existing restricted runtime role (psql -v runtime_role=...).
GRANT SELECT, INSERT ON bg_account_social.spades_matches TO :"runtime_role";
GRANT UPDATE(revision,phase,state,digest,work_at,updated_at) ON bg_account_social.spades_matches TO :"runtime_role";
GRANT SELECT,INSERT ON bg_account_social.spades_seats,bg_account_social.spades_events,bg_account_social.spades_hands,bg_account_social.spades_results TO :"runtime_role";
GRANT SELECT,INSERT ON bg_account_social.spades_ready TO :"runtime_role";
GRANT UPDATE(revision,ready) ON bg_account_social.spades_ready TO :"runtime_role";

GRANT SELECT,INSERT ON bg_account_social.spades_chat,bg_account_social.spades_reactions,bg_account_social.spades_chat_reports,bg_account_social.spades_chat_hidden,bg_account_social.spades_rematch_votes,bg_account_social.spades_rematches,bg_account_social.spades_shares TO :"runtime_role";
GRANT SELECT,INSERT ON bg_account_social.spades_rank_consent TO :"runtime_role";
GRANT UPDATE(enabled) ON bg_account_social.spades_rank_consent TO :"runtime_role";
