import test from 'node:test';
import assert from 'node:assert/strict';
import {canonicalDeck,newSeededFixture} from '../core/spades-deck.js';
import {newFixtureMatch} from '../core/spades-match.js';
import {decideSpadesAI,spadesAIInput,spadesPublicKnowledge,SPADES_DIFFICULTIES,SPADES_AI_LIMITS} from '../core/spades-ai.js';
import {readSpadesPreferences,saveSpadesPreferences,PREF_KEY} from '../core/spades-local.js';
const input=(m,s)=>spadesAIInput(m.project(s),s);
function decision(m,s,level){const x=input(m,s),r=decideSpadesAI(x,level),c=r.command;assert.equal(c.seat,s);assert.ok(x.legal.includes(c.type==='bid'?c.bid:c.card));assert.ok(r.diagnostics.rolloutPlays<=SPADES_AI_LIMITS.maxRolloutPlays);assert.ok(r.diagnostics.worlds<=SPADES_AI_LIMITS.worlds);if(level==='hard')assert.ok(r.diagnostics.worlds>0,'valid observation has a feasible hypothetical world');return r;}
function act(m,c){const v=m.project(0);if(c.type==='bid')m.bid(v.matchId,v.version,c.seat,c.bid);else m.play(v.matchId,v.version,c.seat,c.card);}
test('SP-5 projection whitelist excludes every concealed field and remains deterministic',()=>{
 const m=newFixtureMatch('privacy',42),s=m.project(0).active.turn,v=m.project(s),a=spadesAIInput(v,s);
 const poisoned=structuredClone(v);poisoned.hands=[['spades-a'],['clubs-a']];poisoned.active.hands=[['diamonds-a']];poisoned.active.deal={hands:[['hearts-a']]};poisoned.active.opponentHand=['clubs-k'];poisoned.secret='untrusted';
 assert.deepEqual(spadesAIInput(poisoned,s),a);
 for(const l of SPADES_DIFFICULTIES){const r=decideSpadesAI(a,l);assert.deepEqual(r,decideSpadesAI(spadesAIInput(poisoned,s),l));assert.ok(a.legal.includes(r.command.bid));}
 assert.throws(()=>spadesAIInput(v,(s+1)%4));assert.throws(()=>decideSpadesAI(a,'impossible'));
});
test('SP-5 observed off-suit discards imply voids and known high cards are excluded',()=>{
 const x={seat:2,hand:['clubs-a','spades-2'],current:[{seat:0,card:'clubs-k'},{seat:1,card:'hearts-q'}],tricks:[{winner:3,plays:[{seat:3,card:'diamonds-a'},{seat:0,card:'diamonds-2'},{seat:1,card:'diamonds-3'},{seat:2,card:'diamonds-4'}]}]};
 const k=spadesPublicKnowledge(x);assert.ok(k.voids[1].has('clubs'));assert.ok(!k.voids[0].has('clubs'));for(const c of ['clubs-a','clubs-k','diamonds-a','spades-2'])assert.ok(!k.unseen.includes(c));assert.equal(k.remainingTrumps,12);
});
test('SP-5 medium protects partner Nil while easy preserves high card',()=>{
 const hand=['clubs-a','clubs-2','diamonds-2','diamonds-3','diamonds-4','diamonds-5','hearts-2','hearts-3','hearts-4','hearts-5','spades-2','spades-3','spades-4'];
 const x={seat:2,phase:'playing',hand,bids:[0,4,3,3],counts:[12,12,13,13],scores:[0,0],bags:[0,0],taken:[0,0,0,0],current:[{seat:0,card:'clubs-k'},{seat:1,card:'clubs-q'}],tricks:[],broken:false,firstSeat:0,legal:['clubs-a','clubs-2']};
 assert.equal(decideSpadesAI(x,'easy').command.card,'clubs-2');assert.equal(decideSpadesAI(x,'medium').command.card,'clubs-a');
 const hard=decideSpadesAI(x,'hard');assert.ok(hard.diagnostics.worlds>0);assert.ok(hard.diagnostics.rolloutPlays>0);assert.ok(x.legal.includes(hard.command.card));
});
test('SP-5 legacy preference migration and difficulty persistence do not erase manual order',()=>{
 const map=new Map(),store={getItem:k=>map.get(k)??null,setItem:(k,v)=>map.set(k,v)};
 const old={avatar:'greenbuddy',reduced:true,sort:'manual',manual:{matchId:'saved',handNumber:2,cards:['clubs-a','spades-2']}};
 store.setItem(PREF_KEY,JSON.stringify(old));const p=readSpadesPreferences(store);assert.deepEqual(p,{...old,difficulty:'medium'});
 for(const difficulty of SPADES_DIFFICULTIES){const next=saveSpadesPreferences(store,{...p,difficulty});assert.deepEqual(readSpadesPreferences(store),next);assert.deepEqual(next.manual,old.manual);}
 assert.throws(()=>saveSpadesPreferences(store,{...p,difficulty:'invalid'}));
});
test('SP-5 deterministic strategic differentiation across real legal game observations',()=>{
 const m=newFixtureMatch('difference',89),diff={easyMedium:0,mediumHard:0},seen={bidding:0,playing:0},metrics={nilBids:0,hardWorlds:0};
 for(let i=0;i<56;i++){
  const v=m.project(0),s=v.active.turn,x=input(m,s),rs=SPADES_DIFFICULTIES.map(l=>decision(m,s,l)),choices=rs.map(r=>JSON.stringify(r.command));
  if(choices[0]!==choices[1])diff.easyMedium++;if(choices[1]!==choices[2])diff.mediumHard++;
  seen[x.phase]++;metrics.hardWorlds+=rs[2].diagnostics.worlds;if(rs.some(r=>r.command.bid===0))metrics.nilBids++;
  act(m,rs[1].command);
 }
 assert.deepEqual(seen,{bidding:4,playing:52});assert.ok(diff.easyMedium>0);assert.ok(diff.mediumHard>0);assert.ok(metrics.hardWorlds>=56);assert.equal(m.project(0).completedHands,1);console.log('SP-5 differentiation',JSON.stringify({diff,seen,metrics}));
});
