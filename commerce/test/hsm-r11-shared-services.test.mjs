import test from 'node:test';
import assert from 'node:assert/strict';
import {keccak256,toUtf8Bytes} from 'ethers';
import {CommerceAdmission,SharedServices,conditionalCapabilities} from '../src/shared-services.mjs';
import {setup,published,checkout,seller,buyer,attacker,b32,address} from './fixtures.mjs';
const itemClass=keccak256(toUtf8Bytes('420/MARKET/ITEM/PHYSICAL_GOOD/V1'));
function config(f,product,extra={}){
 const entry={listingId:b32(2),merchantId:b32(1),controller:seller.address.toLowerCase(),generation:'0',category:'synthetic_ordinary_goods',metadataHash:product.metadata_hash,assetRef:b32(13),policyId:b32(40),adapterId:b32(41),reviewDigest:'a'.repeat(64),expiresAt:f.now()+10000};
 return {environment:'local',chainId:'420',commerceAdmission:{schema:'420-commerce-synthetic-admission-v1',chainId:'420',reviewed:true,policyDigest:'b'.repeat(64),requireCompliance:false,entries:[entry]},...extra};
}
test('HSM-R11 no policy denies synthetic publication and checkout, exact reviewed categories and merchant generation permit only native testnet products',async t=>{
 const f=setup();t.after(()=>f.close());const {store,product,listing}=await published(f);
 const cart=f.service.cart(buyer.address,{storeId:store.store_id,lines:[{listingId:b32(2),revision:1,quantity:'1'}]});
 const input={cartId:cart.cart_id,cartVersion:1,idempotencyKey:'hsm-r11-policy-1'};
 f.service.admission=new CommerceAdmission({environment:'local',chainId:'420'},{now:f.now});
 await assert.rejects(()=>f.service.prepare(buyer.address,input),e=>e.code==='commerce_admission_denied');assert.equal(f.db.get('SELECT COUNT(*) AS n FROM checkout_attempts').n,0);
 const c=config(f,product);f.service.admission=new CommerceAdmission(c,{now:f.now});
 Object.assign(listing,{itemClass,assetRef:b32(13),quoteAsset:address(0)});
 assert.equal((await f.service.prepare(buyer.address,input)).attempts.length,1);
 for(const changed of [{itemClass:b32(1)},{metadataHash:b32(8)},{assetRef:b32(14)},{policyId:b32(44)},{quoteAsset:address(100)}]){
  await assert.rejects(()=>f.service.admission.check(f.source,b32(1),awaitMerchant(),b32(2),{...listing,...changed},'PREPARE_ORDER'),e=>e.code==='commerce_admission_denied');
 }
 function awaitMerchant(){return {active:true,status:1,controller:seller.address.toLowerCase()};}
 const prior=await f.source.merchant(b32(1));await assert.rejects(()=>f.service.admission.check(f.source,b32(1),{...prior,status:3},b32(2),listing,'PREPARE_ORDER'),e=>e.code==='commerce_admission_denied');
 f.setController(attacker.address);f.setController(seller.address);await assert.rejects(()=>f.service.prepare(buyer.address,input),e=>e.code==='commerce_merchant_ineligible');
 f.advance(11000);await assert.rejects(()=>f.service.admission.merchantEligible(f.source,b32(1),prior),e=>e.code==='commerce_merchant_ineligible');
 const invalid=structuredClone(c);invalid.commerceAdmission.entries[0].category='real_cannabis';assert.throws(()=>new CommerceAdmission(invalid),e=>e.code==='admission_entry_invalid');
 assert.throws(()=>new CommerceAdmission({...c,environment:'testnet'}),e=>e.code==='compliance_required_for_nonlocal');
 for(const v of Object.values(conditionalCapabilities())){assert.equal(v.status,'DISABLED_UNQUALIFIED');assert.equal(v.executionAuthorized,false);}
});
test('HSM-R11 exact C051 policy assessment is non-authorizing and fails closed for unknown, forged or unavailable approval',async t=>{
 const f=setup();t.after(()=>f.close());const {product,listing}=await published(f);Object.assign(listing,{itemClass,assetRef:b32(13),quoteAsset:address(0)});
 const c=config(f,product,{sharedServices:{compliance:{verified:true,chainId:'420',apiVersion:'c051-v1',origin:'https://compliance.example.invalid'}}});c.commerceAdmission.requireCompliance=true;
 let mode='allow',requests=[];
 const a=new CommerceAdmission(c,{now:f.now,credential:'c'.repeat(64),fetcher:async(url,options)=>{const request=JSON.parse(options.body);requests.push(request);assert.equal(url.pathname,'/api/v1/evaluate');assert.equal(options.redirect,'error');assert.equal(request.facts_digest,request.operation_ref);assert.equal(request.tenant_id,'420commerce');if(mode==='outage')throw Error('offline');return new Response(JSON.stringify({execution_authorized:mode==='forged',outcome:mode==='deny'?'DENY':mode==='review'?'REVIEW_REQUIRED':'ALLOW',policy_digest:mode==='wrong'?'d'.repeat(64):request.policy_digest,reason:'fixture'}));}});
 const merchant=await f.source.merchant(b32(1));assert.equal((await a.check(f.source,b32(1),merchant,b32(2),listing,'PREPARE_ORDER')).executionAuthorized,false);
 for(mode of ['deny','review','wrong','forged','outage'])await assert.rejects(()=>a.check(f.source,b32(1),merchant,b32(2),listing,'PREPARE_ORDER'));
 assert.equal(requests.length,6);assert.equal(JSON.stringify(requests).includes(seller.address.toLowerCase()),false);
});
test('HSM-R11 Verify contract-source evidence exact binding cannot grant merchant or payout authority',async()=>{
 const identity={address:address(90),codeHash:b32(90)},names={address:address(91),codeHash:b32(91)};
 const c={environment:'local',chainId:'420',identityNames:{identity,names},sharedServices:{verify:{verified:true,chainId:'420',apiVersion:'v1',origin:'https://verify.example.invalid'}}};
 let bad=false;
 const service=new SharedServices(c,{fetcher:async(url)=>{const [, , ,chain,address,codeHash]=url.pathname.split('/'),bindingKey=chain+':'+address+':'+codeHash,recordHash='sha256:'+'a'.repeat(64);return new Response(JSON.stringify({record:{bindingKey,recordHash,deployment:{chainId:Number(chain),address,runtimeCodeHash:codeHash},classification:{class:'FULL_MATCH'}},integration:{bindingKey,recordHash,verificationClass:'FULL_MATCH',canonical:false,registryAuthority:bad,walletAuthority:false}}));}});
 const result=await service.verifyCode();assert.equal(result.status,'SOURCE_EVIDENCE_AVAILABLE');assert.equal(result.authorizesMerchantActions,false);assert.equal(result.authorizesPayout,false);assert.equal(result.results.length,2);
 bad=true;assert.equal((await service.verifyCode()).status,'UNAVAILABLE');assert.equal((await new SharedServices({environment:'local',chainId:'420'}).verifyCode()).status,'NOT_CONFIGURED');
});
