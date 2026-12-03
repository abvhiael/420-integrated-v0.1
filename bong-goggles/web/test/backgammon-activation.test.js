import test from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {validateRuntimeConfig} from '../core/runtime-config.js';
const example=JSON.parse(await readFile(new URL('../runtime-config.example.json',import.meta.url),'utf8'));
test('BG-7 production activation fails closed; restricted mode requires every dependency',()=>{
 const base={...example,appOrigin:'https://bonggoggles.420integrated.org',socialApiUrl:'https://bg7-fixture.example.org',features:{...example.features,accountSocial:true,accountGames:true,classicRooms:true,classicCommunications:true,backgammonRestricted:true,backgammonProduction:true}};
 for(const environment of ['production','staging','testnet']){
  const features=validateRuntimeConfig({...base,environment}).features;
  assert.equal(features.backgammonProduction,false);
  assert.equal(features.backgammonRestricted,environment!=='production');
 }
 for(const key of ['accountSocial','accountGames','classicRooms','classicCommunications','backgammonRestricted']){
  assert.equal(validateRuntimeConfig({...base,environment:'staging',features:{...base.features,[key]:false}}).features.backgammonRestricted,false,key);
 }
 assert.equal(validateRuntimeConfig({...base,environment:'staging',socialApiUrl:null,features:{...base.features,publicDiscoverFeed:false}}).features.backgammonRestricted,false);
});
