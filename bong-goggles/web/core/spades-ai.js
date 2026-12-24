// SP-5 — seat-local computer strategy. No storage, match controller, network, or hidden hands.
import {canonicalDeck,SUITS,RANKS,isCardId} from './spades-deck.js';
import {legalCards,trickWinner} from './spades-trick.js';
import {scorePartnership} from './spades-score.js';
export const SPADES_DIFFICULTIES=Object.freeze(['easy','medium','hard']);
export const SPADES_AI_LIMITS=Object.freeze({worlds:6,maxCandidates:14,maxRolloutPlays:13*4*14*6,allocationAttempts:6});
const suit=c=>c.split('-')[0],rank=c=>RANKS.indexOf(c.split('-')[1]),team=s=>s%2,partner=s=>(s+2)%4;
const sum=a=>a.reduce((x,y)=>x+y,0),clamp=(x,l,h)=>Math.max(l,Math.min(h,x));
const validSeat=s=>Number.isInteger(s)&&s>=0&&s<4;
const weight=(c,led)=>(suit(c)==='spades'?200:suit(c)===led?100:0)+rank(c);
const winning=(plays)=>plays.reduce((a,b)=>weight(a.card,suit(plays[0].card))>=weight(b.card,suit(plays[0].card))?a:b);
const byRank=(a,b)=>rank(a)-rank(b)||SUITS.indexOf(suit(a))-SUITS.indexOf(suit(b));
const positive=(b,t,i)=>[i,i+2].reduce((n,s)=>n+(b[s]>0?t[s]:0),0);
const contract=(b,i)=>(b[i]??0)+(b[i+2]??0);
const choice=(a,f)=>a.reduce((best,c)=>f(c)>f(best)?c:best);
function copyPlays(ps){return ps.map(p=>({seat:p.seat,card:p.card}));}
// Whitelist only own hand, legal choices, public play/bid history, scores and counts.
// Deliberately omit every other field, including any injected private hand or deal.
export function spadesAIInput(v,seat){
 const a=v?.active;if(!validSeat(seat)||!a||a.turn!==seat||!['bidding','playing'].includes(v.phase))throw Error('Invalid computer turn');
 const hand=[...a.hand],bids=[...a.bids],counts=[...a.handCounts],scores=[...v.scores],bags=[...v.bags];
 if(hand.length>13||!hand.every(isCardId)||new Set(hand).size!==hand.length||counts.length!==4||counts.some(n=>!Number.isInteger(n)||n<0||n>13)||counts[seat]!==hand.length||bids.length!==4||bids.some(n=>n!==null&&(!Number.isInteger(n)||n<0||n>13))||scores.length!==2||!scores.every(Number.isSafeInteger)||bags.length!==2||bags.some(n=>!Number.isInteger(n)||n<0||n>9))throw Error('Invalid AI projection');
 const current=copyPlays(a.current??[]),tricks=(a.tricks??[]).map(t=>({winner:t.winner,plays:copyPlays(t.plays)})),taken=[...(a.taken??[0,0,0,0])];
 const seen=[...tricks.flatMap(t=>t.plays),...current];
 if(tricks.length>12||current.length>3||tricks.some(t=>t.plays.length!==4||!validSeat(t.winner))||seen.some(p=>!validSeat(p.seat)||!isCardId(p.card))||new Set([...hand,...seen.map(p=>p.card)]).size!==hand.length+seen.length||sum(counts)+seen.length!==52||taken.length!==4||sum(taken)!==tricks.length)throw Error('Invalid AI public history');
 const legal=v.phase==='bidding'?[...a.legalBids]:[...a.legalPlays];
 if(!legal.length||new Set(legal).size!==legal.length|| (v.phase==='bidding'?legal.some(n=>!Number.isInteger(n)||n<0||n>13):legal.some(c=>!hand.includes(c))))throw Error('Invalid AI legal choices');
 return {seat,phase:v.phase,hand,bids,counts,scores,bags,taken,current,tricks,broken:a.broken===true,firstSeat:a.firstSeat,legal};
}
export function spadesPublicKnowledge(x){
 const played=new Set(),voids=Array.from({length:4},()=>new Set());
 for(const ps of [...x.tricks.map(t=>t.plays),x.current]){
  if(!ps.length)continue;
  const led=suit(ps[0].card);
  for(const p of ps){played.add(p.card);if(suit(p.card)!==led)voids[p.seat].add(led);}
 }
 const own=new Set(x.hand),unseen=canonicalDeck().filter(c=>!played.has(c)&&!own.has(c));
 return {played,voids,unseen,remainingTrumps:unseen.filter(c=>suit(c)==='spades').length};
}
function estimate(hand){
 let strength=0,risk=0;
 for(const s of SUITS){
  const rs=hand.filter(c=>suit(c)===s).map(rank).sort((a,b)=>b-a),n=rs.length;
  if(s==='spades'){
   strength+=rs.reduce((v,r,i)=>v+(r>=10?1:r>=7?.72:.42)+(i>=3?.12:0),0);
   risk+=rs.reduce((v,r)=>v+(r>=10?2.5:r>=7?1.1:.3),0)+Math.max(0,n-2)*.5;
  }else{
   strength+=rs.reduce((v,r,i)=>v+(r===12?1:r===11?(rs[0]===12?.9:.68):r===10?(n>=3?.38:.2):r===9?.13:0),0);
   if(n===0)strength+=.42;else if(n===1&&rs[0]<10)strength+=.22;
   risk+=rs.reduce((v,r,i)=>v+(r===12?3:r===11?1.5:r===10?.7:r>=8?.22:0)*(i===0?1:.55),0);
  }
 }
 return {strength:clamp(strength,0,13),risk};
}
function bidMedium(x){
 const e=estimate(x.hand),p=x.bids[partner(x.seat)],opp=contract(x.bids,1-team(x.seat)),mine=team(x.seat);
 const behind=x.scores[1-mine]-x.scores[mine],nilLimit=p>0?1.55:1.1;
 if(e.risk<nilLimit+(behind>120?.45:0)&&e.strength<1.9)return 0;
 let bid=Math.floor(e.strength*.87+.15+(behind>100?.15:0)-(p===0?.15:0));
 if(x.bags[mine]>=8)bid=Math.round(e.strength*.88);
 if(opp>=10&&e.strength>=3.7)bid=Math.max(bid,3);
 return clamp(bid,1,13);
}
function easy(x){
 if(x.phase==='bidding'){
  const e=x.hand.reduce((n,c)=>n+(rank(c)===12?1:rank(c)===11?.65:suit(c)==='spades'?.48:0),0);
  return e<.45&&x.hand.every(c=>rank(c)<9)?0:clamp(Math.round(e),1,13);
 }
 const legal=[...x.legal].sort(byRank);
 if(x.bids[x.seat]===0)return x.current.length?legal.filter(c=>winning([...x.current,{seat:x.seat,card:c}]).seat!==x.seat).at(-1)??legal[0]:legal[0];
 if(!x.current.length)return legal.at(-1);
 const best=winning(x.current);
 return team(best.seat)!==team(x.seat)?legal.find(c=>weight(c,suit(x.current[0].card))>weight(best.card,suit(x.current[0].card)))??legal[0]:legal[0];
}
function policy(x,k){
 const seat=x.seat,mine=team(seat),p=partner(seat),b=x.bids,t=x.taken,legal=[...x.legal].sort(byRank),cur=x.current;
 if(legal.length===1)return legal[0];
 const need=Math.max(0,contract(b,mine)-positive(b,t,mine)),oppNeed=Math.max(0,contract(b,1-mine)-positive(b,t,1-mine)),remaining=13-sum(t);
 const pNil=b[p]===0&&t[p]===0,ownNil=b[seat]===0&&t[seat]===0,oppNil=[1-mine,3-mine].filter(s=>b[s]===0&&t[s]===0);
 const setChance=oppNeed>0&&oppNeed>=remaining-need-2,bagRisk=x.bags[mine]>=7;
 const best=cur.length?winning(cur):null,led=cur.length?suit(cur[0].card):null;
 const later=Array.from({length:3-cur.length},(_,i)=>(seat+i+1)%4);
 const isTop=c=>!k.unseen.some(a=>suit(a)===suit(c)&&rank(a)>rank(c));
 return choice(legal,c=>{
  const r=rank(c),s=suit(c),trump=s==='spades',win=!best||weight(c,led)>weight(best.card,led);
  const danger=trump?1.8:0,save=r*.19+danger;
  if(ownNil){
   if(cur.length&&!win)return r*1.25+danger;
   if(!cur.length)return -r*1.25-danger-(isTop(c)?7:0);
   return -30-r*.7-danger+(later.some(i=>team(i)!==mine)?1:0);
  }
  let value=-save;
  if(cur.length){
   if(win){
    const partnerWinning=best.seat===p;
    value+=need>0?22: setChance?12:bagRisk?-15:-3;
    if(partnerWinning&&!pNil)value-=need>0?21:15;
    if(pNil&&best.seat===p)value+=26;
    if(oppNil.includes(best.seat)&&!need)value-=19;
    if(later.length&&k.unseen.some(a=>suit(a)===s&&rank(a)>r))value-=2;
    if(trump&&suit(best.card)!=='spades'&&need===0)value-=3;
   }else{
    if(best.seat===p&&pNil)value-=30;
    if(oppNil.includes(best.seat))value+=15;
    if(need===0&&team(best.seat)!==mine)value+=3;
    if(s!==led&&s!=='spades')value+=need===0?r*.55:r*.08;
   }
  }else{
   if(need>0||setChance){
    value+=(isTop(c)?15:0)+r*.45;
    if(trump&&k.remainingTrumps>0&&x.hand.filter(a=>suit(a)==='spades').length>=3)value+=isTop(c)?4:-2;
    if(!trump&&k.voids.some((v,i)=>team(i)!==mine&&v.has(s))&&k.remainingTrumps)value-=5;
   }else value-=r*.65+(isTop(c)?4:0);
   if(pNil)value+=r*.45+(trump?2:0);
   if(oppNil.length&&need===0)value-=r*.35;
  }
  return value;
 });
}
function seedFor(x){let h=2166136261;for(const c of JSON.stringify(x)){h=Math.imul(h^c.charCodeAt(0),16777619);}return h>>>0||1;}
function rng(seed){let s=seed>>>0||1;return ()=>{s^=s<<13;s^=s>>>17;s^=s<<5;return (s>>>0)/4294967296;};}
function shuffle(a,r){for(let i=a.length-1;i>0;i--){const j=Math.floor(r()*(i+1));[a[i],a[j]]=[a[j],a[i]];}return a;}
// Sample complete hypothetical assignments with capacity-constrained augmenting
// paths. All worlds honor observed void suits, public cards and exact hand counts.
// Bias slot ordering using public bids and card strength; no actual concealed cards.
function sample(x,k,r){
 const slots=[];for(let i=0;i<4;i++)if(i!==x.seat)for(let j=0;j<x.counts[i];j++)slots.push(i);
 if(slots.length!==k.unseen.length)return null;
 const cards=shuffle([...k.unseen],r).sort((a,b)=>slots.filter(i=>!k.voids[i].has(suit(a))).length-slots.filter(i=>!k.voids[i].has(suit(b))).length);
 const assignment=Array(slots.length).fill(null);
 const options=new Map(cards.map(c=>[c,shuffle(slots.map((s,i)=>i).filter(i=>!k.voids[slots[i]].has(suit(c))),r).map(i=>({i,priority:r()+((x.bids[slots[i]]??3)-3)*((rank(c)-6)/12)*.14})).sort((a,b)=>b.priority-a.priority).map(z=>z.i)]));
 function place(c,visited){
  for(const i of options.get(c)){
   if(visited.has(i))continue;visited.add(i);
   if(assignment[i]===null||place(assignment[i],visited)){assignment[i]=c;return true;}
  }return false;
 }
 for(const c of cards)if(!place(c,new Set()))return null;
 const hands=Array.from({length:4},()=>[]);hands[x.seat]=[...x.hand];
 assignment.forEach((c,i)=>hands[slots[i]].push(c));return hands;
}
// Rollout policy is cheaper than the live medium strategy; final utility always
// uses the canonical scoring function. Each candidate sees identical worlds.
function rollout(x,hands,bids,first,budget){
 const h=hands.map(a=>[...a]),taken=[...x.taken];let cur=copyPlays(x.current),broken=x.broken,turn=x.phase==='bidding'?x.firstSeat:x.seat,initial=true;
 while(sum(h.map(a=>a.length))){
  if(++budget.plays>SPADES_AI_LIMITS.maxRolloutPlays)throw Error('AI rollout budget exceeded');
  const legal=legalCards(h[turn],cur.length?suit(cur[0].card):null,broken).sort(byRank);
  if(!legal.length)throw Error('Invalid sampled world');
  const p=partner(turn),mine=team(turn),need=contract(bids,mine)>positive(bids,taken,mine),best=cur.length?winning(cur):null,oppNeed=contract(bids,1-mine)-positive(bids,taken,1-mine),remaining=13-sum(taken),set=oppNeed>0&&oppNeed>=remaining-(need?2:0)-2;
  const wins=c=>!best||weight(c,suit(cur[0].card))>weight(best.card,suit(cur[0].card));
  let c;
  if(initial&&x.phase==='playing'){c=first;if(!legal.includes(c))throw Error('Illegal sampled candidate');}
  else if(bids[turn]===0&&taken[turn]===0)c=cur.length?legal.filter(a=>!wins(a)).at(-1)??legal[0]:legal[0];
  else if(best?.seat===p&&bids[p]===0&&taken[p]===0)c=legal.find(wins)??legal[0];
  else if(best&&team(best.seat)!==mine&&(need||set))c=legal.find(wins)??legal[0];
  else if(!cur.length)c=need||set?legal.at(-1):legal[0];
  else if(need)c=legal.filter(a=>!wins(a))[0]??legal[0];
  else c=legal.filter(a=>!wins(a)).at(-1)??legal[0];
  initial=false;h[turn].splice(h[turn].indexOf(c),1);cur.push({seat:turn,card:c});broken ||= suit(c)==='spades';
  if(cur.length===4){turn=cur[trickWinner(cur.map(p=>p.card))].seat;taken[turn]++;cur=[];}else turn=(turn+1)%4;
 }
 if(cur.length||sum(taken)!==13)throw Error('Incomplete sampled hand');
 return taken;
}
function utility(x,b,t){
 const result=[0,1].map(i=>scorePartnership([b[i],b[i+2]],[t[i],t[i+2]],x.bags[i]));
 const mine=team(x.seat),opp=1-mine,scores=result.map((a,i)=>x.scores[i]+a.delta);
 let value=result[mine].delta-result[opp].delta*.85-(result[mine].newBags-result[opp].newBags)*2.5;
 if(scores[mine]>=500&&scores[mine]>scores[opp])value+=350;
 if(scores[opp]>=500&&scores[opp]>scores[mine])value-=350;
 return value;
}
export function decideSpadesAI(input,level='medium'){
 if(!SPADES_DIFFICULTIES.includes(level))throw Error('Unknown Spades difficulty');
 const x=input,k=spadesPublicKnowledge(x);let value,worlds=0,budget={plays:0};
 if(level==='easy')value=easy(x);
 else if(level==='medium')value=x.phase==='bidding'?bidMedium(x):policy(x,k);
 else{
  const r=rng(seedFor(x)),samples=[];
  for(let i=0;i<SPADES_AI_LIMITS.allocationAttempts;i++){const a=sample(x,k,r);if(a)samples.push(a);}
  worlds=samples.length;
  const fallback=x.phase==='bidding'?bidMedium(x):policy(x,k);
  if(!worlds)value=fallback;
  else{
   const candidates=x.phase==='bidding'?[...new Set([0,1,clamp(fallback-1,1,13),clamp(fallback,1,13),clamp(fallback+1,1,13),clamp(fallback+2,1,13)])].filter(n=>x.legal.includes(n)):x.legal;
   const totals=new Map(candidates.map(c=>[c,0])),worst=new Map(candidates.map(c=>[c,Infinity]));
   for(const world of samples){
    const bids=x.bids.map((b,i)=>b??clamp(Math.floor(estimate(world[i]).strength*.87+.15),1,13));
    for(const c of candidates){
     const b=[...bids];if(x.phase==='bidding')b[x.seat]=c;
     const t=rollout(x,world,b,c,budget),u=utility(x,b,t);totals.set(c,totals.get(c)+u);worst.set(c,Math.min(worst.get(c),u));
    }
   }
   value=choice(candidates,c=>totals.get(c)+worlds*.20*worst.get(c)+(c===fallback?.001:0));
  }
 }
 if(!x.legal.includes(value))throw Error('AI returned illegal choice');
 return {command:x.phase==='bidding'?{type:'bid',seat:x.seat,bid:value}:{type:'play',seat:x.seat,card:value},diagnostics:{level,worlds,rolloutPlays:budget.plays}};
}
