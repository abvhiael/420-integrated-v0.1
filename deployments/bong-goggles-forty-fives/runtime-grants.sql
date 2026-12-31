-- Operator-only; FF-08 does not activate production multiplayer.
GRANT SELECT,INSERT ON bg_account_social.ff_config,bg_account_social.ff_ready,bg_account_social.ff_matches TO :"runtime_role";
GRANT UPDATE(rules,turn_seconds) ON bg_account_social.ff_config TO :"runtime_role";
GRANT UPDATE(revision,ready) ON bg_account_social.ff_ready TO :"runtime_role";
GRANT UPDATE(revision,status,state,digest,work_at,updated_at) ON bg_account_social.ff_matches TO :"runtime_role";
GRANT SELECT,INSERT ON bg_account_social.ff_seats,bg_account_social.ff_events,bg_account_social.ff_requests,bg_account_social.ff_results TO :"runtime_role";

-- FF-09 immutable player results.
GRANT SELECT,INSERT ON bg_account_social.ff_player_results TO :"runtime_role";

GRANT SELECT,INSERT ON bg_account_social.ff_rematch_votes,bg_account_social.ff_rematches TO :"runtime_role";
GRANT UPDATE(vote) ON bg_account_social.ff_rematch_votes TO :"runtime_role";

GRANT SELECT,INSERT ON bg_account_social.ff_appearance TO :"runtime_role";
GRANT UPDATE(avatar,frame) ON bg_account_social.ff_appearance TO :"runtime_role";
