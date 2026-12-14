-- Preserve previously qualified formats; admit only canonical sealed Dominoes formats.
-- The startup runner replays all migrations. Preserve an already validated
-- RS identity/format constraint rather than narrowing it over durable rows.
DO $rs_replay$
BEGIN
 IF NOT EXISTS (
  SELECT 1 FROM pg_constraint
  WHERE conrelid = 'bg_account_social.classic_rooms'::regclass
    AND conname = 'classic_rooms_word_salad_format_check'
    AND convalidated AND position('rollin-stoned' in pg_get_constraintdef(oid)) > 0
 ) THEN
ALTER TABLE bg_account_social.classic_rooms
 DROP CONSTRAINT IF EXISTS classic_rooms_word_salad_format_check;
ALTER TABLE bg_account_social.classic_rooms
 ADD CONSTRAINT classic_rooms_word_salad_format_check CHECK (
   format = ''
   OR (
     game_id = 'scrabble'
     AND format ~ '^(11|13|15|17|19|21):(classic-salad|extra-dank|straight-greens)(:(live|async|untimed))?$'
     AND (split_part(format, ':', 1) <> '11' OR seat_count = 2)
     AND (split_part(format, ':', 1) <> '13' OR seat_count <= 3)
   )
   OR (
     game_id = 'backgammon' AND seat_count = 2
     AND format IN ('single','match-1','match-3','match-5','match-7','match-9','match-11','match-15')
   )
   OR (
     game_id = 'dominoes' AND seat_count BETWEEN 2 AND 4
     AND format ~ '^(block|draw|all-fives):(individual|partnerships):(50|100|150|200|250)$'
     AND (split_part(format, ':', 2) = 'individual' OR seat_count = 4)
   )
 );
 END IF;
END;
$rs_replay$;
