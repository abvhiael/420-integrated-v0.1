import test from 'node:test';
import assert from 'node:assert/strict';
import {newLocalCheckers,localActions,localMove,chooseLocalComputer} from '../core/checkers-local.js';
import {advanceAchievements,achievementIDs} from '../core/checkers-achievements.js';
function random(seed){return ()=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed/4294967296;};}
const count=(s,c)=>s.board.filter(p=>p.toLowerCase()===c).length;
for(const [difficulty,seed] of [['easy',901],['medium',902],['hard',903],['local',904]]){
 test('CK-9 complete '+difficulty+' game, seed '+seed,()=>{
  const rng=random(seed);let g=newLocalCheckers(),steps=0;
  while(g.state.phase==='active'&&steps<2000){
   const before=g.state,legal=localActions(g);assert.ok(legal.length);
   const a=difficulty!=='local'&&before.turn==='red'?chooseLocalComputer(g,difficulty,rng):legal[Math.floor(rng()*legal.length)];
   assert.ok(legal.some(m=>m.from===a.from&&m.to===a.to));
   g=localMove(g,a);const after=g.state,c=before.turn==='black'?'b':'r',o=c==='b'?'r':'b';
   assert.equal(count(after,c),count(before,c));assert.equal(count(before,o)-count(after,o),Math.abs((a.from>>3)-(a.to>>3))===2?1:0);
   assert.equal(after.revision,++steps);
   if(after.phase==='active')assert.equal(after.turn,after.continuation!==null?before.turn:before.turn==='red'?'black':'red');
  }
  assert.equal(g.state.phase,'finished','game must terminate');assert.ok(['no-legal-moves','threefold','quiet-limit'].includes(g.reason));
  console.log(JSON.stringify({difficulty,seed,steps,reason:g.reason,winner:g.state.winner}));
 });
}
function fixture(pieces,turn='black'){const g=newLocalCheckers();g.state={...g.state,turn,board:Array.from({length:64},(_,i)=>pieces[i]||'')};return g;}
test('CK-9 both colors crown, achievement chain and terminal awards',()=>{
 let g=fixture({42:'b',51:'r',55:'r'}),n=localMove(g,{type:'move',from:42,to:60});
 assert.equal(n.state.board[60],'B');assert.ok(advanceAchievements({},g.state,n.state,{from:42,to:60},n.reason,'black').ids.includes('first-crown'));
 g=fixture({21:'r',12:'b',8:'b'},'red');n=localMove(g,{type:'move',from:21,to:3});assert.equal(n.state.board[3],'R');
 g=fixture({17:'B',26:'r',44:'r',46:'r'});let progress={};
 for(const [from,to] of [[17,35],[35,53],[53,39]]){const a={type:'move',from,to};n=localMove(g,a);progress=advanceAchievements(progress,g.state,n.state,a,n.reason,'black',true);g=n;}
 for(const id of ['double-trouble','triple-threat','clean-sweep','wrong-game','champion','against-odds'])assert.ok(progress.ids.includes(id),id);
 g=fixture({1:'B',3:'B',5:'B',7:'B',62:'R'});assert.ok(advanceAchievements({},g.state,g.state,null,null,'black').ids.includes('royal-court'));
 assert.deepEqual(achievementIDs(['first-crown','first-crown','forged']),['first-crown']);
});
