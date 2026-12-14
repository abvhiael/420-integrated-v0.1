import test from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {resolveRoute,routeAccess} from '../core/routes.js';
import {renderApplicationShell} from '../core/app-shell.js';
import {validateRuntimeConfig} from '../core/runtime-config.js';

test('RS6 canonical lobby route renders authenticated creation only with restricted activation',async()=>{
 const pathname='/games/rooms/rollin-stoned',route=resolveRoute(pathname);
 assert.equal(route.id,'classic-rooms');assert.equal(route.roomGameId,'rollin-stoned');
 assert.equal(routeAccess(route,{connected:false}).allowed,true);
 const config=JSON.parse(await readFile(new URL('../runtime-config.example.json',import.meta.url),'utf8'));
 config.socialApiUrl='https://social.fixture.example';
 Object.assign(config.features,{accountSocial:true,accountGames:true,classicRooms:true,classicCommunications:true,rollinStonedRestricted:true});
 const features=validateRuntimeConfig(config).features;
 assert.equal(features.rollinStonedRestricted,true);
 const state={status:'ready',viewer:'10000000-1111-4111-8111-111111111111',rooms:[],friends:[],selected:null};
 const shell=(classicRoomsState,rollinStonedEnabled)=>renderApplicationShell({pathname,classicRoomsState,classicRoomsEnabled:features.classicRooms,rollinStonedEnabled});
 const html=shell(state,true);
 assert.match(html,/data-classic-room-create/);assert.match(html,/name="seatCount"/);
 assert.match(html,/value="rollin-stoned" selected/);assert.match(html,/name="rsFormat"/);
 for(const format of ['classic','double','triple','deluxe'])assert.ok(html.includes('value="'+format+'"'));
 assert.doesNotMatch(shell(state,false),/data-classic-room-create/);
 assert.doesNotMatch(shell({status:'guest'},true),/data-classic-room-create/);
 assert.doesNotMatch(shell({status:'loading'},true),/data-classic-room-create/);
 config.environment='production';assert.equal(validateRuntimeConfig(config).features.rollinStonedRestricted,false);
});
