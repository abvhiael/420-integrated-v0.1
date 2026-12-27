import test from 'node:test';
import assert from 'node:assert/strict';
import {BOARD,RULES,newGame,applyCommand,restoreGame} from '../core/potopoly-engine.js';
import {createPotopolyPolicy,publicBotView,actingSeat,reserveFor,DIFFICULTIES} from '../core/potopoly-bot.js';
import {createComputerDriver,createLocalComputerMatch} from '../core/potopoly-computer.js';
const fresh=(n=2)=>newGame(n,197,'policy-fixture');
const command=(s,kind,fields={},actor=actingSeat(s))=>applyCommand(s,{kind,actor,matchId:s.matchId,seq:s.seq,...fields});
const pick=(s,level)=>createPotopolyPolicy(level).decide(publicBotView(s));
test('allowlisted public observation, hidden deck permutations and dice authority',()=>{
 for(const level of DIFFICULTIES){
  const s=fresh(),v=publicBotView(s),other=structuredClone(s);other.decks=other.decks.map(d=>d.slice().reverse());other.matchId='different-seed';other.releaseOwners=[-1,1];
  assert.equal('decks' in v,false);assert.equal('matchId' in v,false);assert.equal('ledger' in v,false);assert.equal('releaseOwners' in v,false);
  assert.deepEqual(publicBotView(other),v);Object.defineProperty(s,'decks',{get(){throw Error('hidden deck read');}});assert.deepEqual(publicBotView(s),v);
  assert.deepEqual(createPotopolyPolicy(level).decide(v),createPotopolyPolicy(level).decide(publicBotView(other)));
 }
 const s=fresh();let calls=0;const d=createComputerDriver(['Hard',null],()=>{calls++;return [1,2];});const x=d.step(s);assert.equal(x.command.kind,'roll');assert.deepEqual([x.command.d1,x.command.d2],[1,2]);assert.equal(calls,1);assert.throws(()=>d.step(s),/STALE/);assert.throws(()=>createComputerDriver(['Easy','Medium'],()=>[0,1]).step(s),/DICE/);
 const human=fresh();human.turn=1;assert.deepEqual(createComputerDriver(['Hard',null],()=>assert.fail('human dice')).step(human),{status:'human',actor:1});
});
test('purchase and auction limits, reserve and difficulty distinctions',()=>{
 for(const level of DIFFICULTIES){
  let s=fresh();s.players[0].position=21;s.phase='buy';assert.equal(pick(s,level).kind,'buy');s.players[0].cash=60;assert.equal(pick(s,level).kind,'auction');
  s=command(s,'auction');s.players[0].cash=0;assert.equal(pick(s,level).kind,'pass');s.players[0].cash=1500;const bid=pick(s,level);assert.equal(bid.kind,'bid');assert.ok(bid.amount<=s.players[0].cash-reserveFor(publicBotView(s),level));
 }
 const s=fresh();s.players[0].position=38;s.phase='buy';s.players[0].cash=300;assert.equal(pick(s,'Easy').kind,'buy');assert.equal(pick(s,'Hard').kind,'auction');
});
test('even building, unmortgage, group acquisition and finite negotiation',()=>{
 for(const level of DIFFICULTIES){
  let s=fresh();for(const k of [21,22,23])s.assets[k].owner=0;const develop=pick(s,level);assert.equal(develop.kind,'develop');const next=command(s,develop.kind,develop);assert.equal(next.assets[develop.space].level,1);
  s=fresh();s.assets[21]={owner:0,mortgaged:true,level:0};assert.equal(pick(s,level).kind,'unmortgage');
  s=fresh();s.assets[21].owner=0;s.assets[22].owner=0;s.assets[23].owner=1;
  const policy=createPotopolyPolicy(level),offer=policy.decide(publicBotView(s));assert.equal(offer.kind,'offer-trade');let pending=command(s,offer.kind,offer);assert.equal(pick(pending,level).kind,'accept-trade');const declined=command(pending,'cancel-trade',{},1);assert.equal(policy.decide(publicBotView(declined)).kind,'roll');
  const accepted=command(pending,'accept-trade',{},1);assert.equal(accepted.assets[23].owner,0);assert.equal(pick(accepted,level).kind,'develop');
  pending=command(s,'offer-trade',{other:1,take:[23],giveCash:1});assert.equal(pick(pending,level).kind,'cancel-trade');
 }
});
test('jackpot-sensitive reserves, lockup release, debt liquidation, bankruptcy and victory',()=>{
 for(const level of DIFFICULTIES){
  let s=fresh();s.players[0].position=34;const baseline=reserveFor(publicBotView(s),level);s.pot=10000;assert.ok(reserveFor(publicBotView(s),level)<baseline);
  s=fresh();s.players[0].locked=true;s.players[0].position=30;s.releaseOwners[0]=0;s.decks[0]=s.decks[0].filter(x=>x!==5);assert.equal(pick(s,level).kind,'use-release');
  s=fresh();s.players[0].position=RULES.chill;s.players[0].cash=1;s.assets[1].owner=0;s=command(s,'roll',{d1:1,d2:1});assert.equal(s.phase,'debt');assert.equal(pick(s,level).kind,'mortgage');s=command(s,'mortgage',{space:1});assert.equal(pick(s,level).kind,'bankrupt');s=command(s,'bankrupt');assert.equal(s.phase,'complete');assert.equal(s.winner,1);assert.deepEqual(createComputerDriver([level,level],()=>assert.fail('victory dice')).step(s),{status:'complete',winner:1});
  s=fresh();s.players[0].position=RULES.chill;s.players[0].cash=0;for(const k of [21,22,23]){s.assets[k].owner=0;s.assets[k].level=1;}s=command(s,'roll',{d1:1,d2:1});assert.equal(pick(s,level).kind,'sell-development');
  s=fresh();s.players[0].position=RULES.chill;s.players[0].cash=100;s.assets[1].owner=0;s=command(s,'roll',{d1:1,d2:1});s=command(s,'mortgage',{space:1});assert.equal(pick(s,level).kind,'settle');s=command(s,'settle');assert.equal(s.pot,150);
 }
});
