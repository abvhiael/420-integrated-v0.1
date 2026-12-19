-- Preserve historical timed sessions; permit new untimed Checkers sessions.
DO $go_active$
BEGIN
 IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid='bg_account_social.classic_sessions'::regclass AND conname='classic_sessions_active_state_check' AND convalidated AND position('''go''' in pg_get_constraintdef(oid))>0) THEN
ALTER TABLE bg_account_social.classic_sessions DROP CONSTRAINT IF EXISTS classic_sessions_active_state_check;
ALTER TABLE bg_account_social.classic_sessions ADD CONSTRAINT classic_sessions_active_state_check CHECK ((status='active' AND turn_seat IS NOT NULL AND (turn_deadline IS NOT NULL OR game_id IN ('chess','scrabble','checkers')) AND finished_reason IS NULL AND winner_seat IS NULL) OR (status<>'active' AND turn_seat IS NULL AND turn_deadline IS NULL AND finished_reason IS NOT NULL));

 END IF;
END;
$go_active$;
