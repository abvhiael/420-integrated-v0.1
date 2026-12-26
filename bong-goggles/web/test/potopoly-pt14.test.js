import test from 'node:test';
import assert from 'node:assert/strict';
import {createLocalSession,newEnvelope} from '../core/potopoly-local.js';
import {createPotopolyPolicy,publicBotView,actingSeat} from '../core/potopoly-bot.js';
import {layoutCash,MAX_STACKS} from '../core/potopoly-currency.js';
import {createDicePresenter} from '../core/potopoly-dice.js';
import {lowDevice} from '../core/potopoly-display.js';
const seats=[{name:'A',token:0,level:'Hard'},{name:'B',token:1,level:'Medium'}];
const storage={setItem(){}};
test('PT14 worker intents preserve canonical sequence, dice and policy decisions',()=>{
 const e=newEnvelope({mode:'Quick Hit',seats},{seed:1234,matchId:'pt14-worker-parity'}),rollDice=()=>[1,2];
 const sync=createLocalSession(e,{rollDice,storage}),async=createLocalSession(e,{rollDice,storage}),policies=seats.map(s=>createPotopolyPolicy(s.level));
 for(let i=0;i<250&&!sync.value.result;i++){
  const s=async.value.state,ob=async.computerObservation();
  assert.deepEqual(ob.view,publicBotView(s,actingSeat(s)));
  for(const key of ['decks','ledger','matchId','seed','dice','releaseOwners'])assert.ok(!(key in ob.view),key);
  const intent=policies[ob.actor].decide(ob.view);
  const x=async.computerFromIntent(ob,intent),y=sync.computer();
  assert.deepEqual(x.command,y.command);assert.deepEqual(x.state,y.state);
  if(x.reveal){async.acknowledge();sync.acknowledge();}
  if(!async.value.result)assert.throws(()=>async.computerFromIntent(ob,intent),/LOCAL_STALE/);
 }
 assert.ok(sync.value.state.seq>=100||sync.value.result);
});
test('PT14 bounded jackpot and automatic device-quality thresholds',()=>{
 const bills=[100000000,200000000,30000000,40000000,5000000,6000000],stacks=layoutCash('pt14-huge',bills);
 assert.equal(stacks.length,MAX_STACKS);
 assert.deepEqual([1,5,10,25,100,500].map(d=>stacks.filter(s=>s.value===d).reduce((a,s)=>a+s.count,0)),bills);
 assert.equal(lowDevice({navigator:{deviceMemory:4,hardwareConcurrency:8}}),true);
 assert.equal(lowDevice({navigator:{hardwareConcurrency:2}}),true);
 assert.equal(lowDevice({navigator:{deviceMemory:8,hardwareConcurrency:8}}),false);
 assert.equal(lowDevice({navigator:{}}),false);
});
