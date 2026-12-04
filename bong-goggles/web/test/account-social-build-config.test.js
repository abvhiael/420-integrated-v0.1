import test from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {withAccountSocialBuildFlags,resolveClassicBuildFlags,ACCOUNT_SOCIAL_BUILD_FLAG,CLASSIC_ROOMS_BUILD_FLAG} from '../scripts/account-social-build-config.mjs';
import {validateRuntimeConfig,BACKGAMMON_RELEASE_EVIDENCE} from '../core/runtime-config.js';

const example=JSON.parse(await readFile(new URL('../runtime-config.example.json',import.meta.url),'utf8'));
const accountFlags=['accountSocial','accountMessaging','accountGames','accountXP'];
const withoutAccountFlags=features=>Object.fromEntries(
 Object.entries(features).filter(([name])=>!accountFlags.includes(name)&&name!=='accountMonetization'));

test('Pages account activation flag uses the exact documented variable',()=>{
 assert.equal(ACCOUNT_SOCIAL_BUILD_FLAG,'BG_ACCOUNT_SOCIAL_ACTIVATION');
});

test('BC-0.5 classic rooms require two explicit activation flags',()=>{
 assert.equal(CLASSIC_ROOMS_BUILD_FLAG,'BG_CLASSIC_ROOMS_ACTIVATION');
 for(const v of [undefined,'false'])assert.equal(withAccountSocialBuildFlags(example,'true',v).features.classicRooms,false);
 const enabled=withAccountSocialBuildFlags(example,'true','true');
 assert.equal(enabled.features.classicRooms,true);
 assert.equal(validateRuntimeConfig(enabled).features.classicRooms,true);
 for(const v of [undefined,'false'])assert.throws(()=>withAccountSocialBuildFlags(example,v,'true'),/require qualified account-social/);
 for(const bad of ['TRUE','1',false,' true',null])assert.throws(()=>withAccountSocialBuildFlags(example,'true',bad),/BG_CLASSIC_ROOMS_ACTIVATION/);
});

test('unset and explicit false keep wallet-free features disabled and preserve complete config',()=>{
 for(const setting of [undefined,'false']){
  const value=withAccountSocialBuildFlags(example,setting);
  assert.deepEqual(value,example);
  assert.notEqual(value,example);
  assert.notEqual(value.features,example.features);
  assert.equal(validateRuntimeConfig(value).appOrigin,example.appOrigin);
  assert.equal(value.features.accountMonetization,false);
 }
});

test('opt-in true changes only four wallet-free account flags, never monetization or other features',()=>{
 const before=JSON.stringify(example);
 const value=withAccountSocialBuildFlags(example,'true');
 for(const flag of accountFlags)assert.equal(value.features[flag],true,flag);
 assert.equal(value.features.accountMonetization,false);
 assert.deepEqual(withoutAccountFlags(value.features),withoutAccountFlags(example.features));
 const {features:baseFeatures,...baseProperties}=example;
 const {features:enabledFeatures,...enabledProperties}=value;
 assert.deepEqual(enabledProperties,baseProperties);
 assert.deepEqual(Object.keys(enabledFeatures).sort(),Object.keys(baseFeatures).sort());
 assert.equal(validateRuntimeConfig(value).appOrigin,example.appOrigin);
 assert.equal(JSON.stringify(example),before,'source fixture mutated');
 assert.equal(JSON.parse(JSON.stringify(value)).features.accountXP,true,'config JSON serialization lost flag');
});

test('build activation is strict and rejects ambiguous, empty, non-string and unsafe values',()=>{
 for(const value of ['',null,true,false,1,'1','TRUE','False',' true','true ','0','yes','on','TRUE\n']){
  assert.throws(()=>withAccountSocialBuildFlags(example,value),/BG_ACCOUNT_SOCIAL_ACTIVATION/,String(value));
 }
});

test('build refuses incomplete or malformed runtime configuration',()=>{
 for(const value of [null,{},[],{features:null},{features:[]},{features:'enabled'}]){
  assert.throws(()=>withAccountSocialBuildFlags(value,'true'),/Full BongGoggles runtime config/);
 }
});

// BC-1.8: Pages production-only source activation leaves the independent
// opt-in parser unchanged and always respects explicit operator rollback.
test('BC-1.8 production Pages main activates Classic rooms and messages only with active 420ID',()=>{
 const set=(props)=>resolveClassicBuildFlags(props);
 assert.deepEqual(set({account:'true',pages:'1',branch:'main'}),{rooms:'true',communications:'true'});
 for(const p of [
  {account:'false',pages:'1',branch:'main'},
  {account:'true',pages:'1',branch:'feature/bc-1-8-release-activation-and-live-evidence'},
  {account:'true',pages:'0',branch:'main'},
  {account:'true',branch:'main'},
  {account:'true',pages:'1',branch:'preview'}
 ])assert.deepEqual(set(p),{rooms:undefined,communications:undefined});
 assert.deepEqual(set({account:'true',pages:'1',branch:'main',rooms:'false'}),
  {rooms:'false',communications:undefined});
 assert.deepEqual(set({account:'true',pages:'1',branch:'main',rooms:'true',communications:'false'}),
  {rooms:'true',communications:'false'});
 const enabled=set({account:'true',pages:'1',branch:'main'});
 assert.equal(withAccountSocialBuildFlags(example,'true',enabled.rooms,enabled.communications).features.classicCommunications,true);
 const disabled=set({account:'true',pages:'1',branch:'main',rooms:'false',communications:'false'});
 assert.equal(withAccountSocialBuildFlags(example,'true',disabled.rooms,disabled.communications).features.classicCommunications,false);
});

import {verifyAccountSocialOutput} from '../scripts/verify-account-social-output.mjs';
test('BC-3 output verifier covers Chess default, production, preview, rollback and dependency gates',()=>{
 const main={CF_PAGES:'1',CF_PAGES_BRANCH:'main',BG_ACCOUNT_SOCIAL_ACTIVATION:'true'};
 const preview={...main,CF_PAGES_BRANCH:'preview'};
 const explicit={BG_ACCOUNT_SOCIAL_ACTIVATION:'true',BG_CLASSIC_ROOMS_ACTIVATION:'true',BG_CLASSIC_COMMUNICATIONS_ACTIVATION:'true'};
 for(const [env,enabled,rooms,communications,chess] of [
  [{},false,false,false,false],
  [main,true,true,true,true],
  [preview,true,false,false,false],
  [{...preview,...explicit},true,true,true,false],
  [{...preview,...explicit,BG_CHESS_ACTIVATION:'true'},true,true,true,true],
  [{...main,BG_CHESS_ACTIVATION:'false'},true,true,true,false],
  [{...main,BG_CLASSIC_ROOMS_ACTIVATION:'false'},true,false,false,false],
  [{...main,BG_CLASSIC_COMMUNICATIONS_ACTIVATION:'false'},true,true,false,false],
  [{...main,BG_ACCOUNT_SOCIAL_ACTIVATION:'false'},false,false,false,false],
  [explicit,true,true,true,false]
 ]){
  const out={...example,features:{...example.features,accountSocial:enabled,accountMessaging:enabled,
   accountGames:enabled,accountXP:enabled,classicRooms:rooms,classicCommunications:communications,chessRestricted:chess,wordSaladProduction:env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH==='main'&&communications}};
  const mode=enabled?'enabled':'disabled';
  assert.equal(verifyAccountSocialOutput(example,out,mode,env),chess);
  assert.throws(()=>verifyAccountSocialOutput(example,{...out,features:{...out.features,chessRestricted:!chess}},mode,env),/modified another/);
  assert.throws(()=>verifyAccountSocialOutput(example,{...out,chainId:1},mode,env),/modified another/);
  assert.throws(()=>verifyAccountSocialOutput(example,{...out,features:{...out.features,accountMonetization:true}},mode,env),/modified another/);
 }
 for(const env of [{BG_CHESS_ACTIVATION:'true'},{...main,BG_CLASSIC_ROOMS_ACTIVATION:'false',BG_CHESS_ACTIVATION:'true'},{...main,BG_CLASSIC_COMMUNICATIONS_ACTIVATION:'false',BG_CHESS_ACTIVATION:'true'}]){
  assert.throws(()=>verifyAccountSocialOutput(example,example,env.BG_ACCOUNT_SOCIAL_ACTIVATION==='true'?'enabled':'disabled',env),/Chess requires/);
 }
 for(const bad of ['TRUE','1','',' true'])assert.throws(()=>verifyAccountSocialOutput(example,example,'disabled',{BG_CHESS_ACTIVATION:bad}),/BG_CHESS_ACTIVATION/);
});

test('Word Salad production build verifies independent activation, rollback and dependency boundaries',()=>{
 const main={CF_PAGES:'1',CF_PAGES_BRANCH:'main',BG_ACCOUNT_SOCIAL_ACTIVATION:'true'};
 const base=withAccountSocialBuildFlags(example,'true','true','true');
 for(const [flag,on] of [[undefined,true],['true',true],['false',false]]){
  const env={...main,BG_WORD_SALAD_ACTIVATION:flag};
  const out={...base,features:{...base.features,chessRestricted:true,wordSaladProduction:on}};
  verifyAccountSocialOutput(example,out,'enabled',env);
  assert.equal(validateRuntimeConfig({...out,environment:'production'}).features.wordSaladRestricted,on);
  assert.throws(()=>verifyAccountSocialOutput(example,{...out,features:{...out.features,wordSaladProduction:!on}},'enabled',env),/modified another/);
 }
 assert.throws(()=>verifyAccountSocialOutput(example,example,'disabled',{BG_WORD_SALAD_ACTIVATION:'true'}),/Word Salad requires/);
 assert.throws(()=>verifyAccountSocialOutput(example,example,'disabled',{BG_WORD_SALAD_ACTIVATION:'TRUE'}),/BG_WORD_SALAD_ACTIVATION/);
 const config={...base,environment:'production',features:{...base.features,wordSaladRestricted:true,wordSaladProduction:false}};
 assert.equal(validateRuntimeConfig(config).features.wordSaladRestricted,false);
 assert.equal(validateRuntimeConfig({...config,features:{...config.features,wordSaladProduction:true,classicCommunications:false}}).features.wordSaladRestricted,false);
});

test('BG-11 build verifier rejects unauthorized production, preview and unrelated mutations',()=>{
 const env={CF_PAGES:'1',CF_PAGES_BRANCH:'main',BG_ACCOUNT_SOCIAL_ACTIVATION:'true',
 BG_BACKGAMMON_ACTIVATION:'production',BG_BACKGAMMON_RELEASE_AUTHORIZATION:BACKGAMMON_RELEASE_EVIDENCE,
 BG_SOCIAL_API_URL:'https://bg11-fixture.example.org'};
 const base=withAccountSocialBuildFlags(example,'true','true','true');
 const out={...base,environment:'production',socialApiUrl:env.BG_SOCIAL_API_URL,
 backgammonReleaseAuthorization:BACKGAMMON_RELEASE_EVIDENCE,
 features:{...base.features,chessRestricted:true,wordSaladProduction:true,backgammonProduction:true}};
 verifyAccountSocialOutput(example,out,'enabled',env);
 for(const bad of [{BG_BACKGAMMON_RELEASE_AUTHORIZATION:'invalid'},{CF_PAGES_BRANCH:'preview'},{BG_SOCIAL_API_URL:''},{BG_CLASSIC_COMMUNICATIONS_ACTIVATION:'false'}]){
  assert.throws(()=>verifyAccountSocialOutput(example,out,'enabled',{...env,...bad}),/Unauthorized Backgammon/);
 }
 assert.throws(()=>verifyAccountSocialOutput(example,{...out,features:{...out.features,backgammonProduction:false}},'enabled',env),/modified another/);
 const rollback={...base,features:{...base.features,chessRestricted:true,wordSaladProduction:true}};
 verifyAccountSocialOutput(example,rollback,'enabled',{...env,BG_BACKGAMMON_ACTIVATION:'disabled'});
});
