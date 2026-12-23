// SP-3.5: canonical partnership scoring. Only trusted hand ordinals and engine state.
import {RULESET,REVISION} from './spades-deck.js';
import {validateTrickPlay} from './spades-trick.js';
const ints=(a,n,min,max)=>Array.isArray(a)&&a.length===n&&Array.from(a).every(x=>Number.isSafeInteger(x)&&x>=min&&x<=max);
const safe=n=>{if(!Number.isSafeInteger(n))throw Error('Score overflow');return n;};
const freeze=x=>{if(x&&typeof x==='object'){Object.values(x).forEach(freeze);Object.freeze(x);}return x;};
export function scorePartnership(bids,tricks,priorBags){
 if(!ints(bids,2,0,13)||!ints(tricks,2,0,13)||tricks[0]+tricks[1]>13||!Number.isInteger(priorBags)||priorBags<0||priorBags>9)throw Error('Invalid scoring inputs');
 let bid=0,positiveTricks=0,nil=0,nilTricks=0;const nilOutcomes=[];
 for(let i=0;i<2;i++){if(bids[i]===0){const points=tricks[i]===0?100:-100;nil+=points;nilTricks+=tricks[i];nilOutcomes.push({partner:i,tricks:tricks[i],points});}else{bid+=bids[i];positiveTricks+=tricks[i];}}
 const made=positiveTricks>=bid,contract=(made?10:-10)*bid,overtricks=made?positiveTricks-bid:0,bagPoints=overtricks+nilTricks,total=priorBags+bagPoints,penalty=-100*Math.floor(total/10)||0,newBags=total%10;
 return {bid,positiveTricks,made,contract,nil,nilOutcomes,overtricks,nilTricks,bagPoints,priorBags,newBags,penalty,delta:contract+nil+bagPoints+penalty};
}
function derive(records){
 if(!Array.isArray(records))throw Error('Invalid settlement records');
 let scores=[0,0],bags=[0,0],lastDealer=null;const entries=[];
 for(let i=0;i<records.length;i++){
  const r=records[i];
  if(!r||r.handNumber!==i+1||!Number.isInteger(r.dealer)||r.dealer<0||r.dealer>3||(lastDealer!==null&&r.dealer!==(lastDealer+1)%4)||!ints(r.bids,4,0,13)||!ints(r.taken,4,0,13)||r.taken.reduce((a,b)=>a+b,0)!==13)throw Error('Invalid settlement record');
  const breakdown=[0,1].map(t=>scorePartnership([r.bids[t],r.bids[t+2]],[r.taken[t],r.taken[t+2]],bags[t]));
  scores=breakdown.map((b,t)=>safe(scores[t]+b.delta));bags=breakdown.map(b=>b.newBags);lastDealer=r.dealer;
  entries.push({handNumber:r.handNumber,dealer:r.dealer,bids:[...r.bids],taken:[...r.taken],breakdown,scores:[...scores],bags:[...bags]});
 }
 return {ruleset:RULESET,revision:REVISION,nextHand:safe(entries.length+1),lastDealer,scores,bags,entries};
}
export function newScoreLedger(){return freeze(derive([]));}
export function validateScoreLedger(s){
 if(!s||s.ruleset!==RULESET||s.revision!==REVISION)throw Error('Invalid score ledger metadata');
 const d=derive(s.entries);
 for(const k of ['nextHand','lastDealer','scores','bags','entries'])if(JSON.stringify(s[k])!==JSON.stringify(d[k]))throw Error('Inconsistent score ledger: '+k);
 return true;
}
// Atomic pure transition. The match authority must supply the current ledger and trusted ordinal;
// replay of an already committed ordinal against that ledger is rejected.
export function settleHand(s,handNumber,hand){
 validateScoreLedger(s);if(!Number.isSafeInteger(handNumber)||handNumber!==s.nextHand)throw Error('Stale or skipped hand ordinal');
 validateTrickPlay(hand);
 if(hand.phase!=='hand-complete'||hand.tricks.length!==13||hand.plays.length!==52||hand.turn!==null)throw Error('Incomplete hand');
 return freeze(derive([...s.entries,{handNumber,dealer:hand.bidding.deal.dealer,bids:hand.bidding.bids,taken:hand.taken}]));
}
