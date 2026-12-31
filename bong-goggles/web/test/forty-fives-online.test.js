import test from 'node:test';
import assert from 'node:assert/strict';
import {ffAcceptMatch,ffCommand,ffConfig,ffAcceptHistory,ffAcceptRematch,ffAcceptAppearance,FF_ACHIEVEMENTS,FF_SEATS,ffTeam} from '../core/forty-fives-online-protocol.js';
import {normalizeClassicRoom} from '../core/classic-rooms.js';
import {renderAccountSocial} from '../core/account-social.js';
import {FF_ART} from '../core/forty-fives-art.js';
const id='11111111-1111-4111-8111-111111111111',other='22222222-2222-4222-8222-222222222222',room='33333333-3333-4333-8333-333333333333',match='44444444-4444-4444-8444-444444444444',req='55555555-5555-4555-8555-555555555555';
const config={preset:'atlantic',turnSeconds:30,options:{scoring:'trick-bonus',finish:'hand-threshold',robbing:true,renege:true,voluntaryTrump:true,aceHigh:false,doubleSweep:false,dealPackets:[3,2]}};
function view(){return {id:match,roomId:room,revision:5,seat:0,status:'active',config:structuredClone(config),seats:[{seat:0,subject:id,team:0},{seat:1,subject:other,team:1}],state:{profile:'45s-atlantic-v1',phase:'rob',engineRevision:3,active:0,dealer:1,handNo:1,trump:'S',turned:'2S',hand:['AS','3D','4C','5H','6H'],handCounts:[5,5],current:[],tricks:[],scores:[0,0],winners:[],teams:[0,1],ledger:[],legalActions:[{type:'rob',seat:0,revision:3,card:'3D'},{type:'decline',seat:0,revision:3}],deadlineMs:100000,presence:[{seat:0,connected:true,substituted:false},{seat:1,connected:true,substituted:false}],mayRob:true}}}
test('all seven canonical room topologies; unrelated games remain bounded',()=>{
 for(const n of FF_SEATS){const r={id:room,host:id,gameId:'45s',visibility:'public',seatCount:n,status:'open',revision:1,invites:[],seats:Array.from({length:n},(_,i)=>({index:i,controller:i?'empty':'human',subject:i?'':id,team:ffTeam(n,i)}))};assert.ok(normalizeClassicRoom(r,true));assert.ok(ffConfig(n,config));if(n>=4){r.seats[1].team=0;assert.equal(normalizeClassicRoom(r,true),null)}}
 assert.equal(normalizeClassicRoom({id:room,host:id,gameId:'45s',seatCount:7,visibility:'public',status:'open',revision:1}),null);
 assert.equal(normalizeClassicRoom({id:room,host:id,gameId:'chess',seatCount:6,visibility:'public',status:'open',revision:1}),null);
});
test('private projection and commands cannot manufacture card or actor authority',()=>{
 const v=view();assert.ok(ffAcceptMatch(v,{viewer:id}));assert.deepEqual(ffCommand(v,'rob','3D',req),{version:1,requestId:req,expectedRevision:5,type:'rob',card:'3D'});assert.throws(()=>ffCommand(v,'rob','AS',req));assert.throws(()=>ffCommand(v,'deal',null,req));
 for(const key of ['hands','stock','dead','seed','history','replay']){const bad=view();bad.state[key]=[];assert.equal(ffAcceptMatch(bad,{viewer:id}),false)}
 const spec=view();spec.seat=-1;spec.state.hand=[];spec.state.legalActions=[];spec.state.phase='dealing';spec.state.active=null;spec.state.deadlineMs=0;delete spec.state.mayRob;assert.ok(ffAcceptMatch(spec,{viewer:'66666666-6666-4666-8666-666666666666'}));assert.throws(()=>ffCommand(spec,'heartbeat',null,req));spec.state.hand=['AS'];assert.equal(ffAcceptMatch(spec),false);assert.equal(ffAcceptMatch(v,{viewer:other}),false);assert.equal(ffAcceptMatch(v,{viewer:id,previous:{...v,revision:6}}),false)
});
test('ten approved achievement definitions and profile capability; no local awards',()=>{
 assert.equal(FF_ACHIEVEMENTS.length,10);assert.equal(new Set(FF_ACHIEVEMENTS.map(x=>x.name)).size,10);assert.ok(FF_ACHIEVEMENTS.every(x=>FF_ART.frames[x.frame]));
 const data={history:[],stats:{completed:0,wins:0,losses:0,ties:0,abandoned:0,partnershipWins:0,tricks:0,achievements:[]}};assert.ok(ffAcceptHistory(data));data.stats.achievements=['unverified local save'];assert.equal(ffAcceptHistory(data),false);
 assert.ok(ffAcceptRematch({eligible:2,yes:2,voted:true,vote:true,roomId:room},2));assert.equal(ffAcceptRematch({eligible:2,yes:1,voted:true,vote:true,roomId:room},2),false);assert.ok(ffAcceptAppearance({avatar:19,frame:9}));assert.equal(ffAcceptAppearance({avatar:20,frame:0}),false);
 const state={status:'ready',profile:{displayName:'Test',subject:id},posts:[]};assert.doesNotMatch(renderAccountSocial(state,{enabled:true}),/Forty-Fives statistics/);assert.match(renderAccountSocial({...state,fortyFivesOnline:true},{enabled:true}),/Forty-Fives statistics/);
});
