// MJ-5: pure, seat-scoped strategy. No engine snapshot, unseen tiles or network.
import {FACES,CANNABIS,tile,INVENTORY} from './mahjong-wall.js';
import {scoreHand} from './mahjong-score.js';
export const DIFFICULTIES=Object.freeze(['easy','medium','hard']);
const fs=FACES.slice(0,34),index=new Map(fs.map((f,i)=>[f,i])),idx=id=>index.get(tile(id).face),terminal=i=>i>=27||i%9===0||i%9===8;
const counts=ids=>{const c=Array(34).fill(0);for(const id of ids)c[idx(id)]++;return c;};
const copy=c=>c.slice(),sum=a=>a.reduce((x,y)=>x+y,0);
const rng=seed=>{let x=(seed>>>0)||0x6d2b79f5;return()=>{x^=x<<13;x^=x>>>17;x^=x<<5;return (x>>>0)/4294967296;};};
export function fallbackAction(o){const a=o.actions;return (a.find(x=>x.kind==='mahjong')??a.find(x=>x.kind==='draw')??a.find(x=>x.kind==='pass')??a.find(x=>x.kind==='discard')??a[0])?.command??null;}
// Exact bounded block decomposition (standard, seven distinct pairs, thirteen orphans).
// The cache contains face counts only, capped per decision. No hidden state.
function block(c,suited,cache){
 const key=(suited?'s':'h')+c.join('');if(cache.has(key))return cache.get(key);
 const out=new Set();function visit(m,t,p){let i=c.findIndex(x=>x);if(i<0){out.add(m*100+t*10+p);return;}
  c[i]--;visit(m,t,p);c[i]++;
  if(c[i]>=3){c[i]-=3;visit(m+1,t,p);c[i]+=3;}
  if(c[i]>=2){c[i]-=2;visit(m,t+1,p);if(!p)visit(m,t,1);c[i]+=2;}
  if(suited)for(const d of [1,2])if(i+d<c.length&&c[i+d]){c[i]--;c[i+d]--;visit(m,t+1,p);c[i]++;c[i+d]++;}
  if(suited&&i+2<c.length&&c[i+1]&&c[i+2]){c[i]--;c[i+1]--;c[i+2]--;visit(m+1,t,p);c[i]++;c[i+1]++;c[i+2]++;}
 }
 visit(0,0,0);const list=[...out].map(n=>[Math.floor(n/100),Math.floor(n/10)%10,n%10]);if(cache.size<4096)cache.set(key,list);return list;
}
export function handDistance(c,open=0,cache=new Map()){
 let states=[[open,0,0]];for(let b=0;b<4;b++){const a=block(c.slice(b*9,b===3?34:b*9+9),b!==3,cache),next=new Set();for(const [m,t,p] of states)for(const [x,y,z] of a)if(m+x<=4&&p+z<=1)next.add((m+x)*100+Math.min(4,t+y)*10+p+z);states=[...next].map(n=>[Math.floor(n/100),Math.floor(n/10)%10,n%10]);}
 let d=Math.min(...states.map(([m,t,p])=>8-2*m-Math.min(t,4-m)-p));
 if(!open){const pairs=c.filter(n=>n>=2).length,distinct=c.filter(Boolean).length;d=Math.min(d,6-pairs+Math.max(0,7-distinct),13-c.filter((n,i)=>terminal(i)&&n>0).length-(c.some((n,i)=>terminal(i)&&n>=2)?1:0));}return d;
}
export function remainingFaces(o){const n=Array(34).fill(4);for(const id of o.hand)n[idx(id)]--;for(const p of o.players)for(const m of p.melds)for(const f of m.faces)n[index.get(f)]--;for(const d of o.discards)if(!d.claimed)n[index.get(d.face)]--;if(o.claim?.kind==='rob')n[index.get(o.claim.face)]--;return n.map(x=>Math.max(0,x));}
function value(c,i){let n=c[i]*2;if(i<27){for(const d of [-2,-1,1,2])if(i+d>=0&&i+d<27&&Math.floor(i/9)===Math.floor((i+d)/9))n+=c[i+d]*(Math.abs(d)===1?1.4:.6);}return n;}
function danger(o,i,left){let d=0;for(const p of o.players)if(p.seat!==o.seat){const recent=o.discards.filter(x=>x.seat===p.seat).slice(-8);if(recent.some(x=>x.face===fs[i]))continue;const open=p.melds.length;const suited=i<27?Math.floor(i/9):-1;const exposed=p.melds.flatMap(m=>m.faces).map(f=>index.get(f));const flush=exposed.length>=3&&exposed.every(x=>x>=27||Math.floor(x/9)===suited);d+=(.25+open*.3+(o.remaining<24?.55:0))*(left[i]>0?1:0)*(i>=27?.65:1)*(flush?1.7:1);if(i<27&&recent.some(x=>{const j=index.get(x.face);return j<27&&Math.floor(j/9)===suited&&Math.abs(j-i)===3;}))d-=.12;}return Math.max(0,d);}
function potential(o,c,melds){const own=c.slice();for(const m of melds)for(const id of m.ids)own[idx(id)]++;const suit=[sum(own.slice(0,9)),sum(own.slice(9,18)),sum(own.slice(18,27))],hon=sum(own.slice(27));const bonus=o.bonuses.filter(id=>CANNABIS.includes(tile(id).face)).length;let v=Math.max(...suit)+hon*.55;v+=own.slice(31).filter(n=>n>=2).length*.9;v+=own[27+['east','south','west','north'].indexOf(o.seatWind)]>=2?.7:0;v+=own[27+['east','south','west','north'].indexOf(o.roundWind)]>=2?.7:0;v+=bonus*.9;if(melds.every(m=>m.kind==='concealed-kong'))v+=.7;if(bonus>=2)v+=suit[1]*(bonus===4?.65:.18);if(!melds.length){v+=own.filter(n=>n>=2).length*.23;v+=own.filter((n,i)=>n&&terminal(i)).length*.15;}return v;}
function drawId(i,hand,melds){const used=new Set([...hand,...melds.flatMap(m=>m.ids)]);return INVENTORY.find(t=>t.face===fs[i]&&!used.has(t.id))?.id;}
// Evaluate legal scoring draws only when the shape is ready; estimates use visible remaining counts.
export function winningDraws(o,hand=o.hand,melds=o.melds,left=remainingFaces(o)){
 const out=[];for(let i=0;i<34;i++)if(left[i]>0){const id=drawId(i,hand,melds);if(!id)continue;const s=scoreHand({hand:[...hand,id],melds,bonuses:o.bonuses,winningId:id,mode:'self',seatWind:o.seatWind,roundWind:o.roundWind});if(s)out.push({face:fs[i],remaining:left[i],faan:s.faan,limits:s.matchedLimits});}return out;
}
export function chooseComputerAction(o,difficulty='medium',seed=1){
 if(!DIFFICULTIES.includes(difficulty)||!o.actions.length)throw Error('Invalid computer decision');
 const forced=o.actions.find(x=>x.kind==='mahjong')??o.actions.find(x=>x.kind==='draw');if(forced)return forced.command;if(o.actions.length===1)return o.actions[0].command;
 const random=rng(seed),left=remainingFaces(o),c=counts(o.hand),cache=new Map(),hard=difficulty==='hard',easy=difficulty==='easy';
 const distance=(h,m)=>handDistance(counts(h),m.length,cache);
 const evalHand=(h,m,deep=false)=>{const n=counts(h),d=handDistance(n,m.length,cache);let useful=0,scoring=0;
 if(!easy&&deep){if(d===0){const wins=winningDraws(o,h,m,left);useful=wins.reduce((a,x)=>a+x.remaining,0);scoring=wins.reduce((a,x)=>a+x.remaining*x.faan,0);}
 else for(let i=0;i<34;i++)if(left[i]&&n[i]<4){n[i]++;if(handDistance(n,m.length,cache)<d)useful+=left[i];n[i]--;}}
 return -d*15+useful*(hard?.32:.22)+scoring*(hard?.08:.03)+potential(o,n,m)*(hard?.46:.25);};
 const discardScore=(id,h,m,deep)=>{const i=idx(id),next=h.filter(x=>x!==id);return easy?-value(counts(h),i)+random()*.8:evalHand(next,m,deep)-(hard?1.9:.45)*danger(o,i,left)+random()*.015;};
 const bestDiscard=(h,m,deep)=>Math.max(...h.map(id=>discardScore(id,h,m,deep)));
 const pass=o.actions.find(x=>x.kind==='pass');const baseline=pass?evalHand(o.hand,o.melds,!easy):0;const discardMemo=new Map();
 const options=o.actions.map(a=>{let score=-1e6;
 if(a.kind==='discard'){const i=idx(a.ids[0]);if(!discardMemo.has(i))discardMemo.set(i,discardScore(a.ids[0],o.hand,o.melds,!easy));score=discardMemo.get(i);}
 else if(a.kind==='pass')score=easy?0:baseline+.25;
 else if(['chow','pung','exposed-kong','concealed-kong','added-kong'].includes(a.kind)){
  const h=o.hand.filter(id=>!a.ids.includes(id)),m=o.melds.map(x=>({kind:x.kind,ids:x.ids.slice()}));
  if(a.kind==='added-kong')m[a.command.meldIndex]={kind:'added-kong',ids:[...m[a.command.meldIndex].ids,...a.ids]};
  else {const claim=a.kind==='chow'||a.kind==='pung'||a.kind==='exposed-kong';const id=claim?drawId(index.get(o.claim.face),o.hand,o.melds):null;if(claim&&!id)return {a,score};m.push({kind:a.kind,ids:claim?[...a.ids,id]:a.ids.slice()});}
  if(easy)score= a.kind==='chow'?1:a.kind==='pung'?2:3;
  else {const kong=a.kind.endsWith('kong');score=kong?evalHand(h,m,true)+.75:bestDiscard(h,m,hard)-.4;const closed=o.melds.every(x=>x.kind==='concealed-kong');if(closed&&['chow','pung','exposed-kong'].includes(a.kind))score-=hard?2.1:1.1;if(kong&&o.remaining<8)score-=hard?3:1;}
 }
 return {a,score};});
 options.sort((a,b)=>b.score-a.score);
 // Hard: up to 3 distinct close discard candidates, 6 weighted public-pool
 // two-draw samples each. Both draws are hypothetical, never actual wall tiles.
 if(hard&&options[0]?.a.kind==='discard'&&o.remaining>1){
  const candidates=[],seen=new Set();for(const x of options){if(x.a.kind!=='discard'||x.score<options[0].score-4)continue;const i=idx(x.a.ids[0]);if(!seen.has(i)){seen.add(i);candidates.push(x);}if(candidates.length===3)break;}
  function sample(pool){let n=random()*sum(pool);for(let i=0;i<34;i++){n-=pool[i];if(n<0)return i;}return -1;}
  for(const x of candidates){const n=counts(o.hand);n[idx(x.a.ids[0])]--;const start=handDistance(n,o.melds.length,cache);let improve=0;
   for(let trial=0;trial<6;trial++){const pool=left.slice(),a=sample(pool);if(a<0)continue;pool[a]--;const b=sample(pool);const hand=n.slice();hand[a]++;let best=Infinity,drop=-1;
    for(let i=0;i<34;i++)if(hand[i]){hand[i]--;const d=handDistance(hand,o.melds.length,cache);hand[i]++;if(d<best){best=d;drop=i;}}
    if(drop>=0)hand[drop]--;if(b>=0&&hand[b]<4)hand[b]++;improve+=Math.max(0,start-handDistance(hand,o.melds.length,cache));
   }x.score+=improve/6*.9;
  }options.sort((a,b)=>b.score-a.score);
 }
 return options[0]?.a.command??pass?.command??fallbackAction(o);
}
