import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {createHash} from 'node:crypto';
import {INVENTORY,FACES,tile} from '../core/mahjong-wall.js';
import {enumerateWinningShapes,scoreHand,settleWin,FAAN_POINTS} from '../core/mahjong-score.js';
const file=new URL('../../../qualification/mj3-4/CONVENTIONAL-FIXTURES.json',import.meta.url);
const fixtures=JSON.parse(readFileSync(file,'utf8'));
const faces=FACES.slice(0,34),index=new Map(faces.map((f,i)=>[f,i]));
const p2=n=>String(n).padStart(2,'0');
const count=ids=>{const a=Array(34).fill(0);for(const id of ids)a[index.get(tile(id).face)]++;return a;};
// Independent oracle: enumerate the entire set-pattern catalogue, choosing
// nondecreasing pattern indices rather than branching on the first held face.
const patterns=[];
for(let i=0;i<34;i++){patterns.push({key:'pung:'+p2(i)+':0',is:[i,i,i]});if(i<27&&i%9<=6)patterns.push({key:'chow:'+p2(i)+':0',is:[i,i+1,i+2]});}
patterns.sort((a,b)=>a.key<b.key?-1:a.key>b.key?1:0);
function oracle(hand,melds=[]){
 const c=count(hand),need=4-melds.length,out=new Set();
 if(need<0||hand.length!==need*3+2)return [];
 const fixed=melds.map(m=>(m.kind==='chow'?'chow':'pung')+':'+p2(Math.min(...m.ids.map(id=>index.get(tile(id).face))))+':'+(m.kind==='concealed-kong'?'0':'1'));
 function rec(a,k,lo,chosen,pair){
  if(k===0){if(a.every(n=>n===0))out.add(['standard',p2(pair+1),...[...fixed,...chosen].sort()].join('|'));return;}
  for(let j=lo;j<patterns.length;j++){const p=patterns[j],b=a.slice();for(const i of p.is)b[i]--;if(b.some(n=>n<0))continue;rec(b,k-1,j,[...chosen,p.key],pair);}
 }
 for(let i=0;i<34;i++)if(c[i]>=2){const a=c.slice();a[i]-=2;rec(a,need,0,[],i);}
 if(!melds.length){if(c.filter(x=>x===2).length===7)out.add('seven-pairs|00');const required=new Set([0,8,9,17,18,26,27,28,29,30,31,32,33]);if(c.every((n,i)=>required.has(i)?n===1||n===2:n===0))out.add('thirteen-orphans|00');}
 return [...out].sort();
}
function result(ctx){try{return scoreHand(ctx);}catch{return null;}}
const generated=[];
test('frozen points schedule and zero-sum settlement across all eligible seats and faan',()=>{
 const raw=readFileSync(new URL('../../../docs/games/classics/mahjong/hong-kong-mahjong-bonggoggles-v1.json',import.meta.url));
 assert.equal(createHash('sha1').update('blob '+raw.length+'\0').update(raw).digest('hex'),fixtures.rulesetBlob);
 const spec=JSON.parse(raw);assert.deepEqual(FAAN_POINTS,spec.scoring.pointsByFaan);
 for(let f=3;f<=13;f++)for(let winner=0;winner<4;winner++){const sc={faan:f,points:FAAN_POINTS[f]};const self=settleWin(sc,winner);assert.equal(self.reduce((a,b)=>a+b),0);assert.equal(self[winner],sc.points*1.5);for(let payer=0;payer<4;payer++)if(payer!==winner){const d=settleWin(sc,winner,payer);assert.equal(d.reduce((a,b)=>a+b),0);assert.equal(d[winner],sc.points);assert.equal(d[payer],-sc.points);}}
});
for(const f of fixtures.cases)test(f.name,()=>{
 const sc=result(f.ctx);assert.deepEqual(sc,f.expected);
 if(!f.invalid){const shapes=enumerateWinningShapes(f.ctx.hand,f.ctx.melds);assert.deepEqual(shapes.map(x=>x.key),oracle(f.ctx.hand,f.ctx.melds));if(f.shapeCount!==undefined)assert.equal(shapes.length,f.shapeCount);
  const reordered={...f.ctx,hand:f.ctx.hand.slice().reverse(),melds:f.ctx.melds.slice().reverse().map(m=>({...m,ids:m.ids.slice().reverse()})),bonuses:f.ctx.bonuses.slice().reverse()};assert.deepEqual(result(reordered),f.expected);assert.deepEqual(enumerateWinningShapes(reordered.hand,reordered.melds),shapes);
 }
 if(f.invalid&&['duplicate-physical-id','bonus-as-ordinary','unknown-physical-id','invalid-declared-chow','invalid-declared-pung','unknown-meld-kind','wrong-kong-length'].includes(f.name))assert.throws(()=>enumerateWinningShapes(f.ctx.hand,f.ctx.melds));
});

test('independent decomposition oracle on deterministic generated hands and near-misses',()=>{
 let x=0x6d2b79f5;function next(n){x^=x<<13;x^=x>>>17;x^=x<<5;return (x>>>0)%n;}
 function allocate(v){const used=Array(34).fill(0);return v.map(i=>faces[i]+'#'+(++used[i]));}
 for(let sample=0;sample<128;sample++){
  let a;for(;;){a=[];for(let j=0;j<4;j++)a.push(...patterns[next(patterns.length)].is);const p=next(34);a.push(p,p);const c=Array(34).fill(0);for(const i of a)c[i]++;if(c.every(n=>n<=4))break;}
  const variants=[a];const b=a.slice();const i=next(14),counts=Array(34).fill(0);for(const n of b)counts[n]++;let j;do{j=next(34);}while(j===b[i]||counts[j]>=4);b[i]=j;variants.push(b);
  for(let k=0;k<2;k++){const hand=allocate(variants[k]),ctx={hand,melds:[],bonuses:[],winningId:hand.at(-1),mode:sample%2?'self':'discard',seatWind:['east','south','west','north'][sample%4],roundWind:['east','south','west','north'][(sample>>2)%4],opening:false,earthly:false,last:sample%5===0,kongChain:0};
   const expected=oracle(hand);assert.deepEqual(enumerateWinningShapes(hand).map(s=>s.key),expected);if(k===0)assert.ok(expected.length>0);
   const sc=result(ctx);assert.ok(sc===null||sc.faan>=3&&sc.faan<=13&&expected.length>0);generated.push({name:'oracle-'+sample+'-'+k,ctx,keys:expected,expected:sc});
  }
 }
 assert.equal(generated.length,256);
});
test.after(()=>{if(process.env.MJ34_SCORE_TRACE){const fixed=fixtures.cases.map(f=>({...f,keys:f.invalid?null:oracle(f.ctx.hand,f.ctx.melds)}));writeFileSync(process.env.MJ34_SCORE_TRACE,JSON.stringify({fixed,generated}));}});
