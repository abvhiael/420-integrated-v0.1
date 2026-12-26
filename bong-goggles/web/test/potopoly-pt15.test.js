import test from 'node:test';
import assert from 'node:assert/strict';
import {BOARD,RULES,newGame,restoreGame,applyCommand} from '../core/potopoly-engine.js';
import {previewCashCommand} from '../core/potopoly-currency-preview.js';
import {publicBotView} from '../core/potopoly-bot.js';
const command=(s,kind,extra={})=>({kind,actor:s.turn,seq:s.seq,matchId:s.matchId,...extra});
test('PT15 malicious commands and forged snapshots do not mutate authoritative input',()=>{
 const s=newGame(3,123,'pt15-security'),original=structuredClone(s);
 for(const c of [command(s,'roll',{actor:1,d1:1,d2:2}),command(s,'roll',{d1:7,d2:2}),command(s,'roll',{d1:-1,d2:2}),command(s,'roll',{seq:1,d1:1,d2:2}),command(s,'roll',{matchId:'other',d1:1,d2:2}),command(s,'mortgage',{space:3}),command(s,'offer-trade',{other:1,giveCash:-1}),command(s,'offer-trade',{other:1,give:[3]}),command(s,'offer-trade',{other:1,giveCash:1501})]){
  assert.throws(()=>applyCommand(s,c));assert.deepEqual(s,original);
 }
 for(const mutate of [x=>x.players[0].cash=-1,x=>x.assets[0].owner=0,x=>x.assets[3].owner=99,x=>x.decks[0][0]=x.decks[0][1],x=>x.pot=100,x=>x.potBills[0]=1]){
  const bad=structuredClone(s);mutate(bad);assert.throws(()=>restoreGame(bad));
 }
 const v=publicBotView(s);for(const k of ['decks','releaseOwners','ledger','matchId','dice','payments'])assert.ok(!(k in v),k);
});
test('PT15 replay and forged jackpot inventory cannot duplicate collection',()=>{
 let s=newGame(3,420,'pt15-jackpot');s=previewCashCommand(s,'payment');s=previewCashCommand(s,'payment');
 s.players[0].position=37;s.phase='roll';s.extra=false;s.streak=0;s.cardExtra=0;s.dice=[0,0];s.deck='';
 s=restoreGame(s);const c=command(s,'roll',{d1:1,d2:2}),next=applyCommand(s,c);
 assert.equal(next.pot,0);assert.equal(next.ledger.at(-1).reason,'chill');assert.equal(next.ledger.at(-1).amount,300);
 assert.throws(()=>applyCommand(next,c),/STALE/);
 const bad=structuredClone(next);bad.ledger.push(structuredClone(bad.ledger.at(-1)));assert.throws(()=>restoreGame(bad),/LEDGER/);
});
