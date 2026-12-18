import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {validateRuntimeConfig,HEARTS_RELEASE_EVIDENCE} from '../core/runtime-config.js';
const source=JSON.parse(readFileSync(new URL('../runtime-config.example.json',import.meta.url)));
const config=()=>({...source,environment:'production',appOrigin:'https://bonggoggles.420integrated.org',socialApiUrl:'https://bonggoggles-social.onrender.com',heartsReleaseAuthorization:HEARTS_RELEASE_EVIDENCE,features:{...source.features,accountSocial:true,accountGames:true,classicRooms:true,classicCommunications:true,heartsProduction:true}});
test('HR-10 production requires qualified evidence and authenticated dependencies; rollback fails closed',()=>{
 const cfg=config();
 assert.equal(validateRuntimeConfig(cfg).features.heartsProduction,true);
 assert.equal(validateRuntimeConfig(cfg).features.heartsRestricted,true);
 for(const key of ['accountSocial','accountGames','classicRooms','classicCommunications','heartsProduction']){
  const off=config();off.features[key]=false;assert.equal(validateRuntimeConfig(off).features.heartsRestricted,false,key);
 }
 for(const authorization of [undefined,'invalid']){
  const off=config();off.heartsReleaseAuthorization=authorization;assert.equal(validateRuntimeConfig(off).features.heartsProduction,false);
 }
 const off=config();off.socialApiUrl=null;assert.equal(validateRuntimeConfig(off).features.heartsProduction,false);
 assert.equal(validateRuntimeConfig(source).features.heartsProduction,false);
});
