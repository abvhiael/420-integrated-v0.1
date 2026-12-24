// SP-3.9 deterministic parity emitter: actual canonical engine results, not reference outputs.
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {createHash} from 'node:crypto';
import {canonicalDeck,validateDeck,validateDeal,dealFromFixtureDeck,seededFixtureDeck,newSeededFixture,nextSeededFixture,uniformIndex} from '../core/spades-deck.js';
import {newBidding,confirmBid,validateBidding,legalBids,biddingView} from '../core/spades-bidding.js';
import {newTrickPlay,playCard,legalPlays,legalCards,trickWinner,validateTrickPlay,trickView} from '../core/spades-trick.js';
import {scorePartnership,newScoreLedger,settleHand,validateScoreLedger} from '../core/spades-score.js';
import {completeHand} from '../core/spades-settlement.js';
import {newFixtureMatch,matchWinner} from '../core/spades-match.js';
const read=n=>JSON.parse(readFileSync(new URL('../../../docs/games/classics/spades/'+n,import.meta.url),'utf8'));
const r=read('spades-v1-vectors.json'),d=read('spades-v1-deal-vectors.json'),b=read('spades-v1-bidding-vectors.json'),t=read('spades-v1-trick-vectors.json'),s=read('spades-v1-score-vectors.json'),n=read('spades-v1-nil-vectors.json'),m=read('spades-v1-match-vectors.json'),f=read('spades-v1-parity-vectors.json');
const out={}, put=(id,v)=>{assert.ok(!Object.hasOwn(out,id),id);out[id]=structuredClone(v);};
const pick=(v,keys)=>Object.fromEntries(keys.map(k=>[k,v[k]]));
const expect=(v,w)=>assert.deepEqual(pick(v,Object.keys(w)),w);
const ordered=dealer=>dealFromFixtureDeck(canonicalDeck(),dealer);
function ready(deal,bids){let b=newBidding(deal);while(b.phase==='bidding')b=confirmBid(b,b.turn,bids[b.turn]);return newTrickPlay(b);}
function replay(row,limit=52){const c=t.cases.find(c=>c.id===row.transcript);let h=ready(c.deal,row.bids);for(const p of c.commands.slice(0,limit))h=playCard(h,p.seat,p.card);return h;}
assert.deepEqual(canonicalDeck(),d.inventory);put('deck/inventory',canonicalDeck());
for(const [i,x] of d.ordered.entries()){const a=ordered(x.dealer);assert.deepEqual(a,x);put('deck/ordered/'+i,a);}
for(const [i,x] of d.seeded.entries()){
 const deck=seededFixtureDeck(x.seed),deal=newSeededFixture(x.seed);assert.deepEqual(deck,x.deck);assert.deepEqual(deal,x.deal);put('deck/seed/'+i,{deck,deal});
 for(const [j,y] of x.rotations.entries()){const a=nextSeededFixture(x.seed,y.previousDealer);assert.deepEqual(a,y.deal);put('deck/rotation/'+i+'/'+j,a);}
}
for(const [i,x] of d.rejection.entries()){let consumed=0;const value=uniformIndex(()=>x.words[consumed++],x.bound);assert.equal(value,x.expected);assert.equal(consumed,x.consumed);put('deck/entropy/'+i,{value,consumed});}
for(const [i,x] of b.cases.entries()){let a=newBidding(ordered(x.dealer));for(let j=0;j<x.steps.length;j++){expect(a,x.steps[j]);validateBidding(a);put('bid/'+i+'/'+j,{state:a,views:[0,1,2,3].map(seat=>biddingView(a,seat))});if(j<x.commands.length){const p=x.commands[j];a=confirmBid(a,p.seat,p.bid);}}}
for(const [i,x] of r.legalPlay.entries()){const a=legalCards(x.hand,x.ledSuit,x.broken);assert.deepEqual(a,x.expected);put('legal/'+i,a);}
for(const [i,x] of r.trick.entries()){const a=trickWinner(x.cards);assert.equal(a,x.expectedWinnerOffset);put('winner/'+i,a);}
for(const [i,x] of t.cases.entries()){let a=ready(x.deal,x.bids);for(let j=0;j<x.steps.length;j++){validateTrickPlay(a);const snap={turn:a.turn,leader:a.leader,broken:a.broken,legal:a.turn===null?[]:legalPlays(a,a.turn),handCounts:a.hands.map(h=>h.length),taken:a.taken,tricks:a.tricks.length,current:a.current.length,phase:a.phase};assert.deepEqual(snap,x.steps[j]);put('trick/'+i+'/'+j,{state:a,views:[0,1,2,3].map(seat=>trickView(a,seat))});if(j<x.commands.length){const p=x.commands[j];a=playCard(a,p.seat,p.card);}}assert.deepEqual(a.tricks.map(tr=>tr.winner),x.winners);}
for(const [i,x] of [...r.scoring,...s.examples,...n.examples].entries()){const a=scorePartnership(x.bids,x.tricks,x.priorBags);expect(a,x.expected);put('score/'+i,a);}
const tuple=x=>[x.bid,x.positiveTricks,x.made,x.contract,x.nil,x.nilOutcomes.map(o=>[o.partner,o.tricks,o.points]),x.overtricks,x.nilTricks,x.bagPoints,x.priorBags,x.newBags,x.penalty,x.delta];
for(const nil of [false,true]){const hash=createHash('sha256');let count=0;for(let a=0;a<=13;a++)for(let b=0;b<=13;b++){if((a===0||b===0)!==nil)continue;for(let x=0;x<=13;x++)for(let y=0;y<=13-x;y++)for(let p=0;p<10;p++){hash.update(JSON.stringify(tuple(scorePartnership([a,b],[x,y],p)))+'\n');count++;}}assert.equal(count,nil?n.exhaustiveCount:s.ordinaryExhaustiveCount);put('exhaustive/'+(nil?'nil':'ordinary'),{count,sha256:hash.digest('hex')});}
for(const [i,rows] of [s.sequence,...n.sequences.map(x=>x.rows)].entries()){let ledger=newScoreLedger();for(const [j,row] of rows.entries()){const h=replay(row),done=completeHand(ledger,row.handNumber,h);assert.deepEqual(h.taken,row.taken);assert.deepEqual(done.ledger.scores,row.expected.scores);assert.deepEqual(done.ledger.bags,row.expected.bags);done.ledger.entries.at(-1).breakdown.forEach((v,k)=>expect(v,row.expected.breakdown[k]));validateScoreLedger(done.ledger);put('settle/'+i+'/'+j,done);ledger=done.ledger;}}
for(const [i,x] of r.match.entries()){const a=matchWinner(x.scores);assert.equal(a,x.winner);put('match-winner/'+i,a);}
for(const [i,fixture] of [m,f.additionalMatch].entries()){const id='parity-'+i,a=newFixtureMatch(id,fixture.seed);let step=0;const emit=()=>{const v=a.project(0);put('match/'+i+'/'+step++,{views:[0,1,2,3].map(seat=>a.project(seat))});return v;};emit();for(const row of fixture.rows){for(let j=0;j<4;j++){const v=a.project(0),seat=v.active.turn;a.bid(id,v.version,seat,row.bids[seat]);emit();}for(let j=0;j<52;j++){const v=a.project(0),seat=v.active.turn;a.play(id,v.version,seat,a.project(seat).active.legalPlays[0]);emit();}const v=a.project(0);expect(v,pick(row,['handNumber','dealer','scores','bags','phase','tiedAtTarget','winnerTeam']));assert.deepEqual(v.lastReview.taken,row.taken);if(v.canAdvance){a.advance(id,v.version);emit();}}assert.equal(a.project(0).phase,'match-complete');}
const mutate=(v,fn)=>{const c=structuredClone(v);fn(c);return c;};
const deal=ordered(3),bid=newBidding(deal),bid1=confirmBid(bid,0,0),hand=ready(deal,[0,4,3,6]),tr=t.cases[0];let played=ready(tr.deal,tr.bids);for(const p of tr.commands.slice(0,5))played=playCard(played,p.seat,p.card);
const row=s.sequence[0],finished=replay(row),ledger=settleHand(newScoreLedger(),1,finished),active=newFixtureMatch('invalid',42),ended=newFixtureMatch('ended',42);ended.abandon('ended',0);active.bid('invalid',0,active.project(0).active.turn,1);
const reject={
 'deck-short':()=>validateDeck(canonicalDeck().slice(1)),
 'deck-duplicate':()=>validateDeck(mutate(canonicalDeck(),d=>d[0]=d[1])),
 'deck-joker':()=>validateDeck(mutate(canonicalDeck(),d=>d[0]='joker')),
 'deal-duplicate':()=>validateDeal(mutate(deal,d=>d.hands[1][0]=d.hands[0][0])),
 'deal-first-seat':()=>validateDeal(mutate(deal,d=>d.firstSeat=d.dealer)),
 'deal-ruleset':()=>validateDeal(mutate(deal,d=>d.ruleset='wrong')),
 'bid-out-of-turn':()=>confirmBid(bid,1,1),'bid-range':()=>confirmBid(bid,0,14),
 'bid-forged-contract':()=>validateBidding(mutate(bid1,d=>d.contracts[0]++)),
 'bid-gap':()=>validateBidding(mutate(bid1,d=>d.bids[2]=1)),
 'bid-forged-nil':()=>validateBidding(mutate(bid1,d=>d.nilSeats=[])),
 'legal-duplicate':()=>legalCards(['clubs-2','clubs-2'],null,false),
 'legal-invalid-suit':()=>legalCards(['clubs-2'],'joker',false),
 'trick-duplicate':()=>trickWinner(['clubs-2','clubs-2','hearts-a','spades-a']),
 'trick-short':()=>trickWinner(['clubs-2']),
 'play-out-of-turn':()=>playCard(hand,1,'clubs-2'),
 'play-unbroken-trump':()=>playCard(hand,0,hand.hands[0].find(c=>c.startsWith('spades-'))),
 'play-forged-count':()=>validateTrickPlay(mutate(played,d=>d.taken[0]++)),
 'play-forged-winner':()=>validateTrickPlay(mutate(played,d=>d.tricks[0].winner=(d.tricks[0].winner+1)%4)),
 'play-forged-broken':()=>validateTrickPlay(mutate(played,d=>d.broken=!d.broken)),
 'score-invalid-bid':()=>scorePartnership([14,1],[1,0],0),'score-impossible-tricks':()=>scorePartnership([1,1],[8,6],0),'score-invalid-bags':()=>scorePartnership([1,1],[0,0],10),
 'settle-partial':()=>settleHand(newScoreLedger(),1,replay(row,51)),'settle-stale':()=>settleHand(ledger,1,finished),'settle-forged':()=>settleHand(newScoreLedger(),1,mutate(finished,d=>d.taken[0]++)),
 'ledger-forged-score':()=>validateScoreLedger(mutate(ledger,d=>d.scores[0]++)),'ledger-forged-bag':()=>validateScoreLedger(mutate(ledger,d=>d.bags[0]=(d.bags[0]+1)%10)),'ledger-forged-ordinal':()=>validateScoreLedger(mutate(ledger,d=>d.nextHand++)),
 'match-wrong-id':()=>active.bid('wrong',1,active.project(0).active.turn,1),'match-stale-version':()=>active.bid('invalid',0,active.project(0).active.turn,1),'match-early-advance':()=>active.advance('invalid',1),
 'match-terminal-bid':()=>ended.bid('ended',1,0,1),'match-terminal-play':()=>ended.play('ended',1,0,'clubs-2'),'match-terminal-advance':()=>ended.advance('ended',1),'match-terminal-abandon':()=>ended.abandon('ended',1),'match-reuse-id':()=>ended.rematch('ended',1,'ended')
};
assert.equal(Object.keys(reject).length,f.invalid.length);
for(const x of f.invalid){assert.equal(x.expected,'rejected');const a=active.project(0),e=ended.project(0);assert.equal(typeof reject[x.id],'function');assert.throws(reject[x.id],x.id);assert.deepEqual(active.project(0),a);assert.deepEqual(ended.project(0),e);put('invalid/'+x.id,'rejected');}
assert.ok(process.argv[2],'output path required');writeFileSync(process.argv[2],JSON.stringify(out)+'\n');console.log('SP-3.9 JavaScript records: '+Object.keys(out).length);
