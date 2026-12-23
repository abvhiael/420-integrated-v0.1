// Presentation only: reconstruct legal sets from already revealed faces.
// Temporary IDs exist solely for the canonical shape enumerator, never for commands.
import {FACES} from './mahjong-wall.js';
import {enumerateWinningShapes} from './mahjong-score.js';
const ordinary=FACES.slice(0,34),rank=f=>ordinary.indexOf(f),kindOrder={chow:0,pung:1,pair:2};
const sorted=ts=>ts.slice().sort((a,b)=>rank(a.face)-rank(b.face));
export function groupWinningTiles(result){
 const hand=Array.isArray(result?.winningTiles)?result.winningTiles:[],melds=result?.melds??[],e=result?.explanation??{};
 if(!hand.length)return [];
 const fallback=()=>[{kind:'tiles',tiles:sorted(hand)}];
 if(e.outcome==='Great Flowers')return fallback();
 const awards=new Set((e.awards??[]).map(a=>a.id));
 const count=new Map(),id=f=>{if(rank(f)<0)throw Error('unknown ordinary tile');const n=(count.get(f)??0)+1;if(n>4)throw Error('too many copies');count.set(f,n);return f+'#'+n;};
 try{
  const concealed=hand.map(t=>id(t.face)),declared=melds.map(m=>({kind:m.kind,ids:m.tiles.map(id)}));
  const shapes=enumerateWinningShapes(concealed,declared);
  const trip=s=>s.sets.filter(m=>m.kind==='pung');
  const match=s=>{
   const ts=trip(s),dragons=ts.filter(m=>m.face.startsWith('dragon-')),winds=ts.filter(m=>m.face.startsWith('wind-'));
   if(awards.has('seven-pairs')&&s.kind!=='seven-pairs'||awards.has('thirteen-orphans')&&s.kind!=='thirteen-orphans')return false;
   if(awards.has('all-chows')&&(s.kind!=='standard'||ts.length!==0))return false;
   if((awards.has('all-pungs')||awards.has('hidden-treasure')||awards.has('four-kongs'))&&(s.kind!=='standard'||ts.length!==4))return false;
   if(awards.has('three-great-scholars')&&dragons.length!==3)return false;
   if(awards.has('little-three-dragons')&&(dragons.length!==2||!s.pair?.startsWith('dragon-')))return false;
   if(awards.has('great-four-winds')&&winds.length!==4)return false;
   if(awards.has('little-four-winds')&&(winds.length!==3||!s.pair?.startsWith('wind-')))return false;
   for(const [a,d,suit] of [['ruby-dragon','red','wan'],['jade-dragon','green','bamboo'],['pearl-dragon','white','circle']]){
    if(awards.has(a)&&!(ts.length===4&&ts.some(m=>m.face==='dragon-'+d)&&ts.filter(m=>m.face.startsWith(suit+'-')).length===3&&s.pair?.startsWith(suit+'-')))return false;
   }
   return true;
  };
  // Prefer a canonical valid shape compatible with the recorded structural awards.
  // Do not recalculate or change the recorded score.
  const shape=shapes.find(match)??shapes[0];if(!shape)return fallback();
  const remaining=sorted(hand),groups=[];
  function take(f){const i=remaining.findIndex(t=>t.face===f);if(i<0)throw Error('shape mismatch');return remaining.splice(i,1)[0];}
  function add(kind,faces){groups.push({kind,tiles:faces.map(take)});}
  if(shape.kind==='seven-pairs'){while(remaining.length)add('pair',[remaining[0].face,remaining[0].face]);return groups;}
  if(shape.kind==='thirteen-orphans'){
   const pair=remaining.find(t=>remaining.filter(x=>x.face===t.face).length===2);
   if(!pair)return fallback();
   const pairTiles=[take(pair.face),take(pair.face)];
   return [{kind:'orphans',tiles:remaining},{kind:'pair',tiles:pairTiles}];
  }
  const sets=shape.sets.slice();
  for(const m of melds){
   const f=m.tiles.slice().sort((a,b)=>rank(a)-rank(b))[0],k=m.kind==='chow'?'chow':'pung';
   const i=sets.findIndex(x=>x.kind===k&&x.face===f&&x.open===(m.kind!=='concealed-kong'));
   if(i<0)return fallback();sets.splice(i,1);
  }
  sets.sort((a,b)=>kindOrder[a.kind]-kindOrder[b.kind]||rank(a.face)-rank(b.face));
  for(const m of sets){const i=rank(m.face);add(m.kind,m.kind==='chow'?ordinary.slice(i,i+3):[m.face,m.face,m.face]);}
  add('pair',[shape.pair,shape.pair]);return remaining.length?fallback():groups;
 }catch{return fallback();}
}
export function sortDeclaredMelds(melds=[]){
 return melds.map(m=>({...m,tiles:m.tiles.slice().sort((a,b)=>rank(a)-rank(b))})).sort((a,b)=>(a.kind==='chow'?0:a.kind==='pung'?1:2)-(b.kind==='chow'?0:b.kind==='pung'?1:2)||rank(a.tiles[0])-rank(b.tiles[0]));
}
