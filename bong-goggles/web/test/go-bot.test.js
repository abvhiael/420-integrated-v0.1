import test from 'node:test';
import assert from 'node:assert/strict';
import {chooseGoMove,readGoLadder,GO_BOT_LEVELS} from '../core/go-bot.js';
import {placement} from '../core/go-engine.js';
test('GO4 seeded tactical legality and bounds',()=>{
 for(const c of [1,2])for(const defend of [false,true]){
  const board=Array(361).fill(0);board[180]=defend?c:3-c;for(const p of [179,181,161])board[p]=defend?3-c:c;
  for(const level of ['easy','medium','hard']){
   const v={board,turn:c,ko:-1,revision:100,phase:'active'},d=chooseGoMove(v,level,321);
   assert.deepEqual(d,chooseGoMove(v,level,321));assert.ok(d.work<=GO_BOT_LEVELS[level].work);
   if(d.action.type==='place')assert.doesNotThrow(()=>placement(v,d.action.point));
   if(level!=='easy')assert.equal(d.action.point,199);
  }
 }
});
test('GO4 ladder and escape',()=>{for(const color of [1,2]){
 const b=Array(361).fill(0),target=15*19+3;b[target]=color;for(let y=14;y<=18;y++)b[y*19+2]=3-color;b[14*19+3]=3-color;
 let budget={used:0,limit:128};assert.equal(readGoLadder(b,target,color,3-color,-1,10,budget),true);assert.ok(budget.used<=128);
 b[17*19+3]=color;budget={used:0,limit:128};assert.equal(readGoLadder(b,target,color,3-color,-1,10,budget),false);
}});
