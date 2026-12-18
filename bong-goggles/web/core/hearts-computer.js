// HR-4 v1. Pure decisions from the HR-3 seat projection, never the authoritative state.
import {DECK,RANKS,SUITS,VERSION} from './hearts-engine.js';
export const AI_VERSION=1;
export const DIFFICULTIES=Object.freeze(['easy','medium','hard']);
export const COMPUTER_PACING_MS=1500;
const suit=c=>c.split(':')[1], rank=c=>RANKS.indexOf(c.split(':')[0])+2;
const queen='q:spades', penalty=c=>c===queen?13:suit(c)==='hearts'?1:0;
const need=(ok,msg)=>{if(!ok)throw new Error(msg)};
const validSeat=i=>Number.isInteger(i)&&i>=0&&i<4;
const validSeed=i=>Number.isInteger(i)&&i>=0&&i<=0xffffffff;
const unique=a=>Array.isArray(a)&&a.every(c=>DECK.includes(c))&&new Set(a).size===a.length;
const sorted=a=>[...a].sort((a,b)=>DECK.indexOf(a)-DECK.indexOf(b));
function rng(seed){let x=seed>>>0;return ()=>{x=(x+0x6D2B79F5)>>>0;let t=x;t=Math.imul(t^(t>>>15),t|1);t^=t+Math.imul(t^(t>>>7),t|61);return ((t^(t>>>14))>>>0)/4294967296}}
function pick(a,random){return a[Math.floor(random()*a.length)]}
function best(a,score){return sorted(a).reduce((b,c)=>score(c)>score(b)?c:b)}
function validate(v,i,d,seed){
 need(v&&v.version===VERSION&&v.players===4&&validSeat(i)&&DIFFICULTIES.includes(d)&&validSeed(seed),'Invalid computer configuration');
 need(!Object.hasOwn(v,'hands')&&!Object.hasOwn(v,'passes')&&!Object.hasOwn(v,'seed'),'Private authoritative state prohibited');
 need(unique(v.hand)&&unique(v.legalCards)&&v.legalCards.every(c=>v.hand.includes(c))&&Number.isSafeInteger(v.revision)&&v.revision>=0,'Invalid computer hand');
 need(Array.isArray(v.passSubmitted)&&v.passSubmitted.length===4&&v.passSubmitted.every(x=>typeof x==='boolean')&&Array.isArray(v.cardCounts)&&v.cardCounts.length===4&&v.cardCounts[i]===v.hand.length,'Invalid projection');
 need(Array.isArray(v.trick)&&Array.isArray(v.completed)&&Array.isArray(v.scores)&&v.scores.length===4,'Invalid public information');
}
function publicKnowledge(v){
 const tricks=v.completed.map(t=>t.cards),played=[...tricks.flat(),...v.trick];
 const unavailable=new Set([...v.hand,...played.map(x=>x.card)]);
 const remaining=DECK.filter(c=>!unavailable.has(c));
 const voids=Array.from({length:4},()=>new Set());
 for(const t of [...tricks,v.trick])if(t.length)for(const x of t.slice(1))if(suit(x.card)!==suit(t[0].card))voids[x.seat].add(suit(t[0].card));
 const captured=[0,0,0,0];for(const t of v.completed)captured[t.winner]+=t.cards.reduce((n,x)=>n+penalty(x.card),0);
 return {remaining,voids,captured};
}
function passCards(v,d,random){
 let available=sorted(v.hand),chosen=[];
 for(let n=0;n<3;n++){
  const score=c=>{
   const r=rank(c),s=suit(c),count=available.filter(x=>suit(x)===s).length;
   if(d==='medium')return r+(c===queen?16:s==='spades'&&r>=13?8:s==='hearts'?2:0);
   // Retain low spades to dispose of safely; shorten non-spade suits to create discard opportunities.
   return r+(c===queen?25:s==='spades'&&r>=13?19:s==='hearts'?r/4:0)+(s!=='spades'&&count<=3?(4-count)*5:0)-(s==='spades'&&r<12?10:0);
  };
  const c=d==='easy'?pick(available,random):best(available,score);chosen.push(c);available=available.filter(x=>x!==c);
 }
 return chosen;
}
function medium(v,c){
 const r=rank(c),s=suit(c),t=v.trick;
 if(!t.length)return -r-(s==='spades'&&r>=12?20:0);
 const lead=suit(t[0].card),high=Math.max(...t.filter(x=>suit(x.card)===lead).map(x=>rank(x.card)));
 if(s!==lead)return 100+penalty(c)*12+r;
 if(r<high)return 70+r;
 const p=t.reduce((n,x)=>n+penalty(x.card),0)+penalty(c);
 return -r-p*8;
}
function hard(v,i,c,k){
 const t=v.trick,s=suit(c),r=rank(c),lead=t.length?suit(t[0].card):s;
 const others=t.length?Array.from({length:3-t.length},(_,j)=>(i+j+1)%4):[1,2,3].map(j=>(i+j)%4);
 const same=k.remaining.filter(x=>suit(x)===lead);
 const canFollow=others.filter(j=>!k.voids[j].has(lead));
 const high=t.length?Math.max(...t.filter(x=>suit(x.card)===lead).map(x=>rank(x.card))):0;
 const possibleHigher=same.filter(x=>rank(x)>r).length;
 const risk=s!==lead||r<high?0:canFollow.length===0||possibleHigher===0?1:1/(1+possibleHigher*canFollow.length/3);
 const currentPenalty=t.reduce((n,x)=>n+penalty(x.card),0)+penalty(c);
 const queenUnseen=k.remaining.includes(queen);
 const queenDanger=queenUnseen&&s===lead&&((lead==='spades'&&r>12)||others.some(j=>k.voids[j].has(lead)));
 const moonThreat=k.captured.findIndex((p,j)=>j!==i&&p>=12&&k.captured.every((q,l)=>l===j||q===0));
 const moonStop=moonThreat>=0&&currentPenalty>0&&risk===1?18:0;
 if(s!==lead)return 110+penalty(c)*15+r+(s==='spades'&&r>=12?12:0);
 if(r<high)return 85+r+penalty(c)*10;
 const futurePenalty=others.length*(lead==='hearts'?1:0.4);
 return 35-r/2-risk*(18+currentPenalty*6+futurePenalty*5+(queenDanger?65:0))+moonStop;
}
export function chooseComputerAction(view,seat,difficulty='medium',decisionSeed=0){
 validate(view,seat,difficulty,decisionSeed);
 const random=rng((decisionSeed^Math.imul(view.revision+1,0x9e3779b1)^seat)>>>0);
 if(view.phase==='pass'){
  if(view.passSubmitted[seat])return null;
  need(view.hand.length===13,'Invalid pass hand');
  return Object.freeze({type:'pass',revision:view.revision,cards:Object.freeze(passCards(view,difficulty,random))});
 }
 if(view.phase!=='play'||view.turn!==seat)return null;
 need(view.legalCards.length>0,'No legal computer move');
 const legal=sorted(view.legalCards);
 const k=difficulty==='hard'?publicKnowledge(view):null;
 const card=difficulty==='easy'?pick(legal,random):best(legal,c=>difficulty==='medium'?medium(view,c):hard(view,seat,c,k));
 return Object.freeze({type:'play',revision:view.revision,card});
}
// Scheduler boundary: host supplies current public projection and owns cancellation.
// No timers, network access, state mutation or implicit randomness inside the policy.
export function computerDecision({view,seat,difficulty,decisionSeed=0}){
 const action=chooseComputerAction(view,seat,difficulty,decisionSeed);
 return action===null?null:Object.freeze({seat,revision:view.revision,delayMs:COMPUTER_PACING_MS,action});
}
