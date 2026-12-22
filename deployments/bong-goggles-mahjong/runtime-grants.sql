-- Execute as the isolated database owner with psql -v runtime_role=<role>.
-- Existing social/room privileges remain necessary. Do not grant broad UPDATE.
GRANT SELECT, INSERT ON bg_account_social.mahjong_matches TO :"runtime_role";
GRANT UPDATE (revision,phase,state,digest,claim_deadline,work_at,updated_at) ON bg_account_social.mahjong_matches TO :"runtime_role";
GRANT SELECT, INSERT ON bg_account_social.mahjong_seats,bg_account_social.mahjong_commands,bg_account_social.mahjong_settlements TO :"runtime_role";

-- MJ-7: avatar preferences, immutable abandonment consent and rematch linkage.
GRANT SELECT, INSERT ON bg_account_social.mahjong_room_avatars,bg_account_social.mahjong_abandon_votes,bg_account_social.mahjong_abandoned,bg_account_social.mahjong_rematches TO :"runtime_role";
GRANT UPDATE (avatar) ON bg_account_social.mahjong_room_avatars TO :"runtime_role";
