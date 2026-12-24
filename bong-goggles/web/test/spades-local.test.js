import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {RULESET,REVISION,newSeededFixture,nextSeededFixture,newSecureDeal} from '../core/spades-deck.js';
import {newFixtureMatch} from '../core/spades-match.js';
import {openSpadesLocal,restoreSpadesLocal,localSpadesView,readSpadesPreferences,saveSpadesPreferences,manualSpadesOrder,spadesPracticeCommand,SAVE_KEY,PREF_KEY} from '../core/spades-local.js';
const data=JSON.parse(readFileSync(new URL('../../../docs/games/classics/spades/spades-v1-match-vectors.json',import.meta.url)));
function storage(){const map=new Map();return {fail:false,getItem:k=>map.get(k)??null,setItem(k,v){if(this.fail)throw Error('quota exceeded');map.set(k,String(v));}};}
const clone=structuredClone;
function journal(){return {schema:1,ruleset:RULESET,revision:REVISION,id:'local-fixture',deals:[newSeededFixture(data.seed)],commands:[]};}
function actualFixture(){
 const j=journal(),m=newFixtureMatch(j.id,data.seed),snapshots=[];
 const capture=()=>snapshots.push({raw:JSON.stringify(j),views:[0,1,2,3].map(s=>m.project(s))});
 capture();
 for(const row of data.rows){
  for(let i=0;i<4;i++){const v=m.project(0),seat=v.active.turn,bid=row.bids[seat];m.bid(j.id,v.version,seat,bid);j.commands.push({type:'bid',seat,bid});if(i===1&&row.handNumber===1)capture();}
  for(let i=0;i<52;i++){const v=m.project(0),seat=v.active.turn,card=m.project(seat).active.legalPlays[0];m.play(j.id,v.version,seat,card);j.commands.push({type:'play',seat,card});if(i===4&&row.handNumber===1)capture();}
  const v=m.project(0);assert.deepEqual(v.scores,row.scores);assert.deepEqual(v.bags,row.bags);assert.equal(v.phase,row.phase);
  if(row.handNumber===1||v.phase==='match-complete')capture();
  if(v.canAdvance){j.deals.push(nextSeededFixture((data.seed+row.handNumber)>>>0,v.dealer));m.advance(j.id,v.version);j.commands.push({type:'advance'});}
 }
 return snapshots;
}
test('SP-4 replay exact match state at bidding, mid-trick, settlement and match completion',()=>{
 const cases=actualFixture();assert.equal(cases.length,5);
 for(const {raw,views} of cases){const {match}=restoreSpadesLocal(raw);assert.deepEqual([0,1,2,3].map(s=>match.project(s)),views);}
 assert.equal(cases.at(-1).views[0].summary.winnerTeam,1);assert.deepEqual(cases.at(-1).views[0].scores,[561,571]);
});
test('SP-4 fresh secure local game persists each command, resumes and rejects stale tab',()=>{
 const store=storage(),a=openSpadesLocal(store),before=a.project(0),old=store.getItem(SAVE_KEY);assert.equal(before.active.hand.length,13);assert.equal(new Set([0,1,2,3].flatMap(s=>a.project(s).active.hand)).size,52);
 const b=openSpadesLocal(store);assert.deepEqual(b.project(0),before);const seat=before.active.turn;a.act({type:'bid',seat,bid:2});assert.notEqual(store.getItem(SAVE_KEY),old);assert.deepEqual(openSpadesLocal(store).project(0),a.project(0));
 assert.throws(()=>b.act({type:'bid',seat,bid:2}),/another tab/);const snapshot=store.getItem(SAVE_KEY),state=a.project(0);
 assert.throws(()=>a.act({type:'bid',seat,bid:14}));assert.equal(store.getItem(SAVE_KEY),snapshot);assert.deepEqual(a.project(0),state);
 store.fail=true;assert.throws(()=>a.act({type:'bid',seat:state.active.turn,bid:1}),/quota/);assert.equal(store.getItem(SAVE_KEY),snapshot);assert.deepEqual(a.project(0),state);
 store.fail=false;const replacement=openSpadesLocal(store,{replace:true});assert.notEqual(replacement.project(0).matchId,state.matchId);assert.equal(replacement.project(0).completedHands,0);
});
test('SP-4 corrupt, forged, incomplete and stale journals reject without overwriting',()=>{
 const base=journal(),d=base.deals[0],bad=[
 {...base,revision:'foreign'},{...base,scores:[500,0]},{...base,deals:[]},
 {...base,deals:[d,d]}, {...base,commands:[{type:'advance'}]},
 {...base,commands:[{type:'bid',seat:(d.firstSeat+1)%4,bid:1}]},
 {...base,commands:[{type:'play',seat:d.firstSeat,card:'clubs-a'}]},
 {...base,deals:[d,nextSeededFixture(43,d.dealer)]}
 ];
 for(const j of bad){const st=storage(),raw=JSON.stringify(j);st.setItem(SAVE_KEY,raw);assert.throws(()=>openSpadesLocal(st));assert.equal(st.getItem(SAVE_KEY),raw);}
 const dup=clone(base);dup.deals[0].hands[0][0]=dup.deals[0].hands[1][0];assert.throws(()=>restoreSpadesLocal(JSON.stringify(dup)));
});
test('SP-4 sort/manual settings persisted separately and never mutate game state',()=>{
 const st=storage(),a=openSpadesLocal(st),raw=st.getItem(SAVE_KEY),v=a.project(0),hand=localSpadesView(a,readSpadesPreferences(st)).hand;
 const p={...readSpadesPreferences(st),avatar:'greenbuddy',reduced:true,sort:'manual',manual:{matchId:v.matchId,handNumber:v.handNumber,cards:hand.map(x=>x.id).reverse()}};
 saveSpadesPreferences(st,p);assert.deepEqual(readSpadesPreferences(st),p);assert.deepEqual(manualSpadesOrder(hand,p.manual.cards).map(x=>x.id),p.manual.cards);assert.deepEqual(a.project(0),v);assert.equal(st.getItem(SAVE_KEY),raw);
 st.setItem(PREF_KEY,'{"sort":"bad"}');assert.equal(readSpadesPreferences(st).sort,'suit');assert.equal(st.getItem(SAVE_KEY),raw);
});
test('SP-4 basic opponents choose legal actions using only own seat projections',()=>{
 const st=storage(),a=openSpadesLocal(st);
 for(let i=0;i<56;i++){const v=a.project(0),seat=v.active.turn,p=a.project(seat);const c=seat===0?(v.phase==='bidding'?{type:'bid',seat,bid:3}:{type:'play',seat,card:p.active.legalPlays[0]}):spadesPracticeCommand(p,seat);a.act(c);}
 const v=a.project(0);assert.ok(['hand-complete','match-complete'].includes(v.phase));assert.equal(v.completedHands,1);assert.equal(v.lastReview.tricks.length,13);assert.deepEqual(openSpadesLocal(st).project(0),v);
 if(v.canAdvance){a.act({type:'advance'});assert.equal(a.project(0).dealer,(v.dealer+1)%4);assert.equal(a.project(0).handNumber,2);assert.deepEqual(openSpadesLocal(st).project(0),a.project(0));}
});
