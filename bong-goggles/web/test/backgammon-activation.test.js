import {renderGameCatalogue,renderClassicGamePage} from '../core/games-ui.js';
import {renderClassicsCatalogue} from '../core/classics-ui.js';
import test from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {validateRuntimeConfig,BACKGAMMON_RELEASE_EVIDENCE} from '../core/runtime-config.js';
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

test('BG-11 authorized production and independent rollback',()=>{
 const base={...example,environment:'production',socialApiUrl:'https://bg11-fixture.example.org',backgammonReleaseAuthorization:BACKGAMMON_RELEASE_EVIDENCE,features:{...example.features,accountSocial:true,accountGames:true,classicRooms:true,classicCommunications:true,backgammonProduction:true,chessRestricted:true}};
 const enabled=validateRuntimeConfig(base).features;
 assert.equal(enabled.backgammonProduction,true);
 assert.equal(enabled.backgammonRestricted,true);
 for(const key of ['accountSocial','accountGames','classicRooms','classicCommunications','backgammonProduction']){
  assert.equal(validateRuntimeConfig({...base,features:{...base.features,[key]:false}}).features.backgammonProduction,false,key);
 }
 for(const value of [undefined,'invalid','true']){
  assert.equal(validateRuntimeConfig({...base,backgammonReleaseAuthorization:value}).features.backgammonRestricted,false);
 }
 const off=validateRuntimeConfig({...base,features:{...base.features,backgammonProduction:false}}).features;
 assert.equal(off.backgammonRestricted,false);
 assert.equal(off.chessRestricted,true);
 assert.equal(off.classicRooms,true);
 assert.equal(validateRuntimeConfig({...base,socialApiUrl:null}).features.backgammonProduction,false);
});

test('BG-11 public catalogue and landing follow runtime release',()=>{
 for(const render of [renderGameCatalogue,renderClassicsCatalogue]){
  const tile=html=>html.match(/<article\b[^>]*>(?:(?!<\/article>)[\s\S])*?Backgammon(?:(?!<\/article>)[\s\S])*?<\/article>/)?.[0]||'';
  assert.match(tile(render({backgammonEnabled:true})),/Playable · 420ID/);
  assert.doesNotMatch(tile(render({backgammonEnabled:false})),/Playable · 420ID/);
 }
 assert.match(renderClassicGamePage('backgammon',{backgammonEnabled:true}),/Play Backgammon/);
 assert.match(renderClassicGamePage('backgammon'),/Gameplay is not yet released/);
});
