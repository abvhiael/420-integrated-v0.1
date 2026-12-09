import test from 'node:test';
import assert from 'node:assert/strict';
import {createLocalDominoes} from '../core/dominoes-local.js';
import {dominoesLegalView,dominoesBranches,dominoesGeometry} from '../core/dominoes-ui.js';
test('DM-5 local authority: 60 configurations complete with legal moves and private hands',()=>{
 let count=0,actions=0,maxBoard=0;
 const bounds=p=>({l:p.x-(p.rotation%180?2:1),r:p.x+(p.rotation%180?2:1),t:p.y-(p.rotation%180?1:2),b:p.y+(p.rotation%180?1:2)});
 function inspect(v){const g=dominoesGeometry(v.board,v.config.variant);maxBoard=Math.max(maxBoard,g.pieces.length);assert.equal(g.pieces.length,v.board.length);assert.deepEqual([...g.ports.keys()].sort(),(v.board.length?v.endpoints.map(e=>e.id):['opening']).sort());for(let i=0;i<g.pieces.length;i++)for(let j=0;j<i;j++){const a=bounds(g.pieces[i]),b=bounds(g.pieces[j]);assert.ok(a.r<=b.l||b.r<=a.l||a.b<=b.t||b.b<=a.t,'Overlapping tiles '+JSON.stringify(v.board));}}
 for(const variant of ['block','draw','all-fives'])for(const seatCount of [2,3,4])for(const target of [50,100,150,200,250])for(const partnerships of [false,true]){
  if(partnerships&&seatCount!==4)continue;
  const g=createLocalDominoes({variant,seatCount,target,partnerships});count++;
  let i=0;
  while(g.actor()!==null){
   assert.ok(++i<20000);const seat=g.actor(),v=g.view(seat),legal=dominoesLegalView(v,seat);
   assert.ok(legal.length);inspect(v);assert.equal(v.board.length+v.boneyardCount+v.handCounts.reduce((a,b)=>a+b,0),28);
   for(let other=0;other<seatCount;other++)if(other!==seat)assert.deepEqual(g.view(other).hand,[]);
   assert.throws(()=>g.apply((seat+1)%seatCount,legal[0]));
   const before=JSON.stringify(v);assert.throws(()=>g.apply(seat,{kind:'invalid'}));assert.equal(JSON.stringify(g.view(seat)),before);
   g.apply(seat,legal[0]);actions++;
  }
  const v=g.view(-1);inspect(v);assert.equal(v.phase,'finished');assert.ok(v.scores[v.winnerTeam]>=target);
 }
 assert.equal(count,60);assert.ok(maxBoard>=20,'Extended chain not exercised');console.log('DM-5 local matches',count,'actions',actions,'collision-free max chain',maxBoard);
});
test('DM-5 branching journal renders every placement once',()=>{
 const board=[{id:'p1',endpoint:'opening'},{id:'p2',endpoint:'p1:s0'},{id:'p3',endpoint:'p1:s1'},{id:'p4',endpoint:'p2:b'},{id:'p5',endpoint:'p1:s2'},{id:'p6',endpoint:'p1:s3'}];
 const parts=dominoesBranches(board).flat();assert.deepEqual(parts.filter(p=>p.id).map(p=>p.id).sort(),board.map(p=>p.id).sort());assert.equal(parts.filter(p=>p.connector).length,3);
});

test('Connected geometry: replay both chain ends, reversed pips, perpendicular doubles and spinner ports',()=>{
 const p=(id,low,high,endpoint,reversed=false)=>({id,tile:{low,high},endpoint,reversed});
 const root=p('p1',2,5,'opening');
 const before=dominoesGeometry([root],'draw');
 assert.deepEqual(before.ports.get('p1:a'),{x:-2,y:0,d:2,pip:2});
 assert.deepEqual(before.ports.get('p1:b'),{x:2,y:0,d:0,pip:5});
 const board=[root,p('p2',1,5,'p1:b',true),p('p3',2,4,'p1:a'),p('p4',1,1,'p2:b')];
 const g=dominoesGeometry(board,'draw');
 assert.deepEqual(g.pieces.map(({x,y,rotation})=>[x,y,rotation]),[[0,0,270],[4,0,90],[-4,0,90],[7,0,0]]);
 assert.equal(g.ports.get('p4:b').pip,1);
 assert.deepEqual(before.preview(board[1].tile,'p1:b'),{x:4,y:0,rotation:90,d:0,double:false});
 assert.deepEqual(g.pieces,dominoesGeometry(structuredClone(board),'draw').pieces);
 const spin=dominoesGeometry([p('p1',5,5,'opening')],'all-fives');
 assert.deepEqual([...spin.ports.values()].map(({x,y,pip})=>[x,y,pip]),[[-1,0,5],[1,0,5],[0,-2,5],[0,2,5]]);
 const mid=dominoesGeometry([root,p('p2',5,5,'p1:b')],'all-fives');
 assert.equal(mid.ports.size,4);
 assert.equal(mid.ports.get('p2:s0').pip,5);
 assert.deepEqual([...mid.ports.keys()],['p1:a','p2:s0','p2:s1','p2:s2']);
});
