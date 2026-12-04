import test from 'node:test';
import assert from 'node:assert/strict';
import {normalizeBackgammonStatistics,renderBackgammonStatistics} from '../core/backgammon-statistics.js';
const zero=()=>({completed:0,wins:0,losses:0,gammons:0,backgammons:0,matchPoints:0,pointsAgainst:0,pipSamples:0,pipTotal:0,averagePips:null});
const make=()=>{
 const t={...zero(),completed:1,wins:1,gammons:1,matchPoints:2,pipSamples:1,averagePips:0};
 return {status:200,data:{onChain:false,wager:false,rewards:false,statistics:{matches:[{id:'11111111-1111-4111-8111-111111111111',status:'finished',viewerSeat:0,opponent:'hard',target:0,scores:[2,0],result:'win',updatedAt:'2026-12-03T20:00:00Z'}],totals:{...t},byOpponent:{human:zero(),easy:zero(),medium:zero(),hard:{...t}},more:false}}};
};
test('verified statistics reconcile scores, opponent totals, sample size and pip averages',()=>{
 assert.ok(normalizeBackgammonStatistics(make()));
 for(const mutate of [s=>s.totals.wins++,s=>s.byOpponent.hard.matchPoints++,s=>s.matches[0].scores[0]++,s=>s.totals.averagePips=5,s=>s.matches[0].id='javascript:alert(1)',s=>s.matches[0].opponent='untrusted',s=>s.matches.push(s.matches[0])]){
  const r=make();mutate(r.data.statistics);assert.equal(normalizeBackgammonStatistics(r),null);
 }
 assert.equal(normalizeBackgammonStatistics({status:401}),null);
});
test('completed match history renders only validated text and internal session links',()=>{
 const doc={createElement:tag=>({tag,children:[],textContent:'',append(e){this.children.push(e);}})};
 const root={ownerDocument:doc,children:[],append(e){this.children.push(e);}};
 renderBackgammonStatistics(root,normalizeBackgammonStatistics(make()));
 const flatten=n=>[n,...(n.children||[]).flatMap(flatten)];
 const nodes=flatten(root);
 assert.ok(nodes.some(n=>(n.textContent||'').includes('Computer — hard: 1 wins')));
 assert.ok(nodes.some(n=>(n.textContent||'').includes('Average final-game pips 0.0')));
 assert.equal(nodes.find(n=>n.tag==='a').href,'/games/backgammon/play?session=11111111-1111-4111-8111-111111111111');
});
