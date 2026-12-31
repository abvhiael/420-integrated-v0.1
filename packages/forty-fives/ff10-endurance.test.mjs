import assert from 'node:assert/strict';
import {test} from 'node:test';
import * as E from './engine.mjs';
import {playBotTurn,difficulties} from './bot.mjs';
import {encodeSave,decodeSave} from './tabletop/persistence.mjs';
const seats=[2,3,4,5,6,8,10];
const variants=[{}, {scoring:'tricks',finish:'immediate'}, {scoring:'trick-bonus',finish:'exact',aceHigh:true}, {scoring:'tricks',doubleSweep:true,dealPackets:[2,3],robbing:false,renege:false,voluntaryTrump:false}];
test('FF10 seeded complete games, randomized legal actions, bots and persisted replay',()=>{
 const q={deterministicGames:0,randomizedLegalPlays:0,computerGames:0,saveResumeCycles:0,actions:0};
 for(let i=0;i<11000;i++){
  const bot=i>=10000,n=seats[i%seats.length],config={seed:(0x93a7d1+Math.imul(i+1,2654435761))>>>0,seats:n,options:variants[Math.floor(i/seats.length)%variants.length]};
  let s=E.createGame(config),rng=(i+1)>>>0,steps=0,restored=false;
  while(s.phase!=='complete'){
   assert.ok(++steps<=10000,'deadlock seed '+config.seed);
   const legal=E.legalActions(s);assert.ok(legal.length,'no legal command');
   const roll=E.randomBelow(rng,legal.length);rng=roll.state;
   const a=legal[roll.value],before=s;
   if(bot&&['trick','rob'].includes(s.phase)){
    s=playBotTurn(s,difficulties[i%difficulties.length],rng);
    assert.ok(legal.some(x=>JSON.stringify(x)===JSON.stringify(s.history.at(-1))),'illegal computer action');
   }else{s=E.dispatch(s,a);if(before.phase==='trick')q.randomizedLegalPlays++;}
   assert.ok(E.assertState(s),'card and score invariants');
   assert.equal(new Set(s.ledger.map(x=>x.key)).size,s.ledger.length,'duplicate scoring event');
   q.actions++;
   if(i<250&&!restored&&['trick','rob'].includes(s.phase)){
    const stage=s.active===0?'human':'bot',raw=encodeSave({state:s,stage,difficulty:'standard',botSeed:rng,preferences:{}});
    const resumed=decodeSave(raw);assert.deepEqual(resumed.state,s);assert.equal(resumed.stage,stage);s=resumed.state;restored=true;q.saveResumeCycles++;
   }
  }
  assert.ok(s.winners.length,'no winner');if(bot)q.computerGames++;else q.deterministicGames++;
  if(i%100===0)assert.deepEqual(E.replay(E.exportReplay(s)),s);
  if((i+1)%1000===0)console.log('FF10 progress',JSON.stringify(q));
 }
 assert.equal(q.deterministicGames,10000);assert.equal(q.computerGames,1000);assert.ok(q.randomizedLegalPlays>=100000);assert.equal(q.saveResumeCycles,250);
 console.log('FF10_ENGINE_PASS '+JSON.stringify(q));
});
