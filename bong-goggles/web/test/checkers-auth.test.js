import {test} from 'node:test';
import assert from 'node:assert/strict';
import {CheckersController} from '../core/checkers-session.js';
import {checkersPreviewState} from '../core/checkers-board.js';
const id='40000000-4444-4444-8444-444444444444',roomId='50000000-5555-4555-8555-555555555555',actor='60000000-6666-4666-8666-666666666666';
const env=data=>({status:200,data:{onChain:false,wager:false,rewards:false,...data}});
const profile={status:200,data:{walletRequired:false,profile:{subject:actor,displayName:'Player'}}};
function fixture(){
 let failure=null,meCalls=0;
 const c=new CheckersController({enabled:true});
 c.client={enabled:true,request:async p=>{
  if(p.endsWith('/v1/me'))meCalls++;
  if(failure&&p.endsWith(failure.path))return {status:failure.status};
  if(p.endsWith('/v1/me'))return profile;
  if(p.endsWith('/checkers-actions'))return env({sequence:1,actions:[{type:'resign'}]});
  if(p.endsWith('/checkers-players'))return env({sequence:1,players:[{seat:0,kind:'human',name:'Player'},{seat:1,kind:'human',name:'Opponent'}]});
  if(p.endsWith('/checkers-history'))return env({sequence:1,moves:[],reason:''});
  if(p.endsWith('/presence'))return env({playable:false});
  return env({session:{id,roomId,gameId:'checkers',seatCount:2,viewerSeat:0,sequence:1,status:'active',turnSeat:0,winnerSeat:null,privateView:checkersPreviewState()}});
 }};
 return {c,fail:(path,status)=>{failure={path,status}},recover:()=>{failure=null},calls:()=>meCalls};
}
test('temporary identity and match outages preserve the authenticated match and disable mutations',async()=>{
 const f=fixture(),c=f.c;await c.refresh(id);assert.equal(c.state.status,'ready');
 for(const [path,status] of [['/v1/me',503],['/'+id,502],['/checkers-actions',504],['/checkers-players',429],['/checkers-history',500]]){
  f.fail(path,status);await c.refresh(id);assert.equal(c.state.status,'recovering');assert.equal(c.state.session.id,id);assert.equal(c.actor,actor);assert.deepEqual(c.state.actions,[]);assert.equal(await c.act({type:'resign'}),false);
  f.recover();await c.refresh(id);assert.equal(c.state.status,'ready');
 }
});
test('real account revocation and match access denial remove old projections',async()=>{
 for(const [path,status] of [['/v1/me',401],['/'+id,403],['/checkers-history',404],['/presence',401]]){
  const f=fixture(),c=f.c;await c.refresh(id);f.fail(path,status);await c.refresh(id);
  assert.equal(c.state.status,status===401?'guest':'denied');assert.equal(c.state.session,null);assert.equal(c.actor,null);assert.deepEqual(c.state.actions,[]);
 }
});
test('parallel principal requests share a single live verification',async()=>{
 const f=fixture();await Promise.all([f.c.principal(),f.c.principal(),f.c.principal()]);assert.equal(f.calls(),1);
 await f.c.principal();assert.equal(f.calls(),2);
});
