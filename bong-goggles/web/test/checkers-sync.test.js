import {test} from 'node:test';
import assert from 'node:assert/strict';
import {CheckersController} from '../core/checkers-session.js';
import {checkersPreviewState} from '../core/checkers-board.js';
const id='40000000-4444-4444-8444-444444444444',actor='50000000-5555-4555-8555-555555555555',roomId='60000000-6666-4666-8666-666666666666';
const env=data=>({status:200,data:{onChain:false,wager:false,rewards:false,...data}});
function setup(action){
 const c=new CheckersController({enabled:true});c.actor=actor;
 c.state={status:'ready',session:{id,sequence:1,seat:0},actions:[action],players:{},history:[]};
 c.principal=async()=>({subject:actor});c.refresh=async()=>{};
 return c;
}
test('ambiguous failure retains identical command; explicit acknowledgement clears it',async()=>{
 const c=setup({type:'move',from:17,to:24});const bodies=[];
 c.client={request:async(path,{body})=>{bodies.push(structuredClone(body));if(bodies.length===1)return {status:503};return env({acknowledgement:{requestId:body.requestId,sequence:2},session:{id,roomId,gameId:'checkers',seatCount:2,viewerSeat:0,sequence:2,status:'active',turnSeat:0,winnerSeat:null,privateView:checkersPreviewState()}});}};
 assert.equal(await c.act({type:'move',from:17,to:24}),false);
 assert.ok(c.pending);assert.equal(await c.submitPending(c.generation),true);
 assert.deepEqual(bodies[0],bodies[1]);assert.equal(c.pending,null);
});
test('resignation uses dedicated action and conflicting commands are blocked',async()=>{
 const c=setup({type:'resign'});let body;
 c.client={request:async(path,opts)=>{body=opts.body;return {status:503};}};
 assert.equal(await c.act({type:'resign'}),false);
 assert.equal(body.action,'resign');assert.equal('move' in body,false);
 assert.equal(await c.act({type:'resign'}),false);
 c.client.request=async()=>({status:409});
 assert.equal(await c.submitPending(c.generation),false);assert.equal(c.pending,null);
});
test('unbound acknowledgement cannot resolve a command',async()=>{
 const c=setup({type:'move',from:17,to:24});
 c.client={request:async()=>env({acknowledgement:{requestId:actor,sequence:2},session:{id,roomId,gameId:'checkers',seatCount:2,viewerSeat:0,sequence:2,status:'active',turnSeat:0,winnerSeat:null,privateView:checkersPreviewState()}})};
 assert.equal(await c.act({type:'move',from:17,to:24}),false);assert.ok(c.pending);
});
