import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {validateRuntimeConfig,GO_FISH_RELEASE_EVIDENCE} from '../core/runtime-config.js';
const source=JSON.parse(readFileSync(new URL('../runtime-config.example.json',import.meta.url)));
const config=()=>({...source,environment:'production',appOrigin:'https://bonggoggles.420integrated.org',socialApiUrl:'https://bonggoggles-social.onrender.com',goFishReleaseAuthorization:GO_FISH_RELEASE_EVIDENCE,features:{...source.features,accountSocial:true,accountGames:true,classicRooms:true,classicCommunications:true,goFishProduction:true}});
test('GF-10 production requires qualified evidence and authenticated dependencies; rollback fails closed',()=>{
 const cfg=config();
 assert.equal(validateRuntimeConfig(cfg).features.goFishProduction,true);
 assert.equal(validateRuntimeConfig(cfg).features.goFishRestricted,true);
 for(const key of ['accountSocial','accountGames','classicRooms','classicCommunications','goFishProduction']){
  const off=config();off.features[key]=false;assert.equal(validateRuntimeConfig(off).features.goFishRestricted,false,key);
 }
 for(const authorization of [undefined,'invalid']){
  const off=config();off.goFishReleaseAuthorization=authorization;assert.equal(validateRuntimeConfig(off).features.goFishProduction,false);
 }
 const off=config();off.socialApiUrl=null;assert.equal(validateRuntimeConfig(off).features.goFishProduction,false);
 assert.equal(validateRuntimeConfig(source).features.goFishProduction,false);
});
