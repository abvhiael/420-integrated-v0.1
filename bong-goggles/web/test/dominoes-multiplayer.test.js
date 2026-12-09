import test from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {validateRuntimeConfig,DOMINOES_RELEASE_EVIDENCE} from '../core/runtime-config.js';
import {renderApplicationShell} from '../core/app-shell.js';
import {resolveRoute} from '../core/routes.js';
import {normalizeClassicRoom,validDominoesFormat} from '../core/classic-rooms.js';
import {normalizeDominoesSession} from '../core/dominoes-network.js';
import {createLocalDominoes,chooseLocalDominoes} from '../core/dominoes-local.js';
import {dominoesLegalView} from '../core/dominoes-ui.js';
const uid=n=>'00000000-0000-4000-8000-'+String(n).padStart(12,'0');
test('DM-6 restricted feature and real application shell routes',async()=>{
 const base=JSON.parse(await readFile(new URL('../runtime-config.example.json',import.meta.url),'utf8'));
 const config={...base,socialApiUrl:'https://social.example.org',features:{...base.features,accountSocial:true,accountGames:true,classicRooms:true,classicCommunications:true,dominoesRestricted:true,dominoesProduction:true}};
 assert.equal(validateRuntimeConfig(config).features.dominoesRestricted,true);
 assert.equal(validateRuntimeConfig({...config,environment:'production'}).features.dominoesRestricted,false);
 assert.equal(validateRuntimeConfig({...config,environment:'production'}).features.dominoesProduction,false);
 for(const flag of ['accountSocial','accountGames','classicRooms','classicCommunications','dominoesRestricted'])assert.equal(validateRuntimeConfig({...config,features:{...config.features,[flag]:false}}).features.dominoesRestricted,false);
 assert.equal(validateRuntimeConfig({...config,socialApiUrl:null}).features.dominoesRestricted,false);
 assert.equal(resolveRoute('/games/rooms/dominoes').roomGameId,'dominoes');
 const intro={pathname:'/games/dominoes',bootstrapState:'ready'};
 assert.match(renderApplicationShell({...intro,dominoesEnabled:true}),/href="\/games\/rooms\/dominoes"/);
 assert.doesNotMatch(renderApplicationShell(intro),/href="\/games\/rooms\/dominoes"/);
 const roomState={status:'ready',rooms:[],friends:[],viewer:uid(1)};
 const roomOptions={pathname:'/games/rooms/dominoes',classicRoomsEnabled:true,classicRoomsState:roomState,dominoesEnabled:true};
 assert.match(renderApplicationShell(roomOptions),/name="dmVariant"/);
 assert.doesNotMatch(renderApplicationShell({...roomOptions,dominoesEnabled:false}),/name="dmVariant"/);
});
test('DM-6 canonical room matrix and invalid teams',()=>{
 let count=0;
 for(const variant of ['block','draw','all-fives'])for(const seats of [2,3,4])for(const target of [50,100,150,200,250])for(const mode of ['individual','partnerships']){
 const format=[variant,mode,target].join(':');
 if(mode==='partnerships'&&seats!==4){assert.equal(validDominoesFormat(format,seats),false);continue;}
 const room={id:uid(1),host:uid(2),gameId:'dominoes',seatCount:seats,visibility:'private',status:'ready',revision:1,variantId:format,invites:[],seats:Array.from({length:seats},(_,index)=>({index,controller:'human',subject:uid(index+2),team:mode==='partnerships'?index%2:index}))};
 assert.equal(normalizeClassicRoom(room,true)?.variantId,format);
 const invalid=structuredClone(room);invalid.seats[0].team=1;assert.equal(normalizeClassicRoom(invalid,true),null);count++;
 }
 assert.equal(count,60);
});
test('DM-6 session projection privacy and malformed envelope rejection',()=>{
 const g=createLocalDominoes({variant:'draw',seatCount:2,target:50,partnerships:false});
 const seat=g.actor(),view=g.view(seat);
 const session={id:uid(1),roomId:uid(2),gameId:'dominoes',seatCount:2,sequence:1,viewerSeat:seat,status:'active',turnSeat:seat,privateView:view};
 const envelope={status:200,data:{onChain:false,wager:false,rewards:false,session}};
 assert.ok(normalizeDominoesSession(envelope,uid(1)));
 assert.equal(normalizeDominoesSession({...envelope,data:{...envelope.data,session:null}},uid(1)),null);
 assert.equal(normalizeDominoesSession(envelope,uid(3)),null);
 for(const secret of ['seed','hands','boneyard']){const copy=structuredClone(envelope);copy.data.session.privateView[secret]=[];assert.equal(normalizeDominoesSession(copy,uid(1)),null);}
 const copy=structuredClone(envelope);copy.data.session.privateView.handCounts[0]=-1;assert.equal(normalizeDominoesSession(copy,uid(1)),null);
});
test('DM-6 anonymous computer match matrix',()=>{
 let matches=0,actions=0;
 for(const variant of ['block','draw','all-fives'])for(const seatCount of [2,3,4])for(const level of ['easy','medium','hard'])for(const partnerships of [false,true]){
 if(partnerships&&seatCount!==4)continue;
 const g=createLocalDominoes({variant,seatCount,target:50,partnerships});
 let steps=0;
 while(g.actor()!==null){
 assert.ok(++steps<8192);const seat=g.actor(),view=g.view(seat);
 const action=chooseLocalDominoes(view,seat,level);
 assert.ok(dominoesLegalView(view,seat).some(m=>JSON.stringify(m)===JSON.stringify(action)));
 g.apply(seat,action);actions++;
 }
 const v=g.view(-1);assert.equal(v.phase,'finished');assert.ok(v.scores[v.winnerTeam]>=50);matches++;
 }
 assert.equal(matches,36);console.log('DM-6 anonymous matches='+matches+' actions='+actions);
});

test('DM-10 production authorization, dependency and rollback gates',async()=>{
 const base=JSON.parse(await readFile(new URL('../runtime-config.example.json',import.meta.url),'utf8'));
 const config={...base,environment:'production',appOrigin:'https://bonggoggles.420integrated.org',socialApiUrl:'https://social.example.org',dominoesReleaseAuthorization:DOMINOES_RELEASE_EVIDENCE,features:{...base.features,accountSocial:true,accountGames:true,classicRooms:true,classicCommunications:true,dominoesProduction:true}};
 assert.equal(validateRuntimeConfig(config).features.dominoesProduction,true);
 assert.equal(validateRuntimeConfig(config).features.dominoesRestricted,true);
 for(const flag of ['accountSocial','accountGames','classicRooms','classicCommunications','dominoesProduction'])assert.equal(validateRuntimeConfig({...config,features:{...config.features,[flag]:false}}).features.dominoesProduction,false);
 for(const auth of [undefined,'invalid'])assert.equal(validateRuntimeConfig({...config,dominoesReleaseAuthorization:auth}).features.dominoesProduction,false);
 assert.equal(validateRuntimeConfig({...config,socialApiUrl:null}).features.dominoesProduction,false);
});
