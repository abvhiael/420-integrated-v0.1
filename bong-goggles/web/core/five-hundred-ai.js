// FH-04: computer decisions depend exclusively on the acting seat projection.
import {SUITS,RANKS,canonicalDeck,effectiveSuit,contractPoints,trickWinner} from './five-hundred-engine.js';
export const DIFFICULTIES=Object.freeze(['easy','medium','hard']);
const joker=c=>c.startsWith('joker-');
const rank=c=>c.split('-')[1];
const power=(c,trump)=>{if(c==='joker-black')return 32;if(c==='joker-red')return 31;const s=c.split('-')[0];if(trump!=='no-trump'&&rank(c)==='jack'&&effectiveSuit(c,trump)===trump)return s===trump?30:29;return 12-RANKS.indexOf(rank(c));};
const suit=(c,t)=>effectiveSuit(c,t);
const strain=c=>c==='nullo'?'no-trump':c.slice(c.indexOf('-')+1);
const partner=s=>(s+2)%4;
const sum=a=>a.reduce((n,x)=>n+x,0);
const clamp=(n,a,b)=>Math.max(a,Math.min(b,n));
const deck=canonicalDeck();
const valid=new Set(deck);
const compare=(a,b)=>a<b?-1:a>b?1:0;
const sorted=(xs,score)=>[...xs].sort((a,b)=>score(b)-score(a)||compare(typeof a==='string'?a:a.card+':'+a.nominate,typeof b==='string'?b:b.card+':'+b.nominate));
const randomChoice=(xs,rng)=>xs[Math.min(xs.length-1,Math.max(0,Math.floor(rng()*xs.length)))];
function check(v,d){if(!v||typeof v!=='object')throw Error('invalid computer projection');for(const k of ['hands','kitty','discards'])if(k in v)throw Error('private table supplied to computer');if(!DIFFICULTIES.includes(d)||!Number.isInteger(v.turn)||v.turn<0||v.turn>3||!Array.isArray(v.hand)||v.hand.some(c=>!valid.has(c))||new Set(v.hand).size!==v.hand.length)throw Error('invalid computer projection');}
function known(v,t){
 const played=new Set(),voids=Array.from({length:4},()=>new Set());
 for(const h of [...v.history,{lead:v.lead,plays:v.trick}])for(const p of h.plays){played.add(p.card);if(h.lead&&suit(p.card,t)!==h.lead)voids[p.seat].add(h.lead);}
 const own=new Set(v.hand),unseen=deck.filter(c=>!played.has(c)&&!own.has(c));
 return {played,voids,unseen};
}
function winners(hand,t){return sum(hand.map(c=>{const p=power(c,t),s=suit(c,t);if(joker(c))return .97;if(t!=='no-trump'&&s===t)return p>=29?.92:p>=11?.78:p>=9?.59:.35;return p===12?.78:p===11?.38:p===10?.17:.025;}));}
function estimate(hand,t,hard){
 const lengths=SUITS.map(s=>hand.filter(c=>suit(c,t)===s).length);
 let n=winners(hand,t)+2.25;
 if(t!=='no-trump'){const length=lengths[SUITS.indexOf(t)];n+=Math.max(0,length-3)*.34+lengths.filter((x,i)=>x===0&&SUITS[i]!==t).length*(length>=3?.33:0);}
 else n+=lengths.reduce((a,x)=>a+Math.max(0,x-3)*.13,0);
 if(hard)n+=hand.filter(c=>joker(c)).length*.12;
 return clamp(n,0,10);
}
function nulloRisk(hand){return sum(hand.map(c=>joker(c)?4:Math.max(0,power(c,'no-trump')-4)**1.35*.085))+SUITS.reduce((n,s)=>n+(hand.some(c=>suit(c,'no-trump')===s&&power(c,'no-trump')>8)&&!hand.some(c=>suit(c,'no-trump')===s&&power(c,'no-trump')<=5)?.7:0),0);}
function bid(v,d,rng){
 const legal=v.legalBids.filter(c=>c!=='pass');if(!legal.length)return 'pass';
 const hard=d==='hard',ally=v.bidder===partner(v.turn),ownTeam=v.turn%2,needs=1000-v.scores[ownTeam],oppNeeds=1000-v.scores[1-ownTeam];
 if(ally&&d!=='easy'&&v.contract&&contractPoints(v.contract)>=needs)return 'pass';
 const candidates=[];
 for(const c of legal){
  if(c==='nullo'){const risk=nulloRisk(v.hand);if(risk<(hard?2.3:d==='medium'?1.9:1.5)&&!ally)candidates.push({c,u:500*(1-Math.min(.65,risk*.11))});continue;}
  const n=Number(c.split('-')[0]),t=strain(c),e=estimate(v.hand,t,hard);
  const threshold=d==='easy'?.8:d==='medium'?.25:.05;
  if(e<n+threshold)continue;
  if(ally&&d!=='easy'&&v.contract&&e<n+1.05)continue;
  const prob=clamp(.59+(e-n)*.18,.52,.96),points=contractPoints(c);
  const utility=points*(2*prob-1)+(hard&&points>=needs?65*prob:0)-(hard&&points>=oppNeeds?45*(1-prob):0);
  candidates.push({c,u:utility});
 }
 if(!candidates.length)return 'pass';
 candidates.sort((a,b)=>b.u-a.u||contractPoints(a.c)-contractPoints(b.c));
 if(d==='easy')return randomChoice(candidates.slice(0,Math.min(3,candidates.length)),rng).c;
 return candidates[0].c;
}
function discard(v,d,n,rng){
 const t=v.trump,hand=[...v.hand];
 if(v.contract==='nullo')return sorted(hand,c=>joker(c)?100:power(c,'no-trump')*4+(hand.filter(x=>suit(x,t)===suit(c,t)).length===1?1:0)).slice(0,n);
 if(d==='easy'){const out=[];while(out.length<n){const pool=sorted(hand,c=>-power(c,t)-(suit(c,t)===t?18:0)).slice(0,Math.min(3,hand.length));const c=randomChoice(pool,rng);out.push(c);hand.splice(hand.indexOf(c),1);}return out;}
 const out=[];
 while(out.length<n){
  const score=c=>{const s=suit(c,t),p=power(c,t),length=hand.filter(x=>suit(x,t)===s).length;
   let keep=p+(joker(c)?90:t!=='no-trump'&&s===t?45:0);
   if(p===12)keep+=10;if(p===11&&length>=2)keep+=4;
   if(d==='hard'&&t!=='no-trump'&&s!==t&&length===1&&p<11)keep-=8;
   if(d==='hard'&&t==='no-trump'&&length>=4)keep+=2;
   return keep;};
  const c=sorted(hand,c=>-score(c))[0];out.push(c);hand.splice(hand.indexOf(c),1);
 }return out;
}
function play(v,d,rng){
 const choices=v.legalCards;if(!choices.length)throw Error('no legal computer card');
 const t=v.trump,seat=v.turn,nullo=v.contract==='nullo',isBidder=seat===v.bidder,ally=partner(seat),hard=d==='hard';
 const {voids,unseen}=hard?known(v,t):{voids:null,unseen:[]};
 const current=v.trick.length?trickWinner(v.trick,t,v.lead):-1;
 const last=v.trick.length===(v.inactive<0?3:2);
 const remaining=[];for(let i=1;remaining.length<(v.inactive<0?4:3)-v.trick.length-1&&i<=3;i++){const s=(seat+i)%4;if(s!==v.inactive)remaining.push(s);}
 const cost=c=>power(c,t)+(joker(c)?10:t!=='no-trump'&&suit(c,t)===t?5:0);
 const rate=x=>{
  const c=x.card,s=suit(c,t),lead=v.lead||x.nominate||s,winning=trickWinner([...v.trick,{seat,card:c,nominate:x.nominate}],t,lead)===seat,p=cost(c),trump=t!=='no-trump'&&s===t;
  if(nullo){
   if(isBidder){if(v.trick.length)return (winning?-100:100)+(winning?-p:p);return -p*5+(hard&&s&&v.hand.filter(y=>suit(y,t)===s).length>1?2:0);}
   if(v.trick.length){const bidderPlayed=v.trick.some(y=>y.seat===v.bidder);if(bidderPlayed&&current===v.bidder)return (winning?-100:100)+p;if(bidderPlayed)return -p;return (winning?-12:12)-p;}
   return -p*3+(hard&&s&&voids[v.bidder].has(s)?-12:0);
  }
  if(v.trick.length){
   if(current===ally){
    if(last)return -p+(winning?-40:20);
    if(!hard)return -p+(winning?-5:12);
    const higher=unseen.filter(y=>{try{return trickWinner([...v.trick,{seat:remaining[0]??seat,card:y}],t,lead)!==ally;}catch{return false;}}).length;
    return (winning&&higher>5?12:winning?-20:15)-p*.65;
   }
   if(!winning)return -p+(s!==lead&&!trump?2:0);
   if(last)return 65-p;
   const higher=hard?unseen.filter(y=>(suit(y,t)===s||joker(y)||t!=='no-trump'&&suit(y,t)===t)&&trickWinner([{seat,card:c},{seat:remaining[0]??ally,card:y}],t,lead)!==seat).length:0;
   return 48-p*.65-(hard?Math.min(18,higher*2.5):0);
  }
  let value=power(c,t)*.8;
  if(trump)value+=(seat%2===v.bidder%2?7:-4);
  if(joker(c)&&v.history.length<3)value-=8;
  const length=v.hand.filter(y=>suit(y,t)===s).length;
  if(!trump&&!joker(c)&&length===1)value+=2;
  if(hard){
   const higher=unseen.filter(y=>suit(y,t)===lead&&power(y,t)>power(c,t)).length;
   value+=higher===0?16:-higher*1.6;
   if(!trump&&t!=='no-trump')value-=remaining.filter(i=>i%2!==seat%2&&voids[i].has(lead)).length*12;
   if(v.bidder%2!==seat%2&&trump)value-=4;
   if(x.nominate)value+=v.hand.filter(y=>suit(y,t)===lead).length*.8;
  }
  return value;
 };
 const ranked=sorted(choices,rate);return d==='easy'?randomChoice(ranked.slice(0,Math.min(3,ranked.length)),rng):ranked[0];
}
export function chooseComputerCommand(v,d='medium',rng=Math.random){
 check(v,d);const base={version:v.version,seat:v.turn};
 switch(v.phase){
 case 'bidding':return {...base,kind:'bid',contract:bid(v,d,rng)};
 case 'kitty-discard':return {...base,kind:'discard',cards:discard(v,d,6,rng)};
 case 'nullo-exchange':return {...base,kind:'exchange',card:sorted(v.hand,c=>-power(c,'no-trump'))[0]};
 case 'nullo-discard':return {...base,kind:'discard',cards:discard(v,d,1,rng)};
 case 'playing':return {...base,kind:'play',...play(v,d,rng)};
 case 'hand-complete':return {...base,kind:'advance'};
 default:throw Error('no computer command for '+v.phase);
 }
}
