import {test} from 'node:test';
import assert from 'node:assert/strict';
import {webcrypto} from 'node:crypto';
import {secureDice,createMatch,applyAction,standings} from '../core/rollin-stoned-engine.js';
import {normalizeRollinStonedSession} from '../core/rollin-stoned-network.js';
const id='10000000-1111-4111-8111-111111111111',roomId='20000000-2222-4222-8222-222222222222';
function response(){
 const state=createMatch({variant:'deluxe',players:4});
 return {status:200,data:{onChain:false,wager:false,rewards:false,session:{id,roomId,gameId:'rollin-stoned',seatCount:4,viewerSeat:0,sequence:1,status:'active',turnSeat:0,winnerSeat:null,privateView:{seat:0,variant:'deluxe',players:4,revision:0,round:1,phase:'active',turn:0,rolls:0,dice:[0,0,0,0,0],held:[false,false,false,false,false],cards:structuredClone(state.cards),scores:[0,0,0,0],standings:standings(state),winner:null}}}};
}
test('reject manipulated authoritative projections',()=>{
 assert.ok(normalizeRollinStonedSession(response(),id));
 for(const mutate of [
 r=>r.data.onChain=true,
 r=>r.data.session.privateView.seed='secret',
 r=>r.data.session.privateView.cards[0][0].cells[0]=50,
 r=>r.data.session.privateView.cards[0][0].cells[8]=26,
 r=>r.data.session.privateView.cards[0][0].repeats=1,
 r=>r.data.session.privateView.scores[0]=999,
 r=>r.data.session.privateView.round=999,
 r=>r.data.session.privateView.dice[0]=6,
 r=>r.data.session.privateView.held[0]=true,
 r=>r.data.session.viewerSeat=1,
 r=>r.data.session.winnerSeat=4,
 r=>r.data.session.status='finished'
 ]){const r=response();mutate(r);assert.equal(normalizeRollinStonedSession(r,id),null);}
});
test('entropy rejection sampling and bounded failure',()=>{
 let calls=0;
 assert.deepEqual(secureDice(5,{getRandomValues(a){calls++;a.fill(255);if(calls===2)a.set([0,1,2,3,251]);return a;}}),[1,2,3,4,6]);
 assert.equal(calls,2);
 calls=0;assert.throws(()=>secureDice(1,{getRandomValues(a){calls++;a.fill(255);return a;}}),/Entropy provider unavailable/);assert.equal(calls,128);
 const counts=Array(6).fill(0);for(let i=0;i<10000;i++)for(const d of secureDice(5,webcrypto))counts[d-1]++;
 const chi=counts.reduce((s,n)=>s+(n-50000/6)**2/(50000/6),0);assert.ok(chi<40);console.log('RS9 browser entropy samples=50000 chiSquare='+chi);
});
test('wallet-free local actions cannot overwrite scores or advance illegally',()=>{
 const before=createMatch({variant:'classic',players:2});
 assert.throws(()=>applyAction(before,1,{type:'roll',revision:0,values:[1,2,3,4,5]}));
 const rolled=applyAction(before,0,{type:'roll',revision:0,values:[1,2,3,4,5]});
 assert.throws(()=>applyAction(rolled,0,{type:'score',revision:1,column:0,category:'chance',score:999}));
 const scored=applyAction(rolled,0,{type:'score',revision:1,column:0,category:'chance'});
 assert.equal(scored.cards[0][0].cells[11],15);assert.equal(scored.turn,1);
 assert.equal(before.cards[0][0].cells[11],null);
});
