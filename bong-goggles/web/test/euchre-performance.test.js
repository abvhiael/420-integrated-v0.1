import test from 'node:test';
import assert from 'node:assert/strict';
import {createEuchreLocal,createEuchrePassAndPlay,points} from '../core/euchre-local.js';
import {renderEuchreTable} from '../core/euchre-ui.js';
function rng(seed){return ()=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed/4294967296;};}
for(const level of ['easy','medium','hard'])test('EU9 complete local match '+level,()=>{
 const game=createEuchreLocal({level,random:rng(420)});let v=game.view(),actions=0,announcements=0;
 while(v.phase!=='finished'&&actions<2000){
  if(game.botPending())v=game.bot();else{const m=v.legal.find(x=>x.type==='call'&&x.alone)||v.legal[0];assert.ok(m);v=game.human(m);}
  actions++;if(v.announcement){assert.ok(renderEuchreTable(v).includes('eu-announcement'));announcements++;}
 }
 assert.equal(v.phase,'finished');assert.ok(Math.max(...v.scores)>=10);assert.ok(announcements>0);console.log('EU9 local',level,actions,announcements);
});
test('EU9 all scoring outcomes',()=>{for(let team=0;team<2;team++)for(let n=0;n<=5;n++)for(const alone of [false,true])assert.deepEqual(points(team,n,alone),n<3?[1-team,2]:[team,n===5?(alone?4:2):1]);});

test('EU9 complete local four-human pass-and-play',()=>{const game=createEuchrePassAndPlay({random:rng(421)});let actions=0;assert.equal(game.view(),null);while(actions<2000){const v=game.reveal();if(v.phase==='finished'){assert.ok(Math.max(...v.scores)>=10);return;}const m=v.legal.find(x=>x.type==='call'&&!x.alone)||v.legal[0];assert.ok(m);const next=game.human(m);actions++;if(next){assert.equal(next.phase,'finished');return;}assert.equal(game.view(),null);assert.throws(()=>game.human(m));}assert.fail('local multiplayer did not finish');});
