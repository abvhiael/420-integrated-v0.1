-- Preserve successor Go room format constraint on migration replay.
DO $go_replay$
BEGIN
 IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid='bg_account_social.classic_rooms'::regclass AND conname='classic_rooms_word_salad_format_check' AND convalidated AND position('handicap-' in pg_get_constraintdef(oid))>0) THEN
-- GF-6: preserve all existing formats and admit authoritative Go Fish match formats.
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
   OR (game_id = 'rollin-stoned' AND seat_count BETWEEN 2 AND 4 AND format IN ('classic','double','triple','deluxe'))
   OR (game_id = 'go-fish' AND seat_count BETWEEN 2 AND 4 AND format IN ('best-of-1','best-of-3','best-of-5'))
 );

 END IF;
END;
$go_replay$;
