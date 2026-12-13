// RS-4: deterministic decision policy; never receives live randomness or produces roll values.
import {CATEGORIES,FORMATS,rawScore,scoringOptions,columnTotal} from './rollin-stoned-engine.js';
export const DIFFICULTIES=Object.freeze(['easy','medium','hard']);
const need=(x,m)=>{if(!x)throw Error(m);};
const sum=a=>a.reduce((a,b)=>a+b,0);
const baseline=[3,6,9,12,15,18,18,12,15,20,18,22,10];
const weights=[1,5,10,10,5,1];
const histogram=d=>Array.from({length:6},(_,i)=>d.filter(x=>x===i+1).length);
const key=c=>c.join('');
// Enumerate multinomial outcomes once; immutable small table, at most 252 outcomes per roll.
const distributions=Array.from({length:6},(_,n)=>{
 const list=[];function walk(c,left,ways){if(c.length===5){const a=[...c,left];let f=1;for(let k=2;k<=n;k++)f*=k;for(const v of a)for(let k=2;k<=v;k++)f/=k;list.push({c:a,p:f/6**n});return;}for(let i=0;i<=left;i++)walk([...c,i],left-i,ways);}
 walk([],n,1);return list;
});
function masks(c){const out=[];function walk(a,i){if(i===6){out.push(a);return;}for(let n=0;n<=c[i];n++)walk([...a,n],i+1);}walk([],0);return out.filter(a=>sum(a)<5);}
function diceFrom(c){return c.flatMap((n,i)=>Array(n).fill(i+1));}
function utility(state,option,level){
 const col=state.cards[state.turn][option.column],i=CATEGORIES.indexOf(option.category),mult=option.column+1;
 const value=option.score+option.repeatBonus;
 if(level==='easy')return value;
 // Opportunity cost protects valuable empty categories and high-multiplier columns.
 let u=value-baseline[i]*(level==='hard'?1:0.65);
 if(i<6){
  const upper=columnTotal(col).upper;
  const remaining=col.cells.slice(0,6).reduce((s,v,j)=>s+(v===null&&j!==i?3*(j+1):0),0);
  const oldGap=63-upper,afterGap=oldGap-option.score;
  if(oldGap>0){
   if(afterGap<=0)u+=35;
   else if(level==='hard')u+=Math.max(-18,Math.min(18,(option.score-3*(i+1))*0.9+(remaining-afterGap)*0.18));
   else u+=option.score*0.18;
  }
 }
 if(i===12&&option.score===50)u+=level==='hard'?12:5;
 return u*mult;
}
function bestScore(s,level){
 let best=null,v=-Infinity;for(const o of scoringOptions(s,s.turn)){const u=utility(s,o,level);if(u>v){v=u;best=o;}}
 return {option:best,value:v};
}
// Search uses only the active player's current scorecard and hypothetical dice histograms.
// Medium looks one roll ahead over selected retention candidates. Hard uses all legal
// retention histograms and two-roll dynamic programming, bounded by 252 states per depth.
export function planBot(state,seat,difficulty){
 need(DIFFICULTIES.includes(difficulty),'Invalid difficulty');
 need(state?.phase==='active'&&seat===state.turn,'Unauthorized bot seat');
 if(!state.rolls)return {type:'roll',revision:state.revision};
 const level=difficulty,now=bestScore(state,level);
 need(now.option,'No legal score');
 const score=()=>({type:'score',revision:state.revision,column:now.option.column,category:now.option.category});
 if(state.rolls===3)return score();
 const c=histogram(state.dice);
 let target=null;
 if(level==='easy'){
  // Weak fixed policy: keep the most common face, settle early on a made category.
  if(now.option.score>=20)return score();
  let i=0;for(let j=1;j<6;j++)if(c[j]>c[i])i=j;
  target=c.map((n,j)=>i===j?n:0);
  if(sum(target)===5)return score();
 }else{
  const cache=new Map(),scoreCache=new Map(),retentionCache=new Map();
  const terminal=h=>{const k=key(h);if(!scoreCache.has(k))scoreCache.set(k,bestScore({...state,dice:diceFrom(h)},level).value);return scoreCache.get(k);};
  const candidates=h=>{
   const all=masks(h);
   if(level==='hard')return all;
   return all.filter(a=>sum(a)===0||a.filter(Boolean).length===1||a.every(n=>n<=1)&&sum(a)>=3);
  };
  function expected(keep,depth){
   const k=depth+':'+key(keep);if(retentionCache.has(k))return retentionCache.get(k);
   let v=0;for(const {c:add,p} of distributions[5-sum(keep)])v+=p*value(keep.map((n,i)=>n+add[i]),depth);
   retentionCache.set(k,v);return v;
  }
  function value(h,depth){
   const k=depth+':'+key(h);if(cache.has(k))return cache.get(k);
   let v=terminal(h);if(depth>0)for(const keep of candidates(h))v=Math.max(v,expected(keep,depth-1));
   cache.set(k,v);return v;
  }
  const depth=level==='hard'?3-state.rolls:1;let v=now.value;
  for(const keep of candidates(c)){const e=expected(keep,depth-1);if(e>v+0.000001){v=e;target=keep;}}
  if(!target)return score();
 }
 // Convert count target to stable indices, favoring already held equal dice.
 const desired=Array(5).fill(false),remaining=[...target];
 const order=[0,1,2,3,4].sort((a,b)=>Number(state.held[b])-Number(state.held[a])||a-b);
 for(const i of order){const f=state.dice[i]-1;if(remaining[f]>0){desired[i]=true;remaining[f]--;}}
 for(let i=0;i<5;i++)if(desired[i]!==state.held[i])return {type:'hold',revision:state.revision,index:i,held:desired[i]};
 return {type:'roll',revision:state.revision};
}
