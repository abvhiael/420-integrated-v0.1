import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {newBidding,confirmBid,legalBids} from '../core/spades-bidding.js';
import {newTrickPlay,playCard} from '../core/spades-trick.js';
import {scorePartnership,newScoreLedger,validateScoreLedger,settleHand} from '../core/spades-score.js';
const read=n=>JSON.parse(readFileSync(new URL('../../../docs/games/classics/spades/'+n,import.meta.url),'utf8'));
const f=read('spades-v1-nil-vectors.json'),hands=read('spades-v1-trick-vectors.json'),rules=read('partnership-spades-bonggoggles-v1.json');
const bidOf=(b,i)=>b[i], suit=c=>c.split('-')[0];
function independent(b,t,prior){
 const ordinary=[0,1].filter(i=>b[i]!==0),nilSeats=[0,1].filter(i=>b[i]===0);
 const bid=ordinary.reduce((n,i)=>n+b[i],0),positiveTricks=ordinary.reduce((n,i)=>n+t[i],0);
 const made=positiveTricks>=bid,contract=made?10*bid:-10*bid,overtricks=made?positiveTricks-bid:0;
 const nilOutcomes=nilSeats.map(i=>({partner:i,tricks:t[i],points:t[i]===0?100:-100}));
 const nil=nilOutcomes.reduce((n,x)=>n+x.points,0),nilTricks=nilOutcomes.reduce((n,x)=>n+x.tricks,0);
 const bagPoints=overtricks+nilTricks;let newBags=prior+bagPoints,penalty=0;
 while(newBags>=10){newBags-=10;penalty-=100;}
 return {bid,positiveTricks,made,contract,nil,nilOutcomes,overtricks,nilTricks,bagPoints,priorBags:prior,newBags,penalty,delta:contract+nil+bagPoints+penalty};
}
function bidding(row){
 const source=hands.cases.find(x=>x.id===row.transcript);assert.ok(source);
 let b=newBidding(source.deal);
 while(b.phase==='bidding'){const seat=b.turn;assert.ok(legalBids(b,seat).includes(0));const prior=b;b=confirmBid(b,seat,row.bids[seat]);assert.equal(prior.bids[seat],null);assert.equal(b.bids[seat],row.bids[seat]);assert.throws(()=>confirmBid(b,seat,1));}
 assert.deepEqual(b.nilSeats,[0,1,2,3].filter(i=>row.bids[i]===0));
 assert.deepEqual(b.contracts,[row.bids[0]+row.bids[2],row.bids[1]+row.bids[3]]);
 return {source,b};
}
function build(row,limit=52){const {source,b}=bidding(row);let h=newTrickPlay(b);for(const p of source.commands.slice(0,limit))h=playCard(h,p.seat,p.card);return h;}
test('frozen Nil convention and fourteen explicit outcomes',()=>{
 assert.equal(rules.scoring.nilSuccess,100);assert.equal(rules.scoring.nilFailure,-100);
 assert.equal(rules.scoring.nilTricks,'one-point-and-one-bag-each-excluded-from-contract');assert.equal(rules.scoring.nilTricksCountWhenContractFails,true);
 assert.equal(f.examples.length,14);for(const v of f.examples){assert.deepEqual(scorePartnership(v.bids,v.tricks,v.priorBags),v.expected,v.id);}
});
test('all attainable Nil partnership bids, trick counts and prior bag balances',()=>{
 let count=0;for(let a=0;a<=13;a++)for(let b=0;b<=13;b++){if(a&&b)continue;for(let x=0;x<=13;x++)for(let y=0;y<=13-x;y++)for(let p=0;p<=9;p++){assert.deepEqual(scorePartnership([a,b],[x,y],p),independent([a,b],[x,y],p));count++;}}
 assert.equal(count,28350);assert.equal(count,f.exhaustiveCount);
});
test('twelve actual completed hands settle both partnerships atomically with Nil outcomes and carryover',()=>{
 const cov={success:0,failure:0,doubleNil:0,partnerSetDespiteTotal:0,failedNilPenalty:0,ordinaryAndNil:0,protectedTricks:0};let count=0;
 for(const seq of f.sequences){let s=newScoreLedger();for(const row of seq.rows){const h=build(row),before=JSON.stringify(s);assert.deepEqual(h.taken,row.taken);const n=settleHand(s,row.handNumber,h);
 assert.equal(JSON.stringify(s),before);assert.deepEqual(n.scores,row.expected.scores);assert.deepEqual(n.bags,row.expected.bags);const entry=n.entries.at(-1);assert.deepEqual(entry.breakdown,row.expected.breakdown);
 for(let t=0;t<2;t++){const o=entry.breakdown[t],ts=[h.taken[t],h.taken[t+2]];cov.success+=o.nilOutcomes.filter(x=>x.points===100).length;cov.failure+=o.nilOutcomes.filter(x=>x.points===-100).length;
 if(o.nilOutcomes.length===2)cov.doubleNil++;if(o.nilTricks&&o.bid>0&&!o.made&&ts[0]+ts[1]>=o.bid)cov.partnerSetDespiteTotal++;if(o.nilTricks&&o.penalty<0&&o.priorBags+o.overtricks<10)cov.failedNilPenalty++;if(o.nilOutcomes.length===1&&o.bid>0)cov.ordinaryAndNil++;}
 cov.protectedTricks+=row.protectedTricks.length;assert.equal(validateScoreLedger(n),true);s=n;count++;}}
 assert.equal(count,12);assert.deepEqual(cov,f.coverage);assert.ok(Object.values(cov).every(n=>n>0));
});
test('partner protection uses actual legal tricks and awards the successful Nil separately',()=>{
 let count=0;for(const seq of f.sequences){for(const row of seq.rows){if(!row.protectedTricks.length)continue;const h=build(row),s=settleHand(newScoreLedger(),1,h);for(const p of row.protectedTricks){
 const tr=h.tricks[p.trick-1],led=suit(tr.plays[0].card),weight=c=>(suit(c)==='spades'?200:suit(c)===led?100:0)+rules.deck.ranksAscending.indexOf(c.split('-')[1]);
 assert.equal(tr.winner,p.protectingSeat);assert.equal((p.nilSeat+2)%4,p.protectingSeat);assert.equal(row.bids[p.nilSeat],0);assert.equal(h.taken[p.nilSeat],0);
 const rest=tr.plays.filter(x=>x.seat!==p.protectingSeat);assert.equal(rest.reduce((a,b)=>weight(a.card)>weight(b.card)?a:b).seat,p.nilSeat);
 const part=s.entries[0].breakdown[p.nilSeat%2];assert.equal(part.nilOutcomes.find(x=>x.partner===Math.floor(p.nilSeat/2)).points,100);count++;}}}assert.equal(count,f.coverage.protectedTricks);
});
test('Nil settlement rejects unfinished hands, stale ordinals and manipulated Nil records without mutation',()=>{
 const row=f.sequences[0].rows[1],h=build(row),s=newScoreLedger();assert.throws(()=>settleHand(s,1,build(row,51)));const n=settleHand(s,1,h),snapshot=JSON.stringify(n);
 assert.throws(()=>settleHand(n,1,h));assert.throws(()=>settleHand(n,2,h));
 const bad=structuredClone(h);bad.bidding.nilSeats=[];assert.throws(()=>settleHand(s,1,bad));
 const badCount=structuredClone(h);badCount.taken[0]++;assert.throws(()=>settleHand(s,1,badCount));
 const forged=structuredClone(n);const part=forged.entries[0].breakdown.find(x=>x.nilOutcomes.length);part.nilOutcomes[0].points*=-1;assert.throws(()=>validateScoreLedger(forged));assert.equal(JSON.stringify(n),snapshot);
});
