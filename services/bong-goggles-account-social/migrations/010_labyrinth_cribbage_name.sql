-- BC-2.1: additive canonical game ID; preserve historical room identifiers.
-- The startup runner replays all migrations. Preserve an already validated
-- RS identity/format constraint rather than narrowing it over durable rows.
DO $rs_replay$
BEGIN
 IF NOT EXISTS (
  SELECT 1 FROM pg_constraint
  WHERE conrelid = 'bg_account_social.classic_rooms'::regclass
    AND conname = 'classic_rooms_game_id_check'
    AND convalidated AND position('rollin-stoned' in pg_get_constraintdef(oid)) > 0
 ) THEN
ALTER TABLE bg_account_social.classic_rooms
 DROP CONSTRAINT IF EXISTS classic_rooms_game_id_check;
ALTER TABLE bg_account_social.classic_rooms
 ADD CONSTRAINT classic_rooms_game_id_check
 CHECK (game_id IN ('cribbage','russian-cribbage','chess','scrabble','checkers','backgammon','dominoes','crazy-eights','euchre','yahtzee','go-fish','hearts','go','mahjong','spades','500','canasta','tarabish','45s','120s','deux-cents','hola','rook','nines','kaiser','labyrinth-cribbage'));
 END IF;
END;
$rs_replay$;
