import test from 'node:test';
import assert from 'node:assert/strict';
import {BOARD,RULES,newGame} from '../core/potopoly-engine.js';
import {improvementSlot,improvementView,IMPROVEMENT_WIDTH,IMPROVEMENT_HEIGHT,IMPROVEMENT_BADGE} from '../core/potopoly-board.js';
import {createDicePresenter} from '../core/potopoly-dice.js';
test('PTUX03 improvement markers remain disjoint, upright and correctly counted across all properties',()=>{
 const properties=BOARD.filter(b=>b.kind==='property'),slots=properties.map(b=>({space:b.index,...improvementSlot(b.index)}));
 assert.equal(properties.length,23);assert.equal(IMPROVEMENT_WIDTH,88);assert.equal(IMPROVEMENT_HEIGHT,88);assert.equal(IMPROVEMENT_BADGE,40);
 for(let i=0;i<slots.length;i++){const a=slots[i];assert.ok(a.x>=44&&a.y>=44&&a.x<=RULES.boardSize-44&&a.y<=RULES.boardSize-44);
  for(let j=0;j<i;j++){const b=slots[j];assert.ok(Math.abs(a.x-b.x)>=88||Math.abs(a.y-b.y)>=88,'overlapping property markers '+a.space+','+b.space);}
  for(let level=0;level<=4;level++){const m=improvementView({space:a.space,kind:'property',owner:0,level,mortgaged:false});if(!level){assert.equal(m,null);continue;}assert.deepEqual([m.x,m.y],[a.x,a.y]);assert.equal(m.kind,level===4?'complex':'grow');assert.equal(m.badge,level===4?'C':String(level));assert.equal(m.count,level===4?null:level);}
  assert.equal(improvementView({space:a.space,kind:'property',owner:-1,level:0,mortgaged:false}),null);assert.equal(improvementView({space:a.space,kind:'property',owner:0,level:1,mortgaged:true}),null);
 }
});
test('PTUX03 idle and restored dice are painted immediately without claiming an uncommitted result',()=>{
 let paints=0;const noop=()=>{},ctx=new Proxy({},{get:(_,k)=>k==='fill'?()=>paints++:noop,set:()=>true}),canvas={dataset:{},getContext:()=>ctx},status={},callbacks=new Map();let id=0;
 const win={requestAnimationFrame(fn){callbacks.set(++id,fn);return id;},cancelAnimationFrame(i){callbacks.delete(i);}};
 const presenter=createDicePresenter(canvas,status,{window:win,motion:()=>false});assert.ok(paints>2);assert.equal(canvas.dataset.idle,'true');assert.equal(canvas.dataset.faces,undefined);assert.equal(status.textContent,'Ready to roll');
 const idle=newGame(2,1,'idle');presenter.restore(idle);assert.equal(canvas.dataset.faces,undefined);assert.deepEqual(idle.dice,[0,0]);const old=paints;
 const committed={matchId:'idle',seq:2,dice:[3,4]};presenter.restore(committed);assert.ok(paints>old);assert.equal(canvas.dataset.idle,'false');assert.equal(canvas.dataset.faces,'3,4');assert.equal(callbacks.size,0);assert.equal(presenter.rolling,false);assert.equal(presenter.play(committed,2),false);
 presenter.play({...committed,seq:3,dice:[6,2]},3);assert.equal(canvas.dataset.rolling,'true');assert.equal(callbacks.size,1);presenter.finish();assert.equal(canvas.dataset.faces,'6,2');assert.equal(callbacks.size,0);presenter.reset();assert.equal(canvas.dataset.idle,'true');assert.equal(canvas.dataset.faces,undefined);
});
