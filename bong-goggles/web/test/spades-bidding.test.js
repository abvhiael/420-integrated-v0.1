import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {canonicalDeck,dealFromFixtureDeck,newSecureDeal,nextSecureDeal} from '../core/spades-deck.js';
import {newBidding,confirmBid,validateBidding,legalBids,biddingView} from '../core/spades-bidding.js';
const data=n=>JSON.parse(readFileSync(new URL('../../../docs/games/classics/spades/'+n,import.meta.url),'utf8'));
const f=data('spades-v1-bidding-vectors.json'),r=data('partnership-spades-bonggoggles-v1.json');
const start=(dealer=0)=>newBidding(dealFromFixtureDeck(canonicalDeck(),dealer));
const clone=structuredClone;
const snap=s=>({phase:s.phase,turn:s.turn,bidCount:s.bidCount,bids:s.bids,contracts:s.contracts,nilSeats:s.nilSeats});
const choices=Array.from({length:14},(_,i)=>i);
test('all frozen manifest and shared bidding vectors, every intermediate state',()=>{
 assert.equal(f.ruleset,r.rulesetId);assert.equal(f.revision,r.version);assert.equal(f.cases.length,24);
 assert.equal(r.bidding.min,0);assert.equal(r.bidding.max,13);assert.equal(r.bidding.pass,false);assert.equal(r.bidding.edit,false);assert.equal(r.bidding.zero,'nil');
 for(const v of f.cases){let s=start(v.dealer);for(let i=0;i<5;i++){assert.deepEqual(snap(s),v.steps[i],v.id);assert.equal(validateBidding(s),true);for(let seat=0;seat<4;seat++)assert.deepEqual(legalBids(s,seat),i<4&&seat===s.turn?choices:[]);if(i<4){const c=v.commands[i];s=confirmBid(s,c.seat,c.bid);}}}
});
test('out-of-turn, pass, fractional, fabricated and out-of-range bids fail closed',()=>{
 const s=start(),before=clone(s);
 for(const seat of [-1,4,0,2,3,null,'1',1.5,NaN])assert.throws(()=>confirmBid(s,seat,3));
 for(const bid of [-1,14,Infinity,NaN,1.5,null,undefined,'pass','0',false,{},[]])assert.throws(()=>confirmBid(s,1,bid));
 assert.deepEqual(s,before);
});
test('Nil is a confirmed bid, not pending; duplicate, changed and post-completion bids rejected',()=>{
 let s=confirmBid(start(),1,0);assert.deepEqual(s.nilSeats,[1]);assert.equal(s.bids[1],0);assert.deepEqual(legalBids(s,1),[]);
 for(const b of [0,1,13])assert.throws(()=>confirmBid(s,1,b));
 s=confirmBid(s,2,13);s=confirmBid(s,3,13);s=confirmBid(s,0,13);
 assert.equal(s.phase,'playing');assert.equal(s.turn,1);assert.deepEqual(s.contracts,[26,13]);assert.equal(s.bidCount,4);
 for(let seat=0;seat<4;seat++){assert.deepEqual(legalBids(s,seat),[]);assert.throws(()=>confirmBid(s,seat,0));}
});
test('trusted state validation rejects gaps, altered totals, nil flags, phase, count and invalid deal',()=>{
 const s=confirmBid(start(),1,0);
 const mutations=[d=>{d.bids[3]=2},d=>{d.bids[1]=null},d=>{d.bids[1]=14},d=>{delete d.bids[1]},d=>{d.bids.pop()},d=>{d.contracts[0]=99},d=>{d.nilSeats=[]},d=>{d.turn=3},d=>{d.bidCount=4},d=>{d.phase='playing'},d=>{d.ruleset='wrong'},d=>{d.revision='2'},d=>{d.deal.hands[1][0]=d.deal.hands[0][0]},d=>{d.deal.dealer=4}];
 for(const mutate of mutations){const d=clone(s);mutate(d);assert.throws(()=>validateBidding(d));assert.throws(()=>confirmBid(d,2,3));}
 const bad=clone(s.deal);bad.hands[1].pop();assert.throws(()=>newBidding(bad));
});
test('prior state immutable, deal cloned and projections never disclose or alias other hands',()=>{
 const deal=dealFromFixtureDeck(canonicalDeck(),3),s=newBidding(deal),next=confirmBid(s,0,4);
 assert.equal(s.bids[0],null);assert.equal(next.bids[0],4);assert.throws(()=>{next.bids[0]=8});
 deal.hands[0][0]='joker';assert.equal(validateBidding(s),true);
 for(let seat=0;seat<4;seat++){
  const v=biddingView(next,seat),json=JSON.stringify(v);assert.deepEqual(v.hand,next.deal.hands[seat]);assert.deepEqual(v.handCounts,[13,13,13,13]);assert.equal('deal' in v,false);
  for(let other=0;other<4;other++)if(other!==seat)for(const card of next.deal.hands[other])assert.equal(json.includes('"'+card+'"'),false);
  v.hand[0]='joker';v.bids[0]=9;v.contracts[0]=99;assert.equal(validateBidding(next),true);
 }
});
test('secure deals and rotated dealers enter bidding without changing the deck',()=>{
 let d=newSecureDeal();
 for(let i=0;i<8;i++){let s=newBidding(d);for(let n=0;n<4;n++)s=confirmBid(s,s.turn,n);assert.deepEqual(s.deal,d);assert.equal(s.phase,'playing');assert.equal(s.turn,d.firstSeat);const prev=d.dealer;d=nextSecureDeal(prev);assert.equal(d.dealer,(prev+1)%4);}
});
