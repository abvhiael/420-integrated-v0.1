import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {loadFoundationPolicy,requireCapability,externalOrigin} from '../web/core/policy.mjs';
const read=()=>JSON.parse(readFileSync(new URL('../manifest.json',import.meta.url),'utf8'));
test('exact manifest validates; all surfaces inactive and immutable',()=>{
 const m=read(), p=loadFoundationPolicy(m);
 assert.equal(p.slug,'shutterbud');assert.equal(p.apiPrefix,'/api/v1');assert.equal(p.registryId,null);
 assert.equal(p.walletRequiredForSocial,false);assert.equal(p.settlementRequiresCanonicalWallet,true);
 assert.equal(p.launchEnabled,false); assert.equal(p.registered,false);assert.ok(Object.isFrozen(p.capabilities));
 assert.ok(Object.isFrozen(p.serviceOrigins));assert.notEqual(m,p);
 assert.throws(()=>{p.capabilities.payments=true},TypeError);
 for(const k of Object.keys(p.capabilities)){assert.equal(p.capabilities[k],false);assert.throws(()=>requireCapability(p,k),/unavailable/);}
 for(const k of Object.keys(p.serviceOrigins)){assert.equal(p.serviceOrigins[k],null);assert.throws(()=>externalOrigin(p,k),/unavailable/);}
 assert.throws(()=>requireCapability(p,'toString'));assert.throws(()=>externalOrigin(p,'unknown'));
});
test('reject every capability or external origin activation',()=>{
 for(const k of Object.keys(read().capabilities)){const m=read();m.capabilities[k]=true;assert.throws(()=>loadFoundationPolicy(m));}
 for(const k of Object.keys(read().serviceOrigins)){const m=read();m.serviceOrigins[k]='https://example.com';assert.throws(()=>loadFoundationPolicy(m));}
});
test('reject registration, network, financial, auth, malformed and unknown configuration',()=>{
 for(const mutate of [
 m=>m.registered=true,m=>m.registryId='fake',m=>m.chainId=420,m=>m.launchEnabled=true,
 m=>m.walletRequiredForSocial=true,m=>m.settlementRequiresCanonicalWallet=false,
 m=>m.contractAddresses.reward='0x123',m=>m.economicPolicy.rates={photo:1},m=>m.economicPolicy.budget=1,
 m=>m.economicPolicy.creatorRewards='enabled',m=>m.origin='https://evil.example',
 m=>m.database.runtimeRole='postgres',m=>m.apiPrefix='/api/v2',m=>delete m.capabilities.payments,
 m=>m.capabilities.payments='false',m=>m.capabilities.newFlag=false,m=>m.extra=true,
 ]){const m=read();mutate(m);assert.throws(()=>loadFoundationPolicy(m));}
 for(const v of [null,[],{},undefined,'{}'])assert.throws(()=>loadFoundationPolicy(v));
});
test('roadmap and audit evidence pins exist',()=>{
 const road=readFileSync(new URL('../../docs/shutterbud/SHUTTERBUD-ROADMAP.md',import.meta.url),'utf8');
 const audit=JSON.parse(readFileSync(new URL('../../docs/shutterbud/audit.json',import.meta.url),'utf8'));
 for(let i=1;i<=22;i++)assert.ok(road.includes('SB-'+String(i).padStart(2,'0')));
 assert.equal(audit.sources.length,7);
 for(const source of audit.sources)assert.match(source.blob,/^[a-f0-9]{40}$/);
});
