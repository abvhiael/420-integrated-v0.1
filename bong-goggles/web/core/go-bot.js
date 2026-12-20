// GO-4 deterministic bounded beam search over canonical GO-3 legal placements.
// Heuristics are not Article 7 adjudication.
import {placement,group,article7ScoringReview} from './go-engine.js';
import {GO_BOT_LEVELS} from './go-bot-config.js';
export {GO_BOT_LEVELS,GO_BOT_PACE} from './go-bot-config.js';
const N=361,other=c=>3-c,xy=p=>[p%19,Math.floor(p/19)];
const adj=Array.from({length:N},(_,p)=>[p%19?p-1:-1,p%19<18?p+1:-1,p>=19?p-19:-1,p<342?p+19:-1].filter(q=>q>=0));
const around=Array.from({length:N},(_,p)=>{const [x,y]=xy(p),a=[];for(let dy=-4;dy<=4;dy++)for(let dx=-4;dx<=4;dx++){const d=Math.abs(dx)+Math.abs(dy);if(d&&d<=4&&x+dx>=0&&x+dx<19&&y+dy>=0&&y+dy<19)a.push([p+dy*19+dx,d])}return a});
function mix(seed,p){let x=(seed^Math.imul(p+1,0x9e3779b1))>>>0;x=Math.imul(x^(x>>>16),0x85ebca6b);x=Math.imul(x^(x>>>13),0xc2b2ae35);return (x^(x>>>16))>>>0}
function analyze(b){const ids=new Int16Array(N).fill(-1),groups=[],owner=new Int8Array(N),seen=new Uint8Array(N);
 for(let p=0;p<N;p++)if(b[p]&&ids[p]<0){const g=group(b,p);g.color=b[p];for(const q of g.stones)ids[q]=groups.length;groups.push(g)}
 for(let p=0;p<N;p++){if(b[p]||seen[p])continue;const q=[p];seen[p]=1;let mask=0;for(const x of q)for(const n of adj[x]){if(b[n])mask|=1<<b[n];else if(!seen[n]){seen[n]=1;q.push(n)}}if(q.length<=24&&(mask===2||mask===4))for(const x of q)owner[x]=mask===2?1:2}return {ids,groups,owner}}
function position(b,c,p,ko,info,level,revision,seed){
 let a;try{a=placement({board:b,turn:c,ko},p)}catch{return null}
 const g=group(a.board,p),seen=new Set();let saved=0,threat=0,links=0,own=0,enemy=0,near=5;
 for(const n of adj[p]){const id=info.ids[n];if(id<0||seen.has(id))continue;seen.add(id);const old=info.groups[id];if(old.color===c){links++;if(old.liberties.length===1)saved+=old.stones.length}else if(a.board[n]===other(c)){const v=group(a.board,n);if(v.liberties.length===1)threat+=v.stones.length}}
 for(const [n,d] of around[p])if(b[n]){near=Math.min(near,d);if(b[n]===c)own+=5-d;else enemy+=5-d}
 const [x,y]=xy(p),edge=Math.min(x,18-x,y,18-y),edge2=Math.max(Math.min(x,18-x),Math.min(y,18-y));
 let value=4+Math.min(g.liberties.length,5)*1.5+a.removed.length*(level==='easy'?17:33)+saved*(level==='easy'?7:23)+threat*(level==='easy'?2:8)+Math.max(0,links-1)*5;
 if(g.liberties.length===1)value-=18+g.stones.length*(level==='easy'?4:10);
 if(g.liberties.length===2&&level!=='easy')value-=2+g.stones.length*0.7;
 if(revision<50){value+=Math.max(0,10-Math.abs(edge-3)*3)+Math.max(0,5-Math.abs(edge2-3)*2);value+=near>=3?8:-2*(3-near)}
 else{value+=Math.min(8,enemy)*0.65;if(own>enemy+5)value-=Math.min(18,(own-enemy)*0.9);if(near===5)value+=2}
 if(info.owner[p]===c&&!a.removed.length&&!saved)value-=40;
 if(adj[p].every(n=>b[n]===c)&&!a.removed.length&&!saved)value-=60;
 if(revision>155&&!a.removed.length&&!saved&&!threat){value-=revision>300?14:8;if(own>enemy+2)value-=6}
 value+=level==='easy'?(mix(seed,p)%13)-6:(mix(seed,p)%1000)/10000;
 return {p,a,value,tactical:a.removed.length+saved+threat};
}
function replies(b,c,ko,focus,info,limit,revision,level,seed){
 const points=new Set(),urgent=new Set();for(const g of info.groups)if(g.liberties.length===1){points.add(g.liberties[0]);urgent.add(g.liberties[0])}for(const [p,d] of around[focus])if(d<=2)points.add(p);
 const order=[...points].filter(p=>!b[p]&&p!==ko).sort((a,b)=>Number(urgent.has(b))-Number(urgent.has(a))||a-b).slice(0,limit);
 return order.map(p=>position(b,c,p,ko,info,level,revision,seed)).filter(Boolean).sort((a,b)=>b.value-a.value||a.p-b.p);
}
// Local forcing ladder reader. A result is only a tactical heuristic,
// never an Article 7 verdict. Escape to three liberties, ko uncertainty,
// repetition or exhaustion ends the reading conservatively.
export function readGoLadder(b,target,color,turn,ko,depth,budget){
 if(b[target]!==color)return true;const g=group(b,target);if(g.liberties.length>2||depth<=0||budget.used>=budget.limit)return false;
 const points=new Set(g.liberties);
 if(turn===color)for(const s of g.stones)for(const n of adj[s])if(b[n]===other(color)){const enemy=group(b,n);if(enemy.liberties.length===1)points.add(enemy.liberties[0])}
 let legal=false;
 for(const p of [...points].sort((a,b)=>a-b)){
  if(budget.used>=budget.limit)return false;budget.used++;
  let a;try{a=placement({board:b,turn,ko},p)}catch{continue}legal=true;
  if(a.ko>=0)return false;
  const capture=readGoLadder(a.board,target,color,other(turn),a.ko,depth-1,budget);
  if(turn!==color&&capture)return true;if(turn===color&&!capture)return false;
 }
 if(turn!==color)return false;
 if(!legal)return readGoLadder(b,target,color,other(turn),-1,depth-1,budget);
 return true;
}
function ladderValue(x,c,level,budget){
 let value=0,depth=level==='hard'?10:6;const b=x.a.board,g=group(b,x.p),seen=new Set();
 if(g.liberties.length<=2&&readGoLadder(b,x.p,c,other(c),x.a.ko,depth,budget))value-=20+g.stones.length*20;
 for(const n of adj[x.p])if(b[n]===other(c)&&!seen.has(n)){const enemy=group(b,n);for(const q of enemy.stones)seen.add(q);if(enemy.liberties.length===1&&readGoLadder(b,n,other(c),other(c),x.a.ko,depth,budget))value+=10+enemy.stones.length*15}
 return value;
}
export function chooseGoMove(view,level,seed=0){
 const cfg=GO_BOT_LEVELS[level];if(!cfg||!Array.isArray(view.board)||view.board.length!==N||!view.board.every(v=>v===0||v===1||v===2)||!Number.isInteger(view.turn)||view.turn<1||view.turn>2||view.phase!=='active')throw Error('Invalid Go AI position');
 const {board:b,turn:c,ko}=view,revision=view.revision??view.history?.length??0,rng=(seed^revision^c*7919)>>>0,info=analyze(b);let work=0;
 const root=[];for(let p=0;p<N;p++)if(!b[p]&&p!==ko){work++;const v=position(b,c,p,ko,info,level,revision,rng);if(v)root.push(v)}
 root.sort((a,b)=>b.value-a.value||a.p-b.p);let best=root[0],bestValue=-Infinity;const ladderBudget={used:0,limit:cfg.ladder};
 if(cfg.beam){for(const x of root.slice(0,cfg.beam)){
  const opp=replies(x.a.board,other(c),x.a.ko,x.p,analyze(x.a.board),cfg.reply,revision+1,level,rng);work+=cfg.reply;let value=x.value+ladderValue(x,c,level,ladderBudget);
  if(opp.length){let worst=0;for(const y of opp.slice(0,cfg.depth===3?2:1)){
   let reply=Math.max(0,y.value);if(cfg.depth===3){const counter=replies(y.a.board,c,y.a.ko,y.p,analyze(y.a.board),4,revision+2,level,rng);work+=4;if(counter.length)reply-=Math.max(0,counter[0].value)*0.55}worst=Math.max(worst,reply)
  }value-=worst*(level==='hard'?0.78:0.55)}
  if(value>bestValue){best=x;bestValue=value}
 }}else bestValue=best?.value??-Infinity;
 const threshold=revision<70?-10:revision<170?0:revision<300?6:revision<500?13:22;
 const pass=!best||(!best.tactical&&(best.value<=threshold||revision>=700));
 return {action:pass?{type:'pass',actor:c}:{type:'place',actor:c,point:best.p},work:work+ladderBudget.used};
}
export function chooseGoPhase(state,actor,level,seed=0){
 if(state.phase==='active')return chooseGoMove(state,level,seed).action;
 if(state.phase==='cycle')return state.accepted[actor-1]?null:{type:'noresult',actor};
 if(state.phase==='confirmation')return actor===state.confirmationTurn?{type:'confirm-pass',actor}:null;
 if(state.phase!=='scoring'||state.accepted[actor-1])return null;
 for(const v of article7ScoringReview(state))if(v.conflict){
  if(v.status==='dead')return {type:'dead',actor,point:v.point};
  if(state.seki.includes(v.point)||state.dead.includes(v.point))return {type:'seki',actor,point:v.point};
  return {type:'resume',actor};
 }return {type:'accept',actor};
}
