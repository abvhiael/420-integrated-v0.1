import test from 'node:test';
import assert from 'node:assert/strict';
import {createLocalDominoes} from '../core/dominoes-local.js';
import {dominoesLegalView,dominoesBranches} from '../core/dominoes-ui.js';
test('DM-5 local authority: 60 configurations complete with legal moves and private hands',()=>{
 let count=0,actions=0;
 for(const variant of ['block','draw','all-fives'])for(const seatCount of [2,3,4])for(const target of [50,100,150,200,250])for(const partnerships of [false,true]){
  if(partnerships&&seatCount!==4)continue;
  const g=createLocalDominoes({variant,seatCount,target,partnerships});count++;
  let i=0;
  while(g.actor()!==null){
   assert.ok(++i<20000);const seat=g.actor(),v=g.view(seat),legal=dominoesLegalView(v,seat);
   assert.ok(legal.length);assert.equal(v.board.length+v.boneyardCount+v.handCounts.reduce((a,b)=>a+b,0),28);
   for(let other=0;other<seatCount;other++)if(other!==seat)assert.deepEqual(g.view(other).hand,[]);
   assert.throws(()=>g.apply((seat+1)%seatCount,legal[0]));
   const before=JSON.stringify(v);assert.throws(()=>g.apply(seat,{kind:'invalid'}));assert.equal(JSON.stringify(g.view(seat)),before);
   g.apply(seat,legal[0]);actions++;
  }
  const v=g.view(-1);assert.equal(v.phase,'finished');assert.ok(v.scores[v.winnerTeam]>=target);
 }
 assert.equal(count,60);console.log('DM-5 local matches',count,'actions',actions);
});
test('DM-5 branching journal renders every placement once',()=>{
 const board=[{id:'p1',endpoint:'opening'},{id:'p2',endpoint:'p1:s0'},{id:'p3',endpoint:'p1:s1'},{id:'p4',endpoint:'p2:b'},{id:'p5',endpoint:'p1:s2'},{id:'p6',endpoint:'p1:s3'}];
 const parts=dominoesBranches(board).flat();assert.deepEqual(parts.filter(p=>p.id).map(p=>p.id).sort(),board.map(p=>p.id).sort());assert.equal(parts.filter(p=>p.connector).length,3);
});
