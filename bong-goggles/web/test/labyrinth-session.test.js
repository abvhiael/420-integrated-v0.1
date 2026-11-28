import test from 'node:test';
import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {LabyrinthSessionController,normalizeLabyrinthSession,LABYRINTH_RULES_HASH} from '../core/labyrinth-session.js';
import {LABYRINTH_MANIFEST_SHA,LABYRINTH_RULES_VERSION} from '../core/labyrinth-cribbage-ui.js';
import {bindLabyrinthRoomStart} from '../core/labyrinth-room-start.js';
const id='10000000-1111-4111-8111-111111111111',room='20000000-2222-4222-8222-222222222222';
const member='30000000-3333-4333-8333-333333333333';
const hash=createHash('sha256').update('labyrinth-cribbage\nv2.0\n'+
 'bc-labyrinth-cribbage-325@2.0.0;manifest-sha256='+LABYRINTH_MANIFEST_SHA+
 ';six-retained;six-crib;four-players-partners-or-individual;325;auto-count;no-muggins').digest('hex');
const view=()=>({gameId:'labyrinth-cribbage',variant:'labyrinth-2p',round:1,phase:'discard',
 dealer:1,turn:0,seat:0,scores:[0,0],hand:[0,1,2,3,4,5,6,7,8],
 cardCounts:[9,9],cribCount:0,discarded:[false,false],starter:-1,pegCount:0,
 pegPile:[],pegged:[[],[]],saidGo:[false,false],lastShow:[],lastAwards:[],
 losers:[],winner:null});
const wire=(v=view(),sequence=1)=>({status:200,data:{onChain:false,wager:false,rewards:false,
 session:{id,roomId:room,gameId:'labyrinth-cribbage',seatCount:2,status:'active',
 rulesVersion:LABYRINTH_RULES_VERSION,rulesHash:LABYRINTH_RULES_HASH,sequence,
 turnSeat:0,deadline:null,winnerSeat:null,updatedAt:'2026-11-23T18:00:00Z',viewerSeat:0,
 privateView:v}}});
test('BC-2.4 Labyrinth session hash is the SHA-256 of the exact compiled v2 Go identity',()=>{
 assert.equal(hash,LABYRINTH_RULES_HASH);
 assert.equal(LABYRINTH_RULES_VERSION,'v2.0');
});
test('BC-2.4 only authenticated server v2 seat snapshots enter the table',()=>{
 assert.ok(normalizeLabyrinthSession(wire(),member)?.view);
 const bad=[
  wire({...view(),deck:[1,2]}),wire({...view(),crib:[7,8]}),
  {...wire(),data:{...wire().data,rewards:true}},
  {...wire(),data:{...wire().data,session:{...wire().data.session,rulesVersion:'v1.0'}}},
  {...wire(),data:{...wire().data,session:{...wire().data.session,rulesHash:'0'.repeat(64)}}},
  {...wire(),data:{...wire().data,session:{...wire().data.session,viewerSeat:1}}},
  {...wire(),data:{...wire().data,session:{...wire().data.session,gameId:'cribbage'}}}
 ];
 for(const v of bad)assert.equal(normalizeLabyrinthSession(v,member),null);
 assert.equal(normalizeLabyrinthSession(wire(),'invalid'),null);
});
test('BC-2.4 maintain private table and reject replay after stale or rejected moves',async()=>{
 const events=[],requests=[];
 let server=wire(),auth=true;
 const fake=async(url,options={})=>{
  const u=new URL(url,'https://fake.local');
  u.pathname=u.pathname.replace(/^\/social-api(?=\/v1\/)/,'');
  requests.push({path:u.pathname,method:options.method||'GET',body:options.body});
  if(u.pathname==='/v1/me')return new Response(JSON.stringify(auth?{
   walletRequired:false,profile:{subject:member}}:{}),{status:auth?200:401,headers:{'Content-Type':'application/json'}});
  if(u.pathname.includes('/classic-sessions/')){
   const action=u.pathname.endsWith('/action');
   if(action){
    // POST remains server authoritative; never accept locally synthesized scores.
    return new Response(JSON.stringify({...server.data}),{status:403,headers:{'Content-Type':'application/json'}});
   }
   return new Response(JSON.stringify(server.data),{status:200,headers:{'Content-Type':'application/json'}});
  }
  return new Response('{}',{status:404,headers:{'Content-Type':'application/json'}});
 };
 const c=new LabyrinthSessionController({enabled:true,fetchImpl:fake,onChange:x=>events.push(x.status)});
 await c.open(id);
 assert.equal(c.state.status,'ready');
 assert.equal(c.state.view.hand.length,9);
 c.select([0,1,2]);
 assert.deepEqual(c.state.selection,[0,1,2]);
 await c.open(id,{quiet:true});
 assert.deepEqual(c.state.selection,[0,1,2],'same-sequence refresh cannot bounce table/menu');
 await assert.rejects(c.act({type:'discard',cards:[0,1,2]}));
 assert.equal(c.state.view,null,'auth revocation must clear private cards');
 assert.equal(c.state.status,'unavailable');
 assert.ok(requests.some(x=>x.path.endsWith('/action')&&x.method==='POST'));
 // A bad local move cannot generate an HTTP action request.
 const before=requests.filter(x=>x.path.endsWith('/action')).length;
 await assert.rejects(c.act({type:'play',card:51}));
 assert.equal(requests.filter(x=>x.path.endsWith('/action')).length,before);
});
test('BC-2.4 My Games only lists verified 325-point matching sessions, no hidden fields',async()=>{
 const sessions=[{id,roomId:room,gameId:'labyrinth-cribbage',rulesVersion:'v2.0',
  rulesHash:LABYRINTH_RULES_HASH,status:'active',sequence:2},
  {id:'40000000-4444-4444-8444-444444444444',roomId:room,gameId:'labyrinth-cribbage',
   rulesVersion:'v1.0',rulesHash:LABYRINTH_RULES_HASH,status:'active',sequence:1},
  {id:'50000000-5555-4555-8555-555555555555',roomId:room,gameId:'cribbage',
   rulesVersion:'v2.0',rulesHash:LABYRINTH_RULES_HASH,status:'active',sequence:1}];
 const fake=async(url)=>{
  const p=new URL(url,'https://fake.local').pathname.replace(/^\/social-api(?=\/v1\/)/,'');
  const data=p==='/v1/me'?{walletRequired:false,profile:{subject:member}}:
   {onChain:false,wager:false,rewards:false,sessions};
  return new Response(JSON.stringify(data),{status:200,headers:{'Content-Type':'application/json'}});
 };
 const c=new LabyrinthSessionController({enabled:true,fetchImpl:fake});
 await c.list();
 assert.equal(c.state.recoverable.length,1);
 assert.equal(c.state.recoverable[0].id,id);
 assert.deepEqual(Object.keys(c.state.recoverable[0]).sort(),['id','roomId','sequence','status']);
});

test('BC-2.4 ready-room host start confirms signed v2 session before opening table',async()=>{
 const host=member,gameRoom={id:room,host:member,gameId:'labyrinth-cribbage',
  status:'ready',seatCount:2,variantId:'labyrinth-2p',
  seats:[{index:0,controller:'human',subject:host},{index:1,controller:'bot'}]};
 let handler=null,changes=0,notice='',startCalls=0;
 const button={setAttribute:()=>{},removeAttribute:()=>{}};
 const form={dataset:{},querySelector:()=>button,addEventListener:(kind,cb)=>{if(kind==='submit')handler=cb}};
 const root={querySelector:()=>form};
 const client={enabled:true,request:async(path,opts)=>{
  if(path==='/v1/me')return {status:200,data:{walletRequired:false,profile:{subject:host}}};
  if(path==='/v1/classic-sessions'){
   startCalls++;
   assert.equal(opts.method,'POST');
   assert.deepEqual(opts.body,{roomId:room});
   return {...wire(),status:201};
  }
  throw Error('unexpected endpoint: '+path);
 }};
 const controller={client,state:{status:'ready',viewer:host,selected:gameRoom},
  emit:x=>{controller.state=x;notice=x.notice}};
 const history={pushState:(_,__,path)=>{assert.equal(path,'/games/labyrinth-cribbage/play?session='+id);changes++}};
 bindLabyrinthRoomStart(root,controller,{history,onRouteChange:()=>changes++});
 assert.equal(typeof handler,'function');
 await handler({preventDefault:()=>{}});
 assert.equal(startCalls,1);
 assert.equal(changes,2);
 assert.equal(notice,'');
 assert.equal(form.dataset.busy,undefined);
});
test('BC-2.4 does not navigate after unverified or unavailable host start',async()=>{
 const roomSeat={id:room,host:member,gameId:'labyrinth-cribbage',status:'ready',
  variantId:'labyrinth-2p',seatCount:2,
  seats:[{index:0,controller:'human',subject:member},{index:1,controller:'bot'}]};
 for(const invalidResponse of [{...wire(),status:201,data:{...wire().data,
   session:{...wire().data.session,rulesVersion:'v1.0'}}},
  {status:404,data:{}}]){
  let handler,notice='',navigated=0;
  const form={dataset:{},querySelector:()=>null,addEventListener:(kind,cb)=>handler=cb};
  const ctrl={client:{enabled:true,request:async path=>path==='/v1/me'?
   {status:200,data:{walletRequired:false,profile:{subject:member}}}:invalidResponse},
   state:{status:'ready',viewer:member,selected:roomSeat},
   emit:s=>{ctrl.state=s;notice=s.notice}};
  bindLabyrinthRoomStart({querySelector:()=>form},ctrl,{
   history:{pushState:()=>navigated++},onRouteChange:()=>navigated++});
  await handler({preventDefault:()=>{}});
  assert.equal(navigated,0);
  if(invalidResponse.status===404)assert.equal(notice,'Labyrinth match start — Required game service or room is unavailable. (HTTP 404)');
  else assert.match(notice,/not confirmed/);
  assert.equal(form.dataset.busy,undefined);
 }
});

test('Labyrinth start survives detached form, background room refresh and bot advancement',async()=>{
 const gameRoom={id:room,host:member,gameId:'labyrinth-cribbage',status:'ready',seatCount:2,variantId:'labyrinth-2p',seats:[{index:0,controller:'human',subject:member},{index:1,controller:'bot'}]};
 for(const outcome of [201,409,503]){
 let handler,duplicate,posts=0,nav=[],release;
 const gate=new Promise(r=>release=r);
 const advanced=wire({...view(),discarded:[false,true],cardCounts:[9,6],cribCount:3},2);
 const ctrl={state:{status:'ready',viewer:member,selected:gameRoom},emit(s){this.state=s;},client:{enabled:true,async request(path,opts){
 if(path==='/v1/me')return {status:200,data:{walletRequired:false,profile:{subject:member}}};
 if(path==='/v1/classic-sessions'&&opts?.method==='POST'){posts++;await gate;return outcome===201?{...advanced,status:201}:{status:outcome,data:null};}
 if(path==='/v1/classic-sessions')return {status:200,data:{onChain:false,wager:false,rewards:false,sessions:[{id,roomId:room,gameId:'labyrinth-cribbage'}]}};
 if(path==='/v1/classic-sessions/'+id)return advanced;
 throw Error(path);
 }}};
 const bind=save=>bindLabyrinthRoomStart({querySelector:()=>({dataset:{},querySelector:()=>null,addEventListener:(_,fn)=>save(fn)})},ctrl,{history:{pushState:(_,__,path)=>nav.push(path)},isCurrentRoom:x=>x===room});
 bind(fn=>handler=fn);bind(fn=>duplicate=fn);
 const pending=handler({preventDefault(){}});await Promise.resolve();await duplicate({preventDefault(){}});ctrl.state={status:'loading'};release();await pending;
 assert.equal(posts,1);assert.deepEqual(nav,['/games/labyrinth-cribbage/play?session='+id]);
 }
});
test('Labyrinth reconnects at same revision without exposing stale cards or sending moves',async()=>{
 let down=false,posts=0;
 const c=new LabyrinthSessionController({enabled:true,fetchImpl:async(url,opts)=>{
 if(opts?.method==='POST')posts++;
 if(down)return new Response('unavailable',{status:503});
 const dto=url.endsWith('/v1/me')?{walletRequired:false,profile:{subject:member}}:wire().data;
 return new Response(JSON.stringify(dto),{headers:{'Content-Type':'application/json'}});
 }});
 await c.open(id);down=true;await c.open(id,{quiet:true});assert.equal(c.state.status,'reconnecting');assert.equal(c.state.session.id,id);assert.equal(c.state.view,null);await assert.rejects(c.act({type:'discard',cards:[0,1,2]}));assert.equal(posts,0);down=false;await c.open(id,{quiet:true});assert.equal(c.state.status,'ready');assert.equal(c.state.view.hand.length,9);
});

test('Labyrinth single-click play and go preempt slow background polls, accept bot-advanced acknowledgement and reject duplicate submissions',async()=>{
 for(const move of [{type:'play',card:0},{type:'go'}]){
  const pegging={...view(),phase:'peg',hand:move.type==='play'?[0,1,2]:[9,10],cardCounts:move.type==='play'?[3,3]:[2,2],discarded:[true,true],cribCount:6,starter:20,pegCount:move.type==='play'?10:30};
  let server=wire(pegging,5),block=false,release,readStarted,posts=0;
  const reading=new Promise(resolve=>{readStarted=resolve;});
  const response=data=>new Response(JSON.stringify(data),{status:200,headers:{'Content-Type':'application/json'}});
  const fake=async(url,options={})=>{
   if(url.endsWith('/v1/me'))return response({walletRequired:false,profile:{subject:member}});
   if(url.endsWith('/action')){
    posts++;const body=JSON.parse(options.body);
    assert.deepEqual(body.move,move);assert.equal(body.expectedSequence,6);
    const updated={...pegging,pegCount:0,hand:move.type==='play'?[1,2]:[9,10],cardCounts:[2,2]};
    server=wire(updated,8);return response(server.data);
   }
   if(block){const old=server.data;readStarted();await new Promise(resolve=>{release=resolve;});return response(old);}
   return response(server.data);
  };
  const c=new LabyrinthSessionController({enabled:true,fetchImpl:fake});
  await c.open(id);assert.equal(c.state.status,'ready');
  block=true;const poll=c.open(id,{quiet:true});await reading;
  const action=c.act(move);
  await assert.rejects(c.act(move));
  await action;assert.equal(posts,1);assert.equal(c.state.session.sequence,8);
  release();await poll;assert.equal(c.state.session.sequence,8);
  assert.equal(c.state.submitting,false);assert.equal(c.state.status,'ready');
 }
});
