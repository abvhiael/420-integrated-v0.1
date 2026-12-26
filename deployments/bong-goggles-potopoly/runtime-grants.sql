-- Apply as schema operator, not the service role.
GRANT SELECT,INSERT ON bg_account_social.potopoly_rooms,bg_account_social.potopoly_events TO :"runtime_role";
GRANT UPDATE(revision,status,document,digest,work_at,updated_at) ON bg_account_social.potopoly_rooms TO :"runtime_role";
