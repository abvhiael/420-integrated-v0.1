import {test} from 'node:test';
import assert from 'node:assert/strict';
import {DECK,applyAction,legalCards} from '../core/crazy-eights-engine.js';
import {crazyEightsView,renderCrazyEightsTable} from '../core/crazy-eights-ui.js';
function fixture(hands,top='3:hearts'){
 const discard=[top],used=new Set([...hands.flat(),top]);
 return {hands,discard,stock:DECK.filter(c=>!used.has(c)),activeSuit:top.split(':')[1],dealer:3,turn:0,phase:'play',direction:1,pendingDraw:0,announcement:'',blockedPasses:0,outcome:null,rng:42};
}
const play=(s,card)=>applyAction(s,s.turn,{type:'play',card});
const conserve=s=>assert.deepEqual([...s.hands.flat(),...s.discard,...s.stock].sort(),[...DECK].sort());
test('four twos stack across suits and penalty is not automatically played',()=>{
 let s=fixture([['2:hearts','3:clubs'],['2:clubs','4:clubs'],['2:diamonds','5:clubs'],['2:spades','6:clubs']]);
 for(const [i,c] of ['2:hearts','2:clubs','2:diamonds','2:spades'].entries()){
  s=play(s,c);assert.equal(s.pendingDraw,2*(i+1));assert.equal(s.announcement,'+'+2*(i+1)+' cards');conserve(s);
 }
 assert.deepEqual(legalCards(s,0),[]);assert.throws(()=>applyAction(s,0,{type:'pass'}));
 s=applyAction(s,0,{type:'draw'});assert.equal(s.hands[0].length,9);assert.equal(s.pendingDraw,0);assert.equal(s.turn,1);conserve(s);
});
test('queen penalties and ace reverse, opening discard inactive',()=>{
 for(const [card,turn,count,notice,dir] of [['Q:spades',2,6,'+5 cards',1],['Q:hearts',2,1,'miss a turn',1],['A:hearts',2,1,'reverse direction',-1]]){
  const s=play(fixture([[card,'3:clubs'],['4:clubs'],['5:clubs']],card==='Q:spades'?'3:spades':'3:hearts'),card);
  assert.equal(s.turn,turn);assert.equal(s.hands[1].length,count);assert.equal(s.announcement,notice);assert.equal(s.direction,dir);conserve(s);
  const html=renderCrazyEightsTable(crazyEightsView(s,s.turn));assert.ok(html.includes(notice));
 }
 const s=fixture([['3:clubs'],['4:clubs']],'2:hearts');assert.equal(s.pendingDraw,0);assert.deepEqual(legalCards(s,0),[]);
});
test('penalty may be accepted instead of stacking; final special card wins',()=>{
 let s=play(fixture([['2:hearts','3:clubs'],['2:clubs','4:clubs']]),'2:hearts');
 assert.deepEqual(legalCards(s,1),['2:clubs']);s=applyAction(s,1,{type:'draw'});assert.equal(s.hands[1].length,4);conserve(s);
 s=play(fixture([['2:hearts'],['4:clubs']]),'2:hearts');assert.equal(s.phase,'complete');assert.equal(s.pendingDraw,0);
});
