import test from 'node:test';
import assert from 'node:assert/strict';
import {DECK,RANKS,SUITS,createMatch,applyAction,legalRequests,assertInvariant,shuffledDeck,replay,standings} from '../core/go-fish-engine.js';
const act=(s,seat,type,fields={})=>applyAction(s,seat,{type,revision:s.revision,...fields});
const clone=structuredClone;
const rank=c=>c.split(':')[0];
function fixture(hands,draw=[],turn=0){
 const s=clone(createMatch({players:hands.length,seed:1}));
 s.hands=hands.map(h=>[...h]);s.books=hands.map(()=>[]);s.turn=turn;
 s.pond=DECK.filter(c=>!hands.flat().includes(c)&&!draw.includes(c)).concat(draw);
 assertInvariant(s);return s;
}
test('canonical deck, reproducible permutations and initial deal across seats',()=>{
 assert.equal(DECK.length,52);assert.equal(new Set(DECK).size,52);
 for(let n=2;n<=4;n++)for(let seed=0;seed<100;seed++){
  const s=createMatch({players:n,seed});assertInvariant(s);
  assert.deepEqual(s,createMatch({players:n,seed}));assert.ok(Object.isFrozen(s.hands[0]));
  assert.equal(s.pond.length,52-n*(n===2?7:5));
  s.hands.forEach((h,i)=>assert.equal(h.length+4*s.books[i].length,n===2?7:5));
 }
 assert.deepEqual(shuffledDeck(1),shuffledDeck(1));assert.notDeepEqual(shuffledDeck(1),shuffledDeck(2));
});
test('all requested cards transfer, book removed and active player continues',()=>{
 const s=fixture([['ace:clubs'],['ace:diamonds','ace:hearts','ace:spades','2:clubs']]);
 const next=act(s,0,'ask',{target:1,rank:'ace'});assert.deepEqual(next.books[0],['ace']);assert.equal(next.turn,0);assert.equal(next.hands[0].length,1);assert.equal(next.hands[1].length,1);assert.equal(s.hands[1].length,4);assertInvariant(next);
});
test('mandatory draw: matching rank continues, nonmatching advances',()=>{
 const h=[['ace:clubs'],['2:clubs']];
 let s=fixture(h,['ace:hearts']);let n=act(s,0,'ask',{target:1,rank:'ace'});
 assert.equal(n.turn,0);assert.equal(n.hands[0].at(-1),'ace:hearts');assert.equal(n.pond.length,s.pond.length-1);
 s=fixture(h,['king:spades']);n=act(s,0,'ask',{target:1,rank:'ace'});assert.equal(n.turn,1);assert.equal(n.hands[0].at(-1),'king:spades');
});
test('matching Pond card automatically completes book',()=>{
 const s=fixture([['ace:clubs','ace:diamonds','ace:hearts'],['2:clubs']],['ace:spades']);
 const n=act(s,0,'ask',{target:1,rank:'ace'});assert.deepEqual(n.books[0],['ace']);assert.equal(n.turn,0);assert.equal(n.hands[0].length,1);
});
test('exhausted Pond skips empty seats and finishes all thirteen books',()=>{
 const s=clone(createMatch({players:3,seed:1}));
 s.books=[RANKS.slice(0,6),RANKS.slice(6,12),[]];s.hands=[['king:clubs'],['king:diamonds','king:hearts','king:spades'],[]];s.pond=[];s.turn=1;assertInvariant(s);
 const miss=act(s,1,'ask',{target:0,rank:'king'});assert.equal(miss.phase,'complete');assert.equal(miss.books.flat().length,13);assert.deepEqual(miss.outcome.winners,[1]);
 const t=clone(s);t.books=[RANKS.slice(0,5),RANKS.slice(5,11),[]];t.hands=[['queen:clubs','queen:diamonds','king:clubs'],['queen:hearts','queen:spades','king:diamonds','king:hearts','king:spades'],[]];t.turn=1;assertInvariant(t);
 // First complete queen, then request king; an empty third seat is never a legal target.
 assert.ok(legalRequests(t,1).every(x=>x.target===0));const a=act(t,1,'ask',{target:0,rank:'queen'});const b=act(a,1,'ask',{target:0,rank:'king'});assert.equal(b.phase,'complete');assert.equal(b.books.flat().length,13);
});
test('ties share rank; three-player withdrawal preserves cards; sole survivor wins; rematch resets',()=>{
 let s=fixture([['ace:clubs'],['2:clubs'],['3:clubs']]);s=act(s,1,'resign');assert.equal(s.withdrawn[1],true);assert.equal(s.hands[1].length,0);assertInvariant(s);
 s=act(s,2,'forfeit');assert.equal(s.phase,'complete');assert.deepEqual(s.matchOutcome.winners,[0]);assert.equal(s.outcome.reason,'forfeit');
 const n=act(s,0,'rematch',{seed:12});assert.equal(n.game,1);assert.deepEqual(n.withdrawn,[false,false,false]);assert.equal(n.revision,s.revision+1);
 const t=clone(createMatch({players:3,seed:1}));t.books=[RANKS.slice(0,5),RANKS.slice(5,10),RANKS.slice(10)];assert.deepEqual(standings(t).map(x=>x.rank),[1,1,3]);
});
test('illegal requests, stale revisions, unknown fields and corrupt state fail closed',()=>{
 const s=fixture([['ace:clubs'],['2:clubs']]);const snapshot=JSON.stringify(s);
 for(const [seat,action] of [[1,{type:'ask',revision:0,target:0,rank:'2'}],[0,{type:'ask',revision:0,target:0,rank:'ace'}],[0,{type:'ask',revision:0,target:1,rank:'king'}],[0,{type:'ask',revision:1,target:1,rank:'ace'}],[0,{type:'ask',revision:0,target:1,rank:'ace',extra:1}],[0,{type:'pass',revision:0}],[0,{type:'next-game',revision:0,seed:0}],[0,{type:'rematch',revision:0,seed:0}]])assert.throws(()=>applyAction(s,seat,action));
 assert.equal(JSON.stringify(s),snapshot);
 const corrupt=clone(s);corrupt.pond.push(corrupt.hands[0][0]);assert.throws(()=>assertInvariant(corrupt));
 assert.throws(()=>createMatch({players:5,seed:0}));assert.throws(()=>createMatch({players:2,seed:-1}));assert.throws(()=>createMatch({players:2,seed:0,bestOf:2}));
});
test('randomized complete matches, per-transition conservation, deterministic replay',()=>{
 let games=0,requests=0;
 for(const players of [2,3,4])for(const bestOf of [1,3,5])for(let seed=0;seed<30;seed++){
  const config={players,bestOf,seed};let s=createMatch(config),rng=seed+1;const journal=[];
  for(let i=0;i<10000&&s.phase!=='complete';i++){
   let seat=s.turn,action;
   if(s.phase==='between-games'){seat=0;action={type:'next-game',revision:s.revision,seed:(seed*31+s.game)>>>0};games++;}
   else{const choices=legalRequests(s,seat);assert.ok(choices.length,'no legal request');rng=(Math.imul(rng,1664525)+1013904223)>>>0;const choice=choices[Math.floor(rng/4294967296*choices.length)];action={type:'ask',revision:s.revision,...choice};requests++;}
   journal.push({seat,action});s=applyAction(s,seat,action);assertInvariant(s);
  }
  assert.equal(s.phase,'complete','randomized match failed to terminate');assert.equal(s.books.flat().length,13);assert.ok(s.matchOutcome.winners.length);assert.deepEqual(replay(config,journal),s);games++;
 }
 console.log(JSON.stringify({games,requests,matches:270}));
});
