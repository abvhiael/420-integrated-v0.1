-- Immutable room format; legacy rows preserve their original defaults.
ALTER TABLE bg_account_social.classic_rooms ADD COLUMN IF NOT EXISTS format text NOT NULL DEFAULT '';
-- Migration replay must not narrow a later validated format constraint.
DO $room_formats$
BEGIN
 IF NOT EXISTS (
   SELECT 1 FROM pg_constraint
   WHERE conrelid = 'bg_account_social.classic_rooms'::regclass
     AND conname = 'classic_rooms_word_salad_format_check'
     AND convalidated AND (position('backgammon' in pg_get_constraintdef(oid)) > 0 OR position('dominoes' in pg_get_constraintdef(oid)) > 0)
 ) THEN
ALTER TABLE bg_account_social.classic_rooms DROP CONSTRAINT IF EXISTS classic_rooms_word_salad_format_check;
ALTER TABLE bg_account_social.classic_rooms ADD CONSTRAINT classic_rooms_word_salad_format_check
 CHECK (format='' OR (game_id='scrabble' AND format ~ '^(11|13|15|17|19|21):(classic-salad|extra-dank|straight-greens)(:(live|async|untimed))?$'
 AND (split_part(format,':',1)<>'11' OR seat_count=2)
 AND (split_part(format,':',1)<>'13' OR seat_count<=3)));
 END IF;
END;
$room_formats$;
DO $go_active$
BEGIN
 IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid='bg_account_social.classic_sessions'::regclass AND conname='classic_sessions_active_state_check' AND convalidated AND position('''go''' in pg_get_constraintdef(oid))>0) THEN
ALTER TABLE bg_account_social.classic_sessions DROP CONSTRAINT IF EXISTS classic_sessions_active_state_check;
ALTER TABLE bg_account_social.classic_sessions ADD CONSTRAINT classic_sessions_active_state_check
 CHECK ((status='active' AND turn_seat IS NOT NULL AND (turn_deadline IS NOT NULL OR game_id IN ('chess','scrabble')) AND finished_reason IS NULL AND winner_seat IS NULL)
 OR (status<>'active' AND turn_seat IS NULL AND turn_deadline IS NULL AND finished_reason IS NOT NULL));

 END IF;
END;
$go_active$;
