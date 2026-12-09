-- Preserve Word Salad constraints while admitting sealed Backgammon match formats.
-- Migration replay must not narrow a later validated format constraint.
DO $room_formats$
BEGIN
 IF NOT EXISTS (
   SELECT 1 FROM pg_constraint
   WHERE conrelid = 'bg_account_social.classic_rooms'::regclass
     AND conname = 'classic_rooms_word_salad_format_check'
     AND convalidated AND position('dominoes' in pg_get_constraintdef(oid)) > 0
 ) THEN
ALTER TABLE bg_account_social.classic_rooms DROP CONSTRAINT IF EXISTS classic_rooms_word_salad_format_check;
ALTER TABLE bg_account_social.classic_rooms ADD CONSTRAINT classic_rooms_word_salad_format_check
 CHECK (format='' OR (game_id='scrabble' AND format ~ '^(11|13|15|17|19|21):(classic-salad|extra-dank|straight-greens)(:(live|async|untimed))?$'
 AND (split_part(format,':',1)<>'11' OR seat_count=2)
 AND (split_part(format,':',1)<>'13' OR seat_count<=3))
 OR (game_id='backgammon' AND seat_count=2 AND format IN ('single','match-1','match-3','match-5','match-7','match-9','match-11','match-15')));
 END IF;
END;
$room_formats$;
