import test from 'node:test';
import assert from 'node:assert/strict';
import {BOARD,RULES,newGame,applyCommand,restoreGame} from '../core/potopoly-engine.js';
import {LOCAL_KEY,QUICK_ROUNDS,newEnvelope,restoreEnvelope,readLocal,writeLocal,createLocalSession,availableActions,managementOptions,tradeOptions,netWorth,outcome,roundsAfter,cardDescription} from '../core/potopoly-local.js';
import {actingSeat} from '../core/potopoly-bot.js';
const mkStorage=()=>{let raw=null;return {getItem:k=>{assert.equal(k,LOCAL_KEY);return raw;},setItem:(k,v)=>{assert.equal(k,LOCAL_KEY);raw=v;}};};
const humans=n=>Array.from({length:n},(_,i)=>({name:'Player '+(i+1),token:i,level:null}));
const envelope=(mode='Classic',n=2)=>newEnvelope({mode,seats:humans(n)},{seed:197,matchId:'local-fixture'});
const cmd=(s,kind,fields={})=>applyCommand(s,{kind,actor:actingSeat(s),seq:s.seq,matchId:s.matchId,...fields});
test('real local human purchase, auction, management, trade, reload and settings',()=>{
 const storage=mkStorage();let dice=[1,2];const legacy=envelope();for(const p of legacy.state.players)p.position=RULES.chill;let session=createLocalSession(legacy,{rollDice:()=>dice,storage});session.save();
 let x=session.human('roll',{d1:6,d2:6,actor:1,seq:100});assert.deepEqual(x.state.dice,[1,2]);assert.equal(x.state.players[0].position,3);
 assert.ok(availableActions(x.state).some(a=>a.kind==='buy'));session.human('buy');assert.equal(session.value.state.assets[3].owner,0);assert.ok(managementOptions(session.value.state,0).some(a=>a.kind==='mortgage'&&a.space===3));
 session.human('mortgage',{space:3});session.human('unmortgage',{space:3});session.human('end');assert.equal(actingSeat(session.value.state),1);
 assert.ok(tradeOptions(session.value.state,0).includes(3));session.human('offer-trade',{other:0,giveCash:350,take:[3]});assert.equal(actingSeat(session.value.state),0);
 session=createLocalSession(readLocal(storage).value,{rollDice:()=>dice,storage});session.human('accept-trade');assert.equal(session.value.state.assets[3].owner,1);
 dice=[1,1];session.human('roll');assert.equal(session.value.state.pot,150);session.human('end');assert.equal(actingSeat(session.value.state),1);
 dice=[1,2];session.human('roll');assert.equal(session.value.state.phase,'buy');session.human('auction');assert.equal(session.value.state.phase,'auction');let before=session.value;
 session=createLocalSession(readLocal(storage).value,{rollDice:()=>dice,storage});assert.deepEqual(session.value,before);session.human('bid',{amount:20});session.human('pass');assert.equal(session.value.state.assets[5].owner,1);
 session.setPreferences({sound:true,motion:'reduce',speed:'step'});assert.deepEqual(readLocal(storage).value,session.value);assert.equal(session.saved,true);
 assert.throws(()=>session.human('draw-card'),/PHASE/);assert.deepEqual(readLocal(storage).value,session.value);
});
test('committed card reveal survives reload and prevents duplicate actions; corrupt save rejected',()=>{
 const storage=mkStorage(),e=envelope();e.state.players[0].position=8;
 let session=createLocalSession(e,{rollDice:()=>[1,2],storage});session.human('roll');assert.equal(session.value.state.phase,'card');const x=session.human('draw-card');assert.ok(x.reveal>=33);assert.ok(cardDescription(x.reveal));
 assert.throws(()=>session.human('end'),/LOCAL_BLOCKED/);session=createLocalSession(readLocal(storage).value,{rollDice:()=>[1,2],storage});assert.equal(session.value.reveal,x.reveal);const before=session.value.state;session.acknowledge();assert.deepEqual(session.value.state,before);assert.equal(session.value.reveal,0);session.acknowledge();assert.deepEqual(session.value.state,before);
 const bad=session.value;bad.state.pot++;storage.setItem(LOCAL_KEY,JSON.stringify(bad));assert.equal(readLocal(storage).value,null);assert.ok(readLocal(storage).error);assert.throws(()=>restoreEnvelope({...e,seats:[e.seats[0],e.seats[0]]}),/LOCAL_SEATS/);
 const unavailable={getItem(){throw Error('denied');},setItem(){throw Error('denied');}};assert.ok(readLocal(unavailable).error);assert.equal(writeLocal(unavailable,e),false);const local=createLocalSession(e,{rollDice:()=>[1,2],storage:unavailable});local.human('roll');assert.equal(local.saved,false);
});
test('debt liquidation, even development and canonical bankruptcy through actual local commands',()=>{
 const storage=mkStorage(),e=envelope();e.state.players[0].cash=1000;for(const k of [21,22,23])e.state.assets[k].owner=0;
 let s=createLocalSession(e,{rollDice:()=>[1,1],storage});s.human('develop',{space:21});assert.equal(s.value.state.assets[21].level,1);assert.ok(!managementOptions(s.value.state,0).some(a=>a.kind==='develop'&&a.space===21));
 const debt=envelope();debt.state.players[0].position=RULES.chill;debt.state.players[0].cash=1;debt.state.assets[1].owner=0;s=createLocalSession(debt,{rollDice:()=>[1,1],storage});s.human('roll');assert.equal(s.value.state.phase,'debt');assert.equal(availableActions(s.value.state).length,0);s.human('mortgage',{space:1});assert.equal(availableActions(s.value.state)[0].kind,'bankrupt');s.human('bankrupt');assert.equal(s.value.result.reason,'last-solvent');assert.deepEqual(s.value.result.winners,[1]);assert.equal(s.value.stats.completed,1);assert.throws(()=>s.human('roll'),/LOCAL_BLOCKED/);s=createLocalSession(readLocal(storage).value,{rollDice:()=>[1,1],storage});assert.equal(s.value.stats.completed,1);
});
test('Quick Hit round accounting, net worth, tie and early victory',()=>{
 const e=envelope('Quick Hit'),s=e.state;s.assets[21]={owner:0,mortgaged:true,level:0};assert.equal(netWorth(s,0),1500+60-33);assert.equal(outcome(s,'Quick Hit',19),null);assert.deepEqual(outcome(s,'Quick Hit',20).winners,[0]);s.assets[21]={owner:-1,mortgaged:false,level:0};assert.deepEqual(outcome(s,'Quick Hit',20).winners,[0,1]);
 s.phase='buy';assert.equal(outcome(s,'Quick Hit',20),null);
 const start=envelope().state,after=structuredClone(start);after.turn=1;after.round++;assert.equal(roundsAfter(start,after,0),0);const wrap=structuredClone(after);wrap.turn=0;wrap.round++;assert.equal(roundsAfter(after,wrap,0),1);
 const extra=structuredClone(start);extra.cardExtra=1;const extraNext=structuredClone(extra);extraNext.round++;extraNext.cardExtra=0;assert.equal(roundsAfter(extra,extraNext,0),0);
});
const random=seed=>()=>{seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return seed>>>0;};
test('complete actual local controller matches: Classic and Quick Hit, mixed computer and reload',()=>{
 for(const [mode,levels,seed] of [['Classic',['Easy','Medium'],279],['Quick Hit',['Hard','Medium','Easy','Hard'],541]]){
  const storage=mkStorage(),next=random(seed^0x9e3779b9),die=()=>{let n;do{n=next();}while(n>=4294967292);return n%6+1;},rollDice=()=>[die(),die()];
  const seats=levels.map((level,token)=>({name:level+' '+token,token,level})),initial=newEnvelope({mode,seats},{seed,matchId:'local-'+mode.replace(' ','')});let session=createLocalSession(initial,{rollDice,storage}),count=0;
  while(!session.value.result&&count<5000){if(session.value.reveal)session.acknowledge();session.computer();count++;if(count===50){const v=session.value;session=createLocalSession(readLocal(storage).value,{rollDice,storage});assert.deepEqual(session.value,v);}}
  const e=session.value;assert.ok(e.result);assert.equal(e.stats.completed,1);assert.equal(e.stats.commands,count);assert.equal(e.stats.classic,mode==='Classic'?1:0);assert.equal(e.stats.quick,mode==='Quick Hit'?1:0);if(mode==='Classic')assert.equal(e.state.phase,'complete');else if(e.result.reason==='round-limit')assert.equal(e.rounds,QUICK_ROUNDS);assert.deepEqual(readLocal(storage).value,e);console.log(JSON.stringify({mode,commands:count,rounds:e.rounds,result:e.result}));
 }
});
