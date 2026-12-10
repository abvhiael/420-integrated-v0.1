import {escapeHtml} from './design-system.js';

export const CRAZY_EIGHTS_LAUNCH_RULES = Object.freeze([
  'Use one standard 52-card deck with no jokers. Deal five cards to each of 2–4 players. The seat after the dealer plays first and turns initially proceed clockwise.',
  'Turn over the top card to start the discard pile. If it is an eight, set it aside and reveal again until a non-eight starts the pile. Shuffle any set-aside eights back into the face-down stock.',
  'Play one card that matches the top discard’s rank or the active suit, or play any eight. An ordinary play makes that card’s suit active.',
  'Twos stack a two-card penalty. The next player may play any two or draw the accumulated penalty and miss their turn. The Queen of Spades forces five cards and skips the next player; it cannot stack with twos. Other queens skip the next player. Aces reverse direction. Opening discards have no special effect. Penalty cards are not automatically played.',
  'After playing an eight, choose hearts, diamonds, clubs, or spades before the next turn. While an eight is on top, the next player must match the chosen suit or play another eight.',
  'If your hand has a legal play, you must play. Otherwise draw exactly one card. Play it immediately if legal, including a drawn eight. If it cannot be played, keep it and pass. If no card can be drawn, pass.',
  'When a draw is required and the stock is empty, keep the top discard and active suit. Shuffle the older discards into the new stock. If there are no older discards, the draw is unavailable.',
  'The first player to empty their hand wins immediately. A final eight wins without a suit choice.',
  'If everyone passes consecutively because no card can be drawn, the round ends in a draw. A successful draw or play breaks that streak, even if the drawn card is unplayable.',
  'Each game is a single round with no cumulative scoring. A rematch starts a fresh round with a newly shuffled deck.'
]);

export function renderCrazyEightsRules() {
  return '<details class="games-game-page__help"><summary>How to play Crazy Eights</summary><ol>' +
    CRAZY_EIGHTS_LAUNCH_RULES.map(rule => '<li>' + escapeHtml(rule) + '</li>').join('') +
    '</ol></details>';
}
