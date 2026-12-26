import test from 'node:test';
import assert from 'node:assert/strict';
import {WIDTH,HEIGHT,RADIUS,HALF,STEPS,FACES,PIPS,topFace,settledOrientation,committedDice,makeTrajectory,createDicePresenter} from '../core/potopoly-dice.js';
import {newGame,applyCommand} from '../core/potopoly-engine.js';
test('all face textures and opposite faces are correct',()=>{for(let v=1;v<=6;v++){assert.equal(PIPS[v-1].length,v);assert.equal(new Set(PIPS[v-1].map(String)).size,v);assert.deepEqual(FACES[v-1].map(x=>x===0?0:-x),FACES[6-v]);for(let i=0;i<20;i++)assert.equal(topFace(settledOrientation(v,i)),v);}});
test('3600 physical trajectories: exact committed faces, bounded motion, no overlap, finite settle',()=>{
 let collisions=0,distinct=new Set(),frames=0;
 for(let a=1;a<=6;a++)for(let b=1;b<=6;b++)for(let seed=1;seed<=100;seed++){
  const previous=newGame(2,seed),state=applyCommand(previous,{kind:'roll',actor:0,matchId:previous.matchId,seq:0,d1:a,d2:b});
  assert.deepEqual(state.dice,[a,b]);
  const trace=makeTrajectory(state,seed*127+a*17+b);assert.equal(trace.length,STEPS+1);distinct.add(JSON.stringify(trace[0]));
  for(const f of trace){frames++;for(const d of f){assert.ok([d.x,d.y,d.z,...d.q].every(Number.isFinite));assert.ok(d.x>=RADIUS-.001&&d.x<=WIDTH-RADIUS+.001&&d.y>=70-.001&&d.y<=HEIGHT-RADIUS+.001&&d.z>=HALF-.001&&d.z<=53.001);assert.ok(Math.abs(Math.hypot(...d.q)-1)<1e-8);if(d.hit)collisions++;}
   assert.ok(Math.hypot(f[0].x-f[1].x,f[0].y-f[1].y)>=2*RADIUS-.002,'overlap');}
  assert.deepEqual(trace.at(-1).map(d=>topFace(d.q)),[a,b]);assert.ok(trace.at(-1).every(d=>d.z===HALF));
 }
 assert.ok(collisions>3600);assert.ok(distinct.size>1000);console.log(JSON.stringify({trajectories:3600,frames,impactEvents:collisions,uniqueStarts:distinct.size,faceMismatches:0,escaped:0,overlaps:0,unsettled:0}));
});
test('reject malformed commitments and snapshot the result',()=>{for(const s of [null,{}, {matchId:'a',seq:0,dice:[1,2]}, {matchId:'a',seq:1,dice:[0,7]}, {matchId:'a',seq:1,dice:[1,2,3]}])assert.throws(()=>committedDice(s));const s={matchId:'a',seq:1,dice:[2,5]};const r=committedDice(s);s.dice[0]=6;assert.deepEqual(r.values,[2,5]);});
test('presenter completes reduced motion, duplicate, supersession and cancellation',()=>{const noop=()=>{},ctx=new Proxy({},{get:()=>noop,set:()=>true}),canvas={dataset:{},getContext:()=>ctx},status={},callbacks=new Map();let id=0;
 const win={requestAnimationFrame(fn){callbacks.set(++id,fn);return id;},cancelAnimationFrame(i){callbacks.delete(i);}};let reduced=true;
 const p=createDicePresenter(canvas,status,{window:win,motion:()=>reduced}),state={matchId:'a',seq:1,dice:[4,6]};
 assert.equal(p.play(state,7),true);assert.equal(canvas.dataset.faces,'4,6');assert.equal(p.rolling,false);assert.equal(p.play(state,8),false);
 reduced=false;p.play({...state,seq:2,dice:[2,3]},8);assert.equal(p.rolling,true);assert.equal(canvas.dataset.faces,undefined);
 p.play({...state,seq:3,dice:[1,5]},9);assert.equal(callbacks.size,1);p.finish();assert.equal(canvas.dataset.faces,'1,5');assert.equal(callbacks.size,0);p.destroy();});
