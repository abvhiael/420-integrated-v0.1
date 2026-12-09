import assert from 'node:assert/strict';
import {test} from 'node:test';
import {DECK, SUITS, createRound, legalCards, applyAction, rematch} from '../core/crazy-eights-engine.js';
const conserve = s => assert.deepEqual([...s.hands.flat(), ...s.stock, ...s.discard].sort(), [...DECK].sort());
function fixture(hands, discard, stock = [], activeSuit = discard.at(-1).split(':')[1]) {
  return {hands, discard, stock, activeSuit, dealer: 1, turn: 0, phase: 'play', blockedPasses: 0, outcome: null, rng: 42};
}
test('deterministic dealing, opening eight exclusion, clockwise seats, conservation', () => {
  for (let players = 2; players <= 4; players++) for (let seed = 0; seed < 200; seed++) {
    const args = {players, seed, dealer: seed % players};
    const s = createRound(args);
    assert.deepEqual(s, createRound(args));
    assert.equal(s.turn, (args.dealer + 1) % players);
    assert.ok(s.hands.every(h => h.length === 5));
    assert.equal(s.stock.length, 51 - 5 * players);
    assert.ok(!s.discard[0].startsWith('8:'));
    conserve(s);
  }
  for (const args of [{players: 1, seed: 0}, {players: 5, seed: 0}, {players: 2, seed: -1}, {players: 2, seed: 0, dealer: 2}]) assert.throws(() => createRound(args));
});
test('rank/suit/wild matching; illegal actions do not mutate', () => {
  const s = fixture([['3:clubs','4:hearts','8:spades','A:clubs'],['2:clubs']], ['3:hearts']);
  const before = structuredClone(s);
  assert.deepEqual(legalCards(s, 0), ['3:clubs','4:hearts','8:spades']);
  for (const [seat, action] of [[1,{type:'play',card:'2:clubs'}],[0,{type:'play',card:'A:clubs'}],[0,{type:'draw'}],[0,{type:'pass'}],[0,{type:'choose-suit',suit:'clubs'}]]) assert.throws(() => applyAction(s,seat,action));
  assert.deepEqual(s,before);
  const n = applyAction(s,0,{type:'play',card:'3:clubs'});
  assert.equal(n.activeSuit,'clubs'); assert.equal(n.turn,1);
});
test('wild choice blocks next turn, overrides printed suit, final eight wins immediately', () => {
  const s = fixture([['8:spades','2:hearts'],['3:spades','4:clubs','8:diamonds']], ['3:hearts']);
  const n = applyAction(s,0,{type:'play',card:'8:spades'});
  assert.equal(n.phase,'choose-suit'); assert.equal(n.turn,0);
  assert.throws(() => applyAction(n,1,{type:'choose-suit',suit:'clubs'}));
  assert.throws(() => applyAction(n,0,{type:'choose-suit',suit:'invalid'}));
  const chosen = applyAction(n,0,{type:'choose-suit',suit:'clubs'});
  assert.deepEqual(legalCards(chosen,1),['4:clubs','8:diamonds']);
  const win = applyAction(fixture([['8:clubs'],['2:spades']],['A:hearts']),0,{type:'play',card:'8:clubs'});
  assert.deepEqual(win.outcome,{type:'win',seat:0});
  assert.equal(win.phase,'complete');
  assert.throws(() => applyAction(win,0,{type:'choose-suit',suit:'clubs'}));
  assert.throws(() => rematch(s,1));
  const next = rematch(win,123);
  conserve(next); assert.equal(next.dealer,0); assert.equal(next.outcome,null); assert.equal(next.blockedPasses,0);
});
test('mandatory draw, immediate legal play, drawn wild choice, unplayable draw resets blocked streak', () => {
  for (const [card, phase, hand, turn] of [['4:hearts','play',['2:clubs'],1],['8:clubs','choose-suit',['2:clubs'],0],['4:spades','play',['2:clubs','4:spades'],1]]) {
    const s = fixture([['2:clubs'],['3:clubs']],['A:hearts'],[card]);
    s.blockedPasses = 1;
    assert.throws(() => applyAction(s,0,{type:'pass'}));
    const n = applyAction(s,0,{type:'draw'});
    assert.equal(n.phase,phase); assert.deepEqual(n.hands[0],hand); assert.equal(n.turn,turn); assert.equal(n.blockedPasses,0);
    assert.equal(n.stock.length,0);
  }
});
test('recycling retains wild top and selected suit; blocked passes terminate only after all seats', () => {
  const s = fixture([['2:clubs'],['3:clubs']],['4:spades','8:spades'],[],'hearts');
  const n = applyAction(s,0,{type:'draw'});
  assert.deepEqual(n.discard,['8:spades']); assert.equal(n.activeSuit,'hearts');
  assert.deepEqual(n.hands[0],['2:clubs','4:spades']);
  const p = applyAction(n,1,{type:'pass'});
  assert.equal(p.blockedPasses,1); assert.equal(p.phase,'play');
  const d = applyAction(p,0,{type:'draw'});
  assert.deepEqual(d.outcome,{type:'draw'});
});
test('seeded full games preserve all cards and reach terminal states', () => {
  for (let players = 2; players <= 4; players++) for (let seed = 0; seed < 100; seed++) {
    let s = createRound({players,seed});
    for (let i = 0; s.phase !== 'complete' && i < 10000; i++) {
      const legal = legalCards(s,s.turn);
      const a = s.phase === 'choose-suit' ? {type:'choose-suit',suit:SUITS[(i+seed)%4]} : legal.length ? {type:'play',card:legal[0]} : {type:'draw'};
      s = applyAction(s,s.turn,a);
      conserve(s);
    }
    assert.equal(s.phase,'complete', 'seed '+seed+' players '+players);
    if (s.outcome.type === 'win') assert.equal(s.hands[s.outcome.seat].length,0);
    else assert.equal(s.blockedPasses,players);
  }
});
