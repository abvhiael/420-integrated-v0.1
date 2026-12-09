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

test('recovery resumes authoritative continuation and computer turns; terminal result cannot regress',async()=>{
 const f=fixture(),c=f.c;await c.refresh(id);
 let view={...checkersPreviewState(),board:Array.from({length:64},(_,i)=>i===17?'b':i===26?'r':i===44?'r':i===62?'R':'')};
 let sequence=1,moves=[],actions=[],reason='',offline=false;
 const base=c.client.request;
 c.client.request=async p=>{
  if(offline)return {status:503};
  if(p.endsWith('/'+id))return env({session:{id,roomId,gameId:'checkers',seatCount:2,viewerSeat:0,sequence,status:view.phase==='finished'?'finished':'active',turnSeat:view.turn===null?null:['black','red'].indexOf(view.turn),winnerSeat:view.winner===null?null:['black','red'].indexOf(view.winner),privateView:view}});
  if(p.endsWith('/checkers-actions'))return env({sequence,actions});
  if(p.endsWith('/checkers-players'))return env({sequence,players:[{seat:0,kind:'human',name:'Player'},{seat:1,kind:'bot',name:'Computer',difficulty:'hard'}]});
  if(p.endsWith('/checkers-history'))return env({sequence,moves,reason});
  return base(p);
 };
 c.reset();await c.refresh(id);
 const advance=(seat,from,to,patch)=>{sequence++;moves=[...moves,{sequence,seat,type:'move',from,to}];view={...view,revision:sequence-1,...patch};};
 offline=true;await c.refresh(id);assert.equal(c.state.status,'recovering');
 advance(0,17,35,{continuation:35,board:view.board.map((p,i)=>i===17||i===26?'':i===35?'b':p)});
 actions=[{type:'move',from:35,to:53}];offline=false;await c.refresh(id);
 assert.equal(c.state.status,'ready');assert.equal(c.state.session.view.continuation,35);assert.deepEqual(c.state.actions,actions);
 advance(0,35,53,{continuation:null,turn:'red',board:view.board.map((p,i)=>i===35||i===44?'':i===53?'b':p)});actions=[];await c.refresh(id);
 offline=true;await c.refresh(id);assert.equal(c.state.session.view.turn,'red');
 advance(1,62,55,{turn:'black',board:view.board.map((p,i)=>i===62?'':i===55?'R':p)});offline=false;await c.refresh(id);
 assert.equal(c.state.session.view.turn,'black');assert.equal(c.state.session.sequence,4);
 const active=view;sequence++;moves=[...moves,{sequence,seat:0,type:'resign'}];view={...view,revision:4,phase:'finished',turn:null,winner:'red'};reason='resignation';await c.refresh(id);
 assert.equal(c.state.session.view.winner,'red');offline=true;await c.refresh(id);assert.equal(c.state.session.view.phase,'finished');
 offline=false;view=active;sequence=4;moves=moves.slice(0,3);reason='';await c.refresh(id);assert.equal(c.state.session.view.phase,'finished');assert.equal(c.state.status,'recovering');
});

test('CK-7.3 a hanging transport is bounded and the same match can recover',async()=>{
 const c=new CheckersController({enabled:true,timeoutMs:10,fetchImpl:()=>new Promise(()=>{})});
 await c.refresh(id);assert.equal(c.state.status,'recovering');assert.equal(c.state.failure,'timeout');assert.equal(c.busy,false);
 const f=fixture();await f.c.refresh(id);
 f.fail('/v1/me',503);await f.c.refresh(id);assert.equal(f.c.state.failure,'503');assert.equal(f.c.state.session.id,id);
 f.fail('/'+id,502);await f.c.refresh(id); // identity is restored, match endpoint unavailable
 assert.equal(f.c.state.failure,'502');assert.equal(f.c.state.session.id,id);
 f.recover();await f.c.refresh(id);assert.equal(f.c.state.status,'ready');assert.equal(f.c.state.failure,null);
});
