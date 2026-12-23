import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {canonicalDeck,dealFromFixtureDeck,newSecureDeal} from '../core/spades-deck.js';
import {newBidding,confirmBid} from '../core/spades-bidding.js';
import {legalCards,trickWinner,newTrickPlay,validateTrickPlay,legalPlays,playCard,trickView} from '../core/spades-trick.js';
const data=n=>JSON.parse(readFileSync(new URL('../../../docs/games/classics/spades/'+n,import.meta.url),'utf8'));
const f=data('spades-v1-trick-vectors.json'),r=data('spades-v1-vectors.json');
function ready(deal,bids=[0,4,3,6]){let b=newBidding(deal);while(b.phase==='bidding')b=confirmBid(b,b.turn,bids[b.turn]);return b;}
const start=()=>newTrickPlay(ready(dealFromFixtureDeck(canonicalDeck(),3)));
const snapshot=s=>({turn:s.turn,leader:s.leader,broken:s.broken,legal:s.turn===null?[]:legalPlays(s,s.turn),handCounts:s.hands.map(h=>h.length),taken:s.taken,tricks:s.tricks.length,current:s.current.length,phase:s.phase});
test('frozen legal card and winner vectors',()=>{
 for(const v of r.legalPlay)assert.deepEqual(legalCards(v.hand,v.ledSuit,v.broken),v.expected,v.id);
 for(const v of r.trick)assert.equal(trickWinner(v.cards),v.expectedWinnerOffset);
 assert.deepEqual(legalCards([],null,false),[]);
 assert.deepEqual(legalCards(['spades-a','clubs-2'],'hearts',false),['spades-a','clubs-2']);
});
test('ten full-hand reference transcripts and every intermediate state',()=>{
 assert.equal(f.cases.length,10);
 for(const v of f.cases){let s=newTrickPlay(ready(v.deal,v.bids));
  for(let i=0;i<=52;i++){assert.deepEqual(snapshot(s),v.steps[i],v.id+' '+i);assert.equal(validateTrickPlay(s),true);
   if(i<52){const p=v.commands[i];const prior=JSON.stringify(s);s=playCard(s,p.seat,p.card);assert.equal(s.plays.length,i+1);assert.equal(JSON.stringify(s.plays.slice(0,-1)),JSON.stringify(v.commands.slice(0,i)));assert.ok(prior);}
  }
  assert.deepEqual(s.tricks.map(t=>t.winner),v.winners);assert.equal(s.tricks.length,13);assert.equal(s.taken.reduce((a,b)=>a+b,0),13);assert.deepEqual(s.hands,[[],[],[],[]]);assert.equal(s.turn,null);assert.equal(s.phase,'hand-complete');assert.throws(()=>playCard(s,0,'clubs-2'));
 }
});
test('strict rejection of malformed cards, hands, led suits and trick lengths',()=>{
 for(const hand of [null,{},['clubs-2','clubs-2'],['joker'],['clubs-A'],Array(2),canonicalDeck()])assert.throws(()=>legalCards(hand,null,false));
 for(const led of ['joker','',undefined,1])assert.throws(()=>legalCards(['clubs-2'],led,false));
 for(const broken of [0,null,'false'])assert.throws(()=>legalCards(['clubs-2'],null,broken));
 for(const cards of [[],['clubs-2'],['clubs-2','clubs-2','hearts-a','spades-a'],['clubs-2','clubs-3','clubs-4','joker'],canonicalDeck()])assert.throws(()=>trickWinner(cards));
});
test('rejects out-of-turn, not-owned, unbroken lead, revoke, replay and incomplete bidding',()=>{
 let s=start();const original=structuredClone(s);
 assert.throws(()=>newTrickPlay(newBidding(s.bidding.deal)));
 for(const seat of [-1,1,2,3,4,'0',null])assert.throws(()=>playCard(s,seat,'clubs-2'));
 assert.throws(()=>playCard(s,0,'spades-a'));const trump=s.hands[0].find(c=>c.startsWith('spades-'));assert.ok(trump);assert.throws(()=>playCard(s,0,trump));
 const lead=legalPlays(s,0)[0];s=playCard(s,0,lead);assert.deepEqual(original,start());assert.throws(()=>playCard(s,0,lead));
 const off=s.hands[1].find(c=>!c.startsWith(lead.split('-')[0]+'-'));assert.ok(off);assert.ok(s.hands[1].some(c=>c.startsWith(lead.split('-')[0]+'-')));assert.throws(()=>playCard(s,1,off));
 assert.throws(()=>playCard(s,1,lead));assert.equal(s.plays.length,1);
});
test('all-spade opening exception, trump break and highest trump',()=>{
 const deck=canonicalDeck(),sp=deck.filter(c=>c.startsWith('spades-')),rest=deck.filter(c=>!c.startsWith('spades-')),ordered=[];
 for(let i=0;i<13;i++)ordered.push(sp[i],rest[i],rest[13+i],rest[26+i]);
 let s=newTrickPlay(ready(dealFromFixtureDeck(ordered,3)));assert.deepEqual(legalPlays(s,0),sp);
 s=playCard(s,0,sp[0]);assert.equal(s.broken,true);for(let i=1;i<4;i++)s=playCard(s,i,legalPlays(s,i)[0]);assert.equal(s.tricks[0].winner,0);assert.equal(s.turn,0);
});
test('forged replay, hands, counts, winner, phase, leader and broken state rejected',()=>{
 const v=f.cases[0];let s=newTrickPlay(ready(v.deal,v.bids));for(const p of v.commands.slice(0,5))s=playCard(s,p.seat,p.card);
 const mutations=[d=>{d.hands[0].pop()},d=>{d.taken[0]++},d=>{d.tricks[0].winner=(d.tricks[0].winner+1)%4},d=>{d.phase='hand-complete'},d=>{d.leader=(d.leader+1)%4},d=>{d.turn=(d.turn+1)%4},d=>{d.broken=!d.broken},d=>{d.plays[0].seat=(d.plays[0].seat+1)%4},d=>{d.plays[1].card=d.plays[0].card},d=>{d.current=[]},d=>{d.bidding.contracts[0]++},d=>{d.ruleset='wrong'}];
 for(const mutate of mutations){const d=structuredClone(s);mutate(d);assert.throws(()=>validateTrickPlay(d));assert.throws(()=>playCard(d,s.turn,'clubs-2'));}
});
test('public per-seat projection, no unplayed opponent cards and no aliasing',()=>{
 let s=newTrickPlay(ready(newSecureDeal()));const before=JSON.stringify(s);for(let i=0;i<9;i++)s=playCard(s,s.turn,legalPlays(s,s.turn)[0]);assert.notEqual(JSON.stringify(s),before);
 for(let seat=0;seat<4;seat++){const v=trickView(s,seat),serialized=JSON.stringify(v);assert.deepEqual(v.hand,s.hands[seat]);assert.equal('bidding' in v,false);assert.equal('hands' in v,false);
  for(let other=0;other<4;other++)if(other!==seat)for(const c of s.hands[other])assert.equal(serialized.includes('"'+c+'"'),false);
  v.hand[0]='joker';v.taken[0]++;v.tricks[0].plays[0].card='joker';assert.equal(validateTrickPlay(s),true);}
 assert.throws(()=>{s.hands[0][0]='joker'});
});
