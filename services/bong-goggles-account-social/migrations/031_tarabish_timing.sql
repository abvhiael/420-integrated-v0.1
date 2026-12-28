-- TB-07: admit immutable Tarabish timing profiles without changing existing formats.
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
   OR (game_id = 'go' AND seat_count = 2 AND format ~ '^handicap-[2-9]
 );

ALTER TABLE bg_account_social.classic_sessions DROP CONSTRAINT IF EXISTS classic_sessions_active_state_check;
ALTER TABLE bg_account_social.classic_sessions ADD CONSTRAINT classic_sessions_active_state_check CHECK ((status='active' AND turn_seat IS NOT NULL AND (turn_deadline IS NOT NULL OR game_id IN ('chess','scrabble','checkers','go','tarabish')) AND finished_reason IS NULL AND winner_seat IS NULL) OR (status<>'active' AND turn_seat IS NULL AND turn_deadline IS NULL AND finished_reason IS NOT NULL));
)
   OR (game_id = 'tarabish' AND seat_count = 4 AND format IN ('untimed','timed-120','timed-300'))
 );

ALTER TABLE bg_account_social.classic_sessions DROP CONSTRAINT IF EXISTS classic_sessions_active_state_check;
ALTER TABLE bg_account_social.classic_sessions ADD CONSTRAINT classic_sessions_active_state_check CHECK ((status='active' AND turn_seat IS NOT NULL AND (turn_deadline IS NOT NULL OR game_id IN ('chess','scrabble','checkers','go')) AND finished_reason IS NULL AND winner_seat IS NULL) OR (status<>'active' AND turn_seat IS NULL AND turn_deadline IS NULL AND finished_reason IS NOT NULL));
