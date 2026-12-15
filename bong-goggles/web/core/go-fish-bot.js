// GF-4: policies consume only a seat's restricted observation and public events.
import {RANKS,DECK} from './go-fish-engine.js';
export const DIFFICULTIES=Object.freeze(['easy','medium','hard']);
export const MAX_EVENTS=256;
const need=(x,m)=>{if(!x)throw Error(m)};
const int=(x,a,b)=>Number.isSafeInteger(x)&&x>=a&&x<=b;
const rank=c=>c.split(':')[0];
const freeze=o=>{if(o&&typeof o==='object'&&!Object.isFrozen(o)){Object.values(o).forEach(freeze);Object.freeze(o)}return o};
const exact=(o,keys)=>o&&typeof o==='object'&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.hasOwn(o,k));
const validSeat=(i,n)=>int(i,0,n-1);
// Trusted adapter: never pass the original state, hidden cards, or seed to a policy.
export function observe(state,seat){
 need(state.phase==='active'&&state.turn===seat&&validSeat(seat,state.players),'Inactive policy seat');
 return freeze({version:1,game:state.game,revision:state.revision,seat,hand:[...state.hands[seat]],sizes:state.hands.map(h=>h.length),books:state.books.map(b=>[...b]),withdrawn:[...state.withdrawn],pondCount:state.pond.length});
}
// Only the publicly observable transfer count is exposed, never an unrevealed draw rank.
export function publicRequest(before,after,actor,action){
 need(action.type==='ask'&&before.turn===actor&&after.revision===before.revision+1,'Invalid public request');
 const count=before.hands[action.target].filter(c=>rank(c)===action.rank).length;
 return freeze({game:before.game,revision:after.revision,actor,target:action.target,rank:action.rank,count,matchedDraw:count===0&&before.pond.length>0&&rank(before.pond.at(-1))===action.rank,sizes:after.hands.map(h=>h.length),books:after.books.map(b=>[...b])});
}
export function remember(memory,event){
 need(Array.isArray(memory)&&memory.length<=MAX_EVENTS,'Invalid memory');
 const last=memory.at(-1);
 need(event&&(!last||event.revision>last.revision),'Nonmonotonic public event');
 return freeze([...memory.filter(e=>e.game===event.game),structuredClone(event)].slice(-MAX_EVENTS));
}
function validate(o,history){
 need(exact(o,['version','game','revision','seat','hand','sizes','books','withdrawn','pondCount'])&&o.version===1&&int(o.game,1,5)&&int(o.revision,0,Number.MAX_SAFE_INTEGER),'Invalid observation');
 need(Array.isArray(o.sizes)&&int(o.sizes.length,2,4)&&validSeat(o.seat,o.sizes.length)&&o.sizes.every(n=>int(n,0,52)),'Invalid sizes');
 const n=o.sizes.length;
 need(Array.isArray(o.hand)&&o.hand.length===o.sizes[o.seat]&&o.hand.length>0&&o.hand.every(c=>DECK.includes(c))&&new Set(o.hand).size===o.hand.length,'Invalid own hand');
 need(Array.isArray(o.books)&&o.books.length===n&&o.books.every(b=>Array.isArray(b)&&b.every(r=>RANKS.includes(r)))&&new Set(o.books.flat()).size===o.books.flat().length,'Invalid books');
 need(Array.isArray(o.withdrawn)&&o.withdrawn.length===n&&o.withdrawn.every(x=>typeof x==='boolean')&&!o.withdrawn[o.seat]&&int(o.pondCount,0,52)&&o.sizes.reduce((a,b)=>a+b,0)+4*o.books.flat().length+o.pondCount===52,'Invalid public counts');
 need(!o.hand.some(c=>o.books.flat().includes(rank(c))),'Booked card in hand');
 need(Array.isArray(history)&&history.length<=MAX_EVENTS,'Invalid history');
 let prev=-1;
 for(const e of history){
  need(exact(e,['game','revision','actor','target','rank','count','matchedDraw','sizes','books'])&&e.game===o.game&&int(e.revision,prev+1,o.revision)&&validSeat(e.actor,n)&&validSeat(e.target,n)&&e.actor!==e.target&&RANKS.includes(e.rank)&&int(e.count,0,3)&&typeof e.matchedDraw==='boolean'&&(!e.count||!e.matchedDraw),'Invalid public event');
  need(Array.isArray(e.sizes)&&e.sizes.length===n&&e.sizes.every(x=>int(x,0,52))&&Array.isArray(e.books)&&e.books.length===n&&e.books.every(b=>Array.isArray(b)&&b.length<=13&&b.every(r=>RANKS.includes(r))),'Invalid public event counts');
  prev=e.revision;
 }
}
function random(seed){
 need(int(seed,0,0xffffffff),'Invalid policy seed');
 let t=(seed+0x6D2B79F5)>>>0;t=Math.imul(t^(t>>>15),t|1);t^=t+Math.imul(t^(t>>>7),t|61);return ((t^(t>>>14))>>>0)/4294967296;
}
function candidates(o){
 return RANKS.filter(r=>o.hand.some(c=>rank(c)===r)).flatMap(r=>o.sizes.flatMap((n,t)=>t!==o.seat&&!o.withdrawn[t]&&n>0?[{target:t,rank:r}]:[]));
}
// Maintain rank-specific lower bounds and exclusions; unknown draws relax prior exclusions.
function model(o,history){
 const n=o.sizes.length,known=Array.from({length:n},()=>Array(13).fill(0)),absent=Array.from({length:n},()=>Array(13).fill(false));
 let previous=null;
 for(const e of history){
  const r=RANKS.indexOf(e.rank),a=e.actor,t=e.target;
  if(previous)for(let i=0;i<n;i++){
   // Any unexplained gain may be an unknown draw; a loss may be withdrawal.
   const expected=i===a?e.count:i===t?-e.count:0;
   const delta=e.sizes[i]-previous.sizes[i]+4*(e.books[i].length-previous.books[i].length);
   if(delta>expected)absent[i].fill(false);
   if(delta<expected){known[i].fill(0);absent[i].fill(false)}
  }
  if(!e.count&&!e.matchedDraw)absent[a].fill(false);
  known[a][r]=Math.min(4,Math.max(1,known[a][r])+e.count+Number(e.matchedDraw));absent[a][r]=false;
  known[t][r]=0;absent[t][r]=true;
  for(let i=0;i<n;i++){
   for(const b of e.books.flat()){const j=RANKS.indexOf(b);known[i][j]=0;absent[i][j]=true}
   if(!e.sizes[i]){known[i].fill(0);absent[i].fill(true)}
  }
  previous=e;
 }
 // Current counts can change outside requests (withdrawal, replenishment).
 if(previous)for(let i=0;i<n;i++)if(o.sizes[i]!==previous.sizes[i]){known[i].fill(0);absent[i].fill(false)}
 return {known,absent};
}
function choose(n,k){if(k<0||k>n)return 0;let v=1;for(let i=1;i<=k;i++)v=v*(n-i+1)/i;return v}
function hardScore(o,c,m){
 const r=RANKS.indexOf(c.rank),own=o.hand.filter(x=>rank(x)===c.rank).length;
 const remaining=4-own,targets=o.sizes.map((_,i)=>i).filter(i=>i!==o.seat&&!o.withdrawn[i]);
 const lower=targets.map(i=>Math.min(o.sizes[i],m.known[i][r],remaining));
 // Inconsistent stale lower bounds are conservatively discarded.
 if(lower.reduce((a,b)=>a+b,0)>remaining)lower.fill(0);
 const guaranteed=lower[targets.indexOf(c.target)],unknown=remaining-lower.reduce((a,b)=>a+b,0);
 const capacities=targets.map((i,k)=>m.absent[i][r]&&!lower[k]?0:Math.max(0,o.sizes[i]-lower[k]));
 let total=o.pondCount+capacities.reduce((a,b)=>a+b,0);
 let cap=capacities[targets.indexOf(c.target)];
 if(total<unknown){total=o.pondCount+targets.reduce((s,i,k)=>s+Math.max(0,o.sizes[i]-lower[k]),0);cap=Math.max(0,o.sizes[c.target]-guaranteed)}
 const denom=choose(total,unknown);let score=0;
 for(let x=0;x<=unknown;x++){
  const p=denom?choose(cap,x)*choose(total-cap,unknown-x)/denom:Number(x===0);
  const got=guaranteed+x;
  // Continued turn, completed book, cards acquired, and denial of an opponent's known rank.
  score+=p*(got>0?3+got*0.6+Number(own+got===4)*5:0);
 }
 return score+own*0.08;
}
export function planBot(observation,difficulty,history=[],seed=0){
 need(DIFFICULTIES.includes(difficulty),'Invalid difficulty');validate(observation,history);
 const o=observation,choices=candidates(o);need(choices.length>0,'No legal request');
 const rng=random(seed);
 let selected;
 if(difficulty==='easy')selected=choices[Math.floor(rng*choices.length)];
 else{
  const m=difficulty==='hard'?model(o,history):null;
  let best=-Infinity;const tied=[];
  for(const c of choices){
   const own=o.hand.filter(x=>rank(x)===c.rank).length;
   let score;
   if(m)score=hardScore(o,c,m);
   else{
    score=own*1.4+o.sizes[c.target]*0.08;
    for(const e of history.slice(-12)){
     if(e.rank!==c.rank)continue;
     if(e.actor===c.target)score+=1.4;
     if(e.target===c.target)score-=e.count?1:1.8;
    }
   }
   if(score>best+1e-9){best=score;tied.length=0;tied.push(c)}
   else if(Math.abs(score-best)<=1e-9)tied.push(c);
  }
  selected=tied[Math.floor(rng*tied.length)];
 }
 return freeze({type:'ask',revision:o.revision,...selected});
}
