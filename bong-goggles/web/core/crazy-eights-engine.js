// CE-2: deterministic, transport-independent Crazy Eights state transitions.
// Seeds are supplied by the caller; production transports must keep them private.
export const SUITS = Object.freeze(['hearts', 'diamonds', 'clubs', 'spades']);
export const RANKS = Object.freeze(['A','2','3','4','5','6','7','8','9','10','J','Q','K']);
export const DECK = Object.freeze(SUITS.flatMap(s => RANKS.map(r => r + ':' + s)));
const rank = c => c.split(':')[0];
const suit = c => c.split(':')[1];
const top = s => s.discard.at(-1);
function requireRule(ok, message) { if (!ok) throw new Error(message); }
function shuffle(cards, state) {
  for (let i = cards.length - 1; i > 0; i--) {
    // Mulberry32, deterministic across JS runtimes, not cryptographic.
    state.rng = (state.rng + 0x6D2B79F5) >>> 0;
    let t = state.rng;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    const j = Math.floor(((t ^ (t >>> 14)) >>> 0) / 4294967296 * (i + 1));
    [cards[i], cards[j]] = [cards[j], cards[i]];
  }
  return cards;
}
export function createRound({players, seed, dealer = 0}) {
  requireRule(Number.isInteger(players) && players >= 2 && players <= 4, 'Invalid player count');
  requireRule(Number.isInteger(dealer) && dealer >= 0 && dealer < players, 'Invalid dealer');
  requireRule(Number.isInteger(seed) && seed >= 0 && seed <= 0xffffffff, 'Invalid seed');
  const s = {hands: Array.from({length: players}, () => []), stock: [], discard: [],
    activeSuit: null, dealer, turn: (dealer + 1) % players, phase: 'play',
    direction: 1, pendingDraw: 0, announcement: '', blockedPasses: 0, outcome: null, rng: seed};
  s.stock = shuffle([...DECK], s);
  for (let n = 0; n < 5; n++) {
    for (let i = 1; i <= players; i++) s.hands[(dealer + i) % players].push(s.stock.pop());
  }
  const eights = [];
  while (rank(s.stock.at(-1)) === '8') eights.push(s.stock.pop());
  s.discard.push(s.stock.pop());
  s.activeSuit = suit(top(s));
  if (eights.length) s.stock = shuffle(s.stock.concat(eights), s);
  return s;
}
export function legalCards(s, seat) {
  if (s.phase !== 'play' || seat !== s.turn) return [];
  if (s.pendingDraw) return s.hands[seat].filter(c => rank(c) === '2');
  return s.hands[seat].filter(c => rank(c) === '8' || suit(c) === s.activeSuit ||
    (rank(top(s)) !== '8' && rank(c) === rank(top(s))));
}
function advance(s) { s.phase = 'play'; s.turn = (s.turn + (s.direction ?? 1) + s.hands.length) % s.hands.length; }
function finish(s, outcome) { s.phase = 'complete'; s.outcome = outcome; }
function drawOne(s) {
  if (!s.stock.length && s.discard.length > 1) {
    const retained = s.discard.pop();
    s.stock = shuffle(s.discard, s);
    s.discard = [retained];
  }
  return s.stock.pop();
}
function penalty(s, count) {
  for (let i = 0; i < count; i++) {
    const card = drawOne(s);
    if (!card) break;
    s.hands[s.turn].push(card);
  }
  s.pendingDraw = 0;
  s.blockedPasses = 0;
  advance(s);
}
function play(s, card) {
  const hand = s.hands[s.turn];
  hand.splice(hand.indexOf(card), 1);
  s.discard.push(card);
  s.blockedPasses = 0;
  if (rank(card) !== '8') s.activeSuit = suit(card);
  else s.activeSuit = null;
  if (rank(card) === '2') { s.pendingDraw = (s.pendingDraw ?? 0) + 2; s.announcement = '+' + s.pendingDraw + ' cards'; }
  else if (card === 'Q:spades') s.announcement = '+5 cards';
  else if (rank(card) === 'Q') s.announcement = 'miss a turn';
  else if (rank(card) === 'A') { s.direction = -(s.direction ?? 1); s.announcement = 'reverse direction'; }
  if (!hand.length) { s.pendingDraw = 0; finish(s, {type: 'win', seat: s.turn}); return; }
  if (rank(card) === '8') { s.phase = 'choose-suit'; return; }
  advance(s);
  if (card === 'Q:spades') penalty(s, 5);
  else if (rank(card) === 'Q') advance(s);
}
// Returns a new state; invalid actions never mutate the input.
export function applyAction(state, seat, action) {
  requireRule(state.phase !== 'complete' && seat === state.turn, 'Not your turn');
  requireRule(action && typeof action === 'object', 'Invalid action');
  const s = structuredClone(state);
  s.announcement = '';
  if (s.phase === 'choose-suit') {
    requireRule(action.type === 'choose-suit' && SUITS.includes(action.suit), 'Choose a valid suit');
    s.activeSuit = action.suit;
    advance(s);
    return s;
  }
  requireRule(s.phase === 'play', 'Invalid phase');
  const legal = legalCards(s, seat);
  if (action.type === 'play') {
    requireRule(legal.includes(action.card), 'Illegal card');
    play(s, action.card);
    return s;
  }
  requireRule(action.type === 'draw' || action.type === 'pass', 'Invalid action');
  if (s.pendingDraw) {
    requireRule(action.type === 'draw', 'Accept penalty or stack a two');
    s.announcement = '+' + s.pendingDraw + ' cards';
    penalty(s, s.pendingDraw);
    return s;
  }
  requireRule(!legal.length, 'A legal play is mandatory');
  const available = s.stock.length > 0 || s.discard.length > 1;
  if (action.type === 'pass') {
    requireRule(!available, 'Draw is mandatory');
  } else if (available) {
    if (!s.stock.length) {
      const retained = s.discard.pop();
      s.stock = shuffle(s.discard, s);
      s.discard = [retained];
    }
    const card = s.stock.pop();
    s.hands[seat].push(card);
    s.blockedPasses = 0;
    if (legalCards(s, seat).includes(card)) play(s, card);
    else advance(s);
    return s;
  }
  s.blockedPasses++;
  if (s.blockedPasses === s.hands.length) finish(s, {type: 'draw'});
  else advance(s);
  return s;
}
export function rematch(state, seed) {
  requireRule(state.phase === 'complete', 'Round not complete');
  return createRound({players: state.hands.length, dealer: (state.dealer + 1) % state.hands.length, seed});
}
