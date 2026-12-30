import assert from 'node:assert/strict';
import {test} from 'node:test';
import {readFileSync} from 'node:fs';
import * as E from './engine.mjs';
import {encodeSave,decodeSave,checksum,SAVE_KEY} from './tabletop/persistence.mjs';
import {createTable,timing} from './tabletop/controller.mjs';
const read=name=>JSON.parse(readFileSync(new URL('./testdata/'+name+'.json',import.meta.url),'utf8')).cases;
const canon=v=>v&&typeof v==='object'?Array.isArray(v)?v.map(canon):Object.fromEntries(Object.keys(v).sort().map(k=>[k,canon(v[k])])):v;
const hash=s=>checksum(canon({state:s,legal:E.legalActions(s)}));
test('sixteen canonical JSON fixture families and all full-state replay fingerprints',()=>{
 let count=0;const eq=(a,b)=>{assert.deepEqual(a,b);count++;};
 for(const c of read('deck-and-shuffle')){eq(E.deck,c.deck);eq(E.shuffle(c.seed),{cards:c.cards,state:c.state});}
 for(const c of read('player-configurations'))eq(E.seating(c.seats),c.teams);
 for(const name of ['trump-ranking','non-trump-ranking'])for(const c of read(name))eq(E.rankOrder(c.suit??c.trump,c.trump,c.aceHigh),c.order);
 for(const c of read('effective-suits'))eq(E.effectiveSuit(c.card,c.trump),c.effective);
 for(const c of read('robbing')){eq(E.robber(c.hands,c.turned,c.dealer,true),c.eligible);eq(E.robber(c.hands,c.turned,c.dealer,false),null);}
 for(const name of ['reneging','legal-plays'])for(const c of read(name))eq(E.legalCards(c.hand,c.lead,c.trump,c),c.legal);
 for(const c of read('trick-resolution'))eq(E.trickWinner(c.cards,c.trump,c.aceHigh),c.winner);
 for(const c of read('highest-trump-bonus'))eq(E.highestTrump(c.tricks,c.trump,c.teams),c.bonus);
 for(const c of read('hand-scoring'))eq(E.handAwards(c.mode,c.counts,c.bonusSide,c.doubleSweep),c.award);
 for(const c of read('game-completion'))eq(E.settleScores(c.finish,c.before,c.award),{scores:c.scores,winners:c.winners});
 for(const c of read('house-rules')){if(c.valid)assert.ok(E.createGame(c.config));else assert.throws(()=>E.createGame(c.config));count++;}
 let commands=0,checkpoints=0,rotations=0;const saves=read('save-restore'),rot=read('dealer-rotation');
 for(const c of read('deterministic-replay')){
  let s=E.createGame(c.config);eq(hash(s),c.hashes[0]);
  for(const [revision,[type,seat,card]] of c.actions.entries()){
   const a={type,seat,revision,...(card===null?{}:{card})},previous=s;s=E.dispatch(s,a);eq(hash(s),c.hashes[revision+1]);commands++;
   for(const r of rot.filter(x=>x.id===c.id&&x.revision===s.revision)){eq(s.dealer,r.dealer);eq(previous.dealer,r.previous);rotations++;}
   for(const r of saves.filter(x=>x.id===c.id&&x.revision===s.revision)){eq(hash(E.replay(E.exportReplay(s))),r.hash);eq(s.phase,r.phase);checkpoints++;}
  }
  eq({scores:s.scores,winners:s.winners,revision:s.revision},c.final);
 }
 eq(checkpoints,saves.length);eq(rotations,rot.length);console.log(JSON.stringify({checks:count,commands,checkpoints,rotations}));
});
function fakeClock(){let now=0,id=0;const timers=new Map();return {set(f,t){timers.set(++id,{f,at:now+t});return id;},clear(i){timers.delete(i);},run(t){const end=now+t;for(;;){const next=[...timers].sort((a,b)=>a[1].at-b[1].at)[0];if(!next||next[1].at>end)break;timers.delete(next[0]);now=next[1].at;next[1].f();}now=end;}};}
test('save every committed action; recovery of all presentation stages and legacy migration',()=>{
 let raw,view,clock=fakeClock(),t,checks=0;const stages=new Set();const config={seed:42,seats:4};
 const open=(restored=null)=>createTable({config,difficulty:'standard',botSeed:18,restored,clock,notify:v=>view=v,checkpoint:c=>{raw=encodeSave({...c,preferences:{avatar:19,back:'heritage-tartan',table:'navy'}});}});
 t=open();t.start();
 for(let step=0;step<2000;step++){
  const stage=view.stage,before=view,restored=decodeSave(raw);stages.add(stage);
  t.dispose();clock=fakeClock();t=open(restored);t.start();
  assert.equal(view.stage,stage);assert.deepEqual(view.own,before.own);assert.deepEqual(view.scores,before.scores);assert.deepEqual(view.trick,before.trick);assert.deepEqual(view.history,before.history);checks++;
  if(stage==='dealing')clock.run(timing.deal);
  else if(stage==='hold')clock.run(timing.trick);
  else if(stage==='bot')clock.run(timing.bot);
  else if(stage==='human'){const a=view.legal[0];assert.ok(t.human(a.type,a.card));}
  else if(stage==='hand-summary'||stage==='game-summary')assert.ok(t.acknowledge());
  else if(stage==='finished')break;
  else assert.fail(stage);
 }
 assert.equal(view.stage,'finished');for(const stage of ['dealing','hold','bot','human','hand-summary','game-summary','finished'])assert.ok(stages.has(stage),stage);
 const good=JSON.parse(raw);assert.throws(()=>decodeSave(raw.slice(0,-1)));assert.throws(()=>decodeSave(JSON.stringify({...good,checksum:'00000000'})));
 const {checksum:ignored,...payload}=good;const malformed={...payload,stage:'human'};assert.throws(()=>decodeSave(JSON.stringify({...malformed,checksum:checksum(malformed)})));
 const migrated=decodeSave(JSON.stringify({version:0,replay:good.replay,difficulty:good.difficulty,botSeed:good.botSeed,preferences:good.preferences}));assert.equal(migrated.stage,'game-summary');assert.deepEqual(migrated.state,decodeSave(raw).state);
 console.log(JSON.stringify({recoveryChecks:checks,stages:[...stages],migration:true}));
});
