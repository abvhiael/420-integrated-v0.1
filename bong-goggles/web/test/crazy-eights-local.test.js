import {test} from 'node:test';
import assert from 'node:assert/strict';
import {createCrazyEightsLocal,chooseCrazyEightsComputer,CE_LEVELS} from '../core/crazy-eights-local.js';
import {renderApplicationShell} from '../core/app-shell.js';
import {renderGameCatalogue} from '../core/games-ui.js';
import {renderCrazyEightsTable} from '../core/crazy-eights-ui.js';
const move=v=>v.phase==='choose-suit'?{type:'choose-suit',suit:'hearts'}:v.legal.length?{type:'play',card:v.legal[0]}:{type:v.pendingDraw||v.stockCount||v.recyclable?'draw':'pass'};
test('CE-4 wallet-free route and catalogue links preserve local boundaries',()=>{
 assert.match(renderGameCatalogue(),/href="\/games\/crazy-eights\/play" data-route="classic-game">Play Crazy Eights/);
 const html=renderApplicationShell({pathname:'/games/crazy-eights/play',walletView:{connected:false}});
 assert.match(html,/data-ce-local/);assert.match(html,/aria-current="page">Play/);assert.doesNotMatch(html,/class="app-sidebar"/);
});
test('CE-4 2–4 human seats conceal every handoff and reset rematches',()=>{
 for(const players of [2,3,4])for(let seed=0;seed<20;seed++){
  const game=createCrazyEightsLocal({players,mode:'human',seed,nextSeed:()=>seed+100});
  let v=game.view(),steps=0,turns=0;
  while(v.phase!=='complete'&&steps++<10000){
   if(v.phase==='handoff'){
    assert.deepEqual(v.hand,[]);assert.deepEqual(v.legal,[]);assert.throws(()=>game.human({type:'draw'}));
    assert.doesNotMatch(renderCrazyEightsTable(v),/data-ce-action="play"/);
    v=game.human({type:'reveal'});turns++;
   }else{const old=v.turn;v=game.human(move(v));if(v.turn!==old&&v.phase!=='complete')assert.equal(v.phase,'handoff');}
  }
  assert.equal(v.phase,'complete');assert.ok(turns>0);assert.deepEqual(v.hand,[]);
  v=game.human({type:'rematch'});assert.equal(v.phase,'handoff');assert.deepEqual(v.handCounts,Array(players).fill(5));assert.deepEqual(v.hand,[]);
 }
});
test('CE-4 computer practice completes all difficulty and player-count combinations',()=>{
 for(const mode of CE_LEVELS)for(const players of [2,3,4])for(let seed=0;seed<15;seed++){
  const g=createCrazyEightsLocal({players,mode,seed,nextSeed:()=>seed+200,random:()=>.5});let v=g.view(),steps=0;
  while(v.phase!=='complete'&&steps++<10000){
   assert.equal(v.seat,0);assert.ok(!('hands' in v)&&!('stock' in v)&&!('rng' in v));
   if(g.botPending()){assert.throws(()=>g.human(move(v)));v=g.bot();}else v=g.human(move(v));
  }
  assert.equal(v.phase,'complete');assert.deepEqual(g.human({type:'rematch'}).handCounts,Array(players).fill(5));
 }
});
test('CE-4 differentiated decisions and wild suit policy use only seat-local information',()=>{
 const v={seat:0,turn:0,phase:'play',hand:['8:spades','2:hearts','K:clubs','4:clubs','5:clubs'],legal:['8:spades','2:hearts','K:clubs'],handCounts:[5,3],stockCount:20,recyclable:true};
 assert.equal(chooseCrazyEightsComputer(v,'easy',()=>0).card,'8:spades');
 assert.equal(chooseCrazyEightsComputer(v,'medium').card,'2:hearts');
 assert.equal(chooseCrazyEightsComputer(v,'hard').card,'K:clubs');
 assert.equal(chooseCrazyEightsComputer({...v,phase:'choose-suit'},'hard').suit,'clubs');
 assert.equal(chooseCrazyEightsComputer({...v,legal:[],stockCount:0,recyclable:false},'hard').type,'pass');
});
