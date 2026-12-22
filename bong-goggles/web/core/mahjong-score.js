// Frozen v1.0.0 scoring for authoritative win eligibility and settlement.
import {tile,FACES,WINDS,FLOWERS,SEASONS,CANNABIS} from './mahjong-wall.js';
const face=id=>tile(id).face,ordinary=FACES.slice(0,34);
const idx=new Map(ordinary.map((f,i)=>[f,i]));
const suit=i=>i>=0&&i<27?Math.floor(i/9):-1;
const terminal=i=>i<27&&(i%9===0||i%9===8);
const honour=i=>i>=27;
const trip=m=>m.kind!=='chow';
const all=(a,f)=>a.every(f);
const points=[10,20,40,80,160,240,320,480,640,960,1280,1920,2560,3840];
export const FAAN_POINTS=Object.freeze(points);
const fail=()=>{throw Error('Invalid Mahjong scoring context');};
function counts(ids){const c=Array(34).fill(0);for(const id of ids){const i=idx.get(face(id));if(i===undefined)fail();c[i]++;}return c;}
function decompose(c,n,out,sets=[]){
 const i=c.findIndex(x=>x>0);
 if(i<0){if(n===0)out.push(sets.slice());return;}
 if(n===0)return;
 if(c[i]>=3){c[i]-=3;sets.push({kind:'pung',i,open:false});decompose(c,n-1,out,sets);sets.pop();c[i]+=3;}
 if(i<27&&i%9<=6&&c[i+1]&&c[i+2]){c[i]--;c[i+1]--;c[i+2]--;sets.push({kind:'chow',i,open:false});decompose(c,n-1,out,sets);sets.pop();c[i]++;c[i+1]++;c[i+2]++;}
}
// The scoring boundary validates declarations independently of the turn reducer.
function validMeld(m){
 if(!m||!Array.isArray(m.ids)||!['chow','pung','exposed-kong','concealed-kong','added-kong'].includes(m.kind))return false;
 const n=m.kind.endsWith('kong')?4:3;if(m.ids.length!==n)return false;
 const a=m.ids.map(id=>idx.get(face(id))).sort((a,b)=>a-b);
 if(a.some(i=>i===undefined))return false;
 return m.kind==='chow'?a[0]<27&&a[0]%9<=6&&a[1]===a[0]+1&&a[2]===a[0]+2:a.every(i=>i===a[0]);
}
function validateTiles(hand,melds,bonuses){
 if(!Array.isArray(hand)||!Array.isArray(melds)||!Array.isArray(bonuses)||melds.length>4||!melds.every(validMeld))fail();
 const ord=[...hand,...melds.flatMap(m=>m.ids)],ids=[...ord,...bonuses];
 if(new Set(ids).size!==ids.length||ord.some(id=>tile(id).bonus)||bonuses.some(id=>!tile(id).bonus))fail();
}
const shapeKey=sh=>[sh.kind,String(sh.pair+1).padStart(2,'0'),...sh.sets.map(m=>[m.kind,String(m.i).padStart(2,'0'),m.open?'1':'0'].join(':')).sort()].join('|');
const cmpText=(a,b)=>a<b?-1:a>b?1:0;
function shapes(hand,melds){
 const c=counts(hand),out=[],n=4-melds.length;if(n<0||hand.length!==3*n+2)return out;
 const fixed=melds.map(m=>({kind:m.kind==='chow'?'chow':'pung',i:Math.min(...m.ids.map(id=>idx.get(face(id)))),open:m.kind!=='concealed-kong'}));
 for(let i=0;i<34;i++)if(c[i]>=2){c[i]-=2;const sets=[];decompose(c,n,sets);for(const a of sets)out.push({kind:'standard',pair:i,sets:[...fixed,...a]});c[i]+=2;}
 if(melds.length===0){
  if(c.filter(x=>x===2).length===7)out.push({kind:'seven-pairs',pair:-1,sets:[]});
  const required=ordinary.map((_,i)=>i).filter(i=>terminal(i)||honour(i));
  if(required.every(i=>c[i]>=1)&&c.reduce((a,b)=>a+b,0)===14&&c.every((x,i)=>required.includes(i)?x===1||x===2:x===0))out.push({kind:'thirteen-orphans',pair:-1,sets:[]});
 }
 // Enumerate all pair choices and both triplet/run branches, then deduplicate
 // equivalent set orderings. A canonical key also breaks exact scoring ties.
 const unique=new Map();for(const sh of out){sh.sets.sort((a,b)=>cmpText(a.kind,b.kind)||a.i-b.i||Number(a.open)-Number(b.open));unique.set(shapeKey(sh),sh);}
 return [...unique.entries()].sort((a,b)=>cmpText(a[0],b[0])).map(x=>x[1]);
}
export function enumerateWinningShapes(hand,melds=[]){
 validateTiles(hand,melds,[]);
 return shapes(hand,melds).map(sh=>({kind:sh.kind,pair:sh.pair<0?null:ordinary[sh.pair],sets:sh.sets.map(m=>({kind:m.kind,face:ordinary[m.i],open:m.open})),key:shapeKey(sh)}));
}
function evaluateScore({hand,melds=[],bonuses=[],winningId,mode,seatWind,roundWind,opening=false,earthly=false,last=false,kongChain=0},matched){
 if(!['self','discard','rob','flowers'].includes(mode)||!WINDS.includes(seatWind)||!WINDS.includes(roundWind)||![opening,earthly,last].every(x=>typeof x==='boolean')||!Number.isInteger(kongChain)||kongChain<0||kongChain>4)fail();
 validateTiles(hand,melds,bonuses);
 const b=bonuses.map(face),flowers=FLOWERS.every(x=>b.includes(x)),seasons=SEASONS.every(x=>b.includes(x));
 if(b.some(x=>!FLOWERS.includes(x)&&!SEASONS.includes(x)&&!CANNABIS.includes(x)))fail();
 if(mode==='flowers'){if(!flowers||!seasons)return null;matched.add('great-flowers');return {faan:13,points:3840,awards:['great-flowers'],matchedLimits:['great-flowers']};}
 // The eighth traditional bonus terminates the hand before an ordinary win.
 if(flowers&&seasons)return null;
 if(!hand.includes(winningId))return null;
 const options=shapes(hand,melds);if(!options.length)return null;
 const allOrd=[...hand,...melds.flatMap(m=>m.ids)].map(id=>idx.get(face(id)));
 if(allOrd.some(i=>i===undefined))fail();
 const suits=new Set(allOrd.filter(i=>i<27).map(suit)),hasHon=allOrd.some(honour),closed=melds.every(m=>m.kind==='concealed-kong'),wi=idx.get(face(winningId));
 const wins=[],limits=new Set(),event=[];
 if(mode==='self')event.push(['self-draw',1]);if(mode==='self'&&last)event.push(['last-wall-tile',1]);
 if(mode==='self'&&kongChain>0)event.push(kongChain>=2?['double-kong',8]:['kong-replacement',1]);
 if(mode==='rob')event.push(['robbing-added-kong',1]);
 let decomposition=shapeKey(options[0]);
 function add(category,aw){const faan=Math.min(13,aw.reduce((n,x)=>n+x[1],0));if(faan>=3)wins.push({category,faan,points:points[faan],awards:aw.map(x=>x[0]).sort(),decomposition});}
 function limit(id){matched.add(id);limits.add(id);add(2,[[id,13]]);}
 function exclusive(id){matched.add(id);add(1,[[id,10],...event]);}
 if(opening&&mode==='self'&&seatWind==='east'&&!melds.length&&!kongChain)limit('heavenly-hand');if(earthly&&mode==='discard'&&seatWind!=='east'&&!melds.length&&!kongChain)limit('earthly-hand');
 // Green Goddess is a fixed limit, not a sum of cannabis and flush awards.
 // Only the frozen winning methods and shapes qualify; declared tiles count.
 if((mode==='self'||mode==='discard')&&options.some(sh=>sh.kind==='standard'||sh.kind==='seven-pairs')&&allOrd.every(i=>suit(i)===1)&&CANNABIS.every(x=>b.includes(x)))limit('green-goddess');
 if(allOrd.every(honour))exclusive('all-honours');if(allOrd.every(terminal))exclusive('all-terminals');
 if(melds.length===4&&melds.every(m=>m.ids.length===4))limit('four-kongs');
 if(!melds.length&&suits.size===1&&!hasHon){const pre=counts(hand.filter(id=>id!==winningId)),start=[...suits][0]*9;const target=[3,1,1,1,1,1,1,1,3];if(target.every((n,i)=>pre[start+i]===n))exclusive('nine-gates');}
 for(const sh of options){
  decomposition=shapeKey(sh);
  if(sh.kind==='thirteen-orphans'){limit('thirteen-orphans');continue;}
  const aw=[...event],a=sh.sets,p=sh.pair,ts=a.filter(trip),drag=ts.filter(m=>m.i>=31),winds=ts.filter(m=>m.i>=27&&m.i<=30);
  if(sh.kind==='seven-pairs'){matched.add('seven-pairs');aw.push(['seven-pairs',4]);}
  if(sh.kind==='standard'){
   if(a.every(m=>m.kind==='chow'))aw.push(['all-chows',1]);
   if(ts.length===4)aw.push(['all-pungs',3]);
   if(allOrd.every(i=>terminal(i)||honour(i))&&hasHon&&allOrd.some(terminal))aw.push(['mixed-terminals',1]);
   if(drag.length===3){matched.add('three-great-scholars');aw.push(['three-great-scholars',8]);}
   else if(drag.length===2&&p>=31){matched.add('little-three-dragons');aw.push(['little-three-dragons',5]);}
   else for(const m of drag)aw.push(['dragon-set',1]);
   if(winds.length===4)limit('great-four-winds');
   if(winds.length===3&&p>=27&&p<=30){matched.add('little-four-winds');aw.push(['little-four-winds',6]);}
   else {if(winds.some(m=>m.i===27+WINDS.indexOf(seatWind)))aw.push(['seat-wind',1]);if(winds.some(m=>m.i===27+WINDS.indexOf(roundWind)))aw.push(['prevailing-wind',1]);}
   if(ts.length===4&&a.every(m=>!m.open)&&(mode==='self'||mode==='discard'&&p===wi))exclusive('hidden-treasure');
   for(const [d,s,n] of [[31,0,'ruby-dragon'],[32,1,'jade-dragon'],[33,2,'pearl-dragon']])if(ts.length===4&&ts.some(m=>m.i===d)&&ts.filter(m=>suit(m.i)===s).length===3&&suit(p)===s)limit(n);
  }
  if(suits.size===1)aw.push(hasHon?['half-flush',3]:['full-flush',7]);if(closed)aw.push(['concealed',1]);
  if(flowers)aw.push(['all-flowers',2]);else if(b.includes(FLOWERS[WINDS.indexOf(seatWind)]))aw.push(['own-flower',1]);
  if(seasons)aw.push(['all-seasons',2]);else if(b.includes(SEASONS[WINDS.indexOf(seatWind)]))aw.push(['own-season',1]);
  if(!b.some(x=>FLOWERS.includes(x)||SEASONS.includes(x)))aw.push(['no-traditional-bonuses',1]);
  for(const x of CANNABIS)if(b.includes(x))aw.push(['cannabis-bonus',1]);add(0,aw);
 }
 wins.sort((a,b)=>b.faan-a.faan||b.category-a.category||cmpText(a.awards.join(','),b.awards.join(','))||cmpText(a.decomposition,b.decomposition));
 // Matched limits are the non-additive identity breakdown, even when a different limit wins the tie.
 if(!wins.length)return null;const {faan,points:pay,awards}=wins[0];return {faan,points:pay,awards,matchedLimits:[...limits].sort()};
}
// Preserve the established authoritative settlement result contract.
export function scoreHand(context){return evaluateScore(context,new Set());}
// Diagnostic recognition keeps every matching catalogue label, even if another
// interpretation wins the frozen overlap comparison. It cannot settle points.
export function recognizeSpecialHands(context){const matched=new Set(),score=evaluateScore(context,matched);return {score,matchedSpecialHands:[...matched].sort()};}
export function settleWin(score,winner,payer=null){
 if(!score||!Number.isInteger(score.faan)||score.faan<3||score.faan>13||points[score.faan]!==score.points||!Number.isInteger(winner)||winner<0||winner>3||payer!==null&&(!Number.isInteger(payer)||payer<0||payer>3||payer===winner))fail();
 const p=score.points;return Array.from({length:4},(_,i)=>i===winner?(payer===null?3*p/2:p):payer===null?-p/2:i===payer?-p:0);
}
