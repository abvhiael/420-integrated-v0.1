-- Apply as schema operator, not the service role.
GRANT SELECT,INSERT ON bg_account_social.potopoly_rooms,bg_account_social.potopoly_events TO :"runtime_role";
GRANT UPDATE(revision,status,document,digest,work_at,updated_at) ON bg_account_social.potopoly_rooms TO :"runtime_role";
GRANT SELECT,INSERT ON bg_account_social.potopoly_social_facts,bg_account_social.potopoly_results,bg_account_social.potopoly_chat,bg_account_social.potopoly_chat_reports,bg_account_social.potopoly_chat_hidden,bg_account_social.potopoly_rank_consent,bg_account_social.potopoly_shares TO :"runtime_role";
GRANT UPDATE(enabled) ON bg_account_social.potopoly_rank_consent TO :"runtime_role";
GRANT SELECT,INSERT ON bg_account_social.potopoly_checkpoints TO :"runtime_role";
