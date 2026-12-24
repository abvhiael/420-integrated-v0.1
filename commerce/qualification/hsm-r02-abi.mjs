import test from 'node:test';
import assert from 'node:assert/strict';
import {Interface,AbiCoder,keccak256,toUtf8Bytes} from 'ethers';
import {readFileSync} from 'node:fs';
import {join} from 'node:path';
import {ABIS,refundReadABI,registryABI,payComponents,fixedPrice} from '../src/authority.mjs';
import {arbitrationRegistryABI,linkABIs,ARBITRATION_SERVICE_ID,MARKET_ARBITRATION_DOMAIN,MARKET_ORIGIN_COMPONENT} from '../src/arbitration.mjs';
import {profileABI,nameABI} from '../src/identity-names.mjs';
import {authorityLinks,protocolVersions,canonicalVersionResult,payComponentPreimages} from '../src/authority-spec.mjs';
import {writeABIs,stateABIs} from '../web/core/wallet.js';
import * as pay from '../web/native-pay.js';
import * as buyer from '../web/buyer-order.js';
import {encodeCommerceMerchantTransaction420} from '../../packages/420-sdk/dist/commerce.js';
const root=new URL('../../',import.meta.url),read=p=>readFileSync(new URL(p,root),'utf8');
const artifact=name=>new Interface(JSON.parse(readFileSync(join(process.env.COMMERCE_ARTIFACT_DIR,name+'.sol',name+'.json'),'utf8')).abi);
const signatures=[];
function check(name,abi){
 const canon=artifact(name),iface=Array.isArray(abi)?new Interface(abi):new Interface(abi.fragments.map(fragment=>fragment.format('full')));
 for(const fragment of iface.fragments){
  if(fragment.type!=='function')continue;
  const actual=canon.getFunction(fragment.format('sighash'));
  assert.ok(actual,name+'.'+fragment.name);
  assert.equal(actual.selector,fragment.selector);
  for(const key of ['inputs','outputs'])assert.deepEqual(actual[key].map(x=>x.format('sighash')),fragment[key].map(x=>x.format('sighash')),name+'.'+fragment.name+' '+key);
  signatures.push(name+'.'+fragment.format('sighash'));
 }
}
test('HSM-R02 compiled service, Wallet and native payment ABI compatibility',()=>{
 for(const [name,abi] of Object.entries(ABIS))check(name,abi);
 check('RefundManager420',refundReadABI);check('ProtocolRegistry',registryABI);check('ProtocolRegistry',arbitrationRegistryABI);
 for(const [key,name] of Object.entries({router:'ArbitrationRouter420',policies:'ArbitrationPolicyRegistry420',cases:'ArbitrationCaseRegistry420',rulings:'ArbitrationRulingRegistry420'}))check(name,linkABIs[key]);
 check('Identity420',profileABI);check('Names420',nameABI);
 for(const collection of [writeABIs,stateABIs])for(const [name,abi] of Object.entries(collection))check(name,abi);
 for(const [name,abi] of [['InvoiceRegistry420',pay.invoiceABI],['OrderRegistry420',pay.orderABI],['MerchantRegistry420',pay.merchantABI],['PaymentRegistry420',pay.paymentABI],['PaymentRouter420',pay.routerABI],['OrderRegistry420',buyer.orderABI],['ListingRegistry420',buyer.listingABI],['InventoryReservation420',buyer.inventoryABI]])check(name,abi);
 for(const [name,getter] of authorityLinks)check(name,['function '+getter+'() view returns(address)']);
 // Wallet inline action ABIs: compare exact literal declarations as used by production code.
 const source=read('commerce/web/core/wallet.js');
 const targets={openCase:'ArbitrationCaseRegistry420',submitEvidence:'ArbitrationCaseRegistry420',appeal:'ArbitrationCaseRegistry420',disputeOrder:'OrderRegistry420',getCase:'ArbitrationCaseRegistry420',getPolicy:'ArbitrationRouter420',getOrder:'OrderRegistry420',getService:'ProtocolRegistry',getRegistrationProfile:'ProtocolRegistry'};
 for(const m of source.matchAll(/'function ([A-Za-z]+)\([^'\n]*?'/g)){
  if(targets[m[1]])check(targets[m[1]],[m[0].slice(1,-1)]);
 }
 console.log('Compiled consumed ABI signatures: '+new Set(signatures).size);
 console.log([...new Set(signatures)].sort().join('\n'));
});
test('HSM-R02 exact encoded version layouts and canonical Pay namespace',()=>{
 const solidity=read('contracts/src/pay/PayIds420.sol');
 for(const [name,v] of Object.entries(protocolVersions)){
  const target=name==='Registry'?'ProtocolRegistry':name,canonical=artifact(target).getFunction('protocolVersion');
  const types=canonical.outputs.map(p=>p.format('sighash'));
  assert.deepEqual(types,Array.isArray(v)?['(uint16,uint16,uint16)']:['uint32']);
  assert.equal(canonicalVersionResult(name),AbiCoder.defaultAbiCoder().encode(types,[v]));
  if(Array.isArray(v)){
   assert.ok(solidity.includes('"'+payComponentPreimages[name]+'"'));
   assert.equal(payComponents[name],keccak256(toUtf8Bytes(payComponentPreimages[name])));
   const base=read('contracts/src/system/GenesisResidentAccess420.sol');
   assert.match(base,/Types420\.Version\(\{ major: 1, minor: 0, patch: 0 \}\)/);
  }else{
   const folder=name==='Registry'?'apps':'market';
   const src=read('contracts/src/'+folder+'/'+target+'.sol');
   assert.match(src,new RegExp('function protocolVersion\\(\\)[\\s\\S]{0,100}return '+v+';'));
  }
 }
});
test('HSM-R02 frozen Genesis classification, authority namespaces and noncanonical frontend',()=>{
 const decision=JSON.parse(read('config/genesis-application-decision-2.json'));
 const entry=decision.entries.find(e=>e.name==='HighStreetMarket');
 assert.deepEqual([entry.class,entry.contracts_required,entry.existing_authority,entry.readiness,entry.release_enabled],['GENESIS_USER_APP',false,'420 Market / 420Pay','external_only',false]);
 const services=read('contracts/src/libraries/ServiceIds420.sol');
 assert.ok(services.includes('"420/service/market/v1"')&&services.includes('"420/service/pay/v1"')&&services.includes('"420/service/wallet/v1"')&&services.includes('"420/service/arbitration/v1"'));
 assert.doesNotMatch(services,/420\/service\/(?:commerce|high-street-market)/i);
 assert.equal(ARBITRATION_SERVICE_ID,keccak256(toUtf8Bytes('420/service/arbitration/v1')));
 assert.equal(MARKET_ARBITRATION_DOMAIN,keccak256(toUtf8Bytes('420/arbitration/domain/market/v1')));
 assert.equal(MARKET_ORIGIN_COMPONENT,keccak256(toUtf8Bytes('420/component/market/v1')));
 assert.equal(fixedPrice,keccak256(toUtf8Bytes('420/MARKET/SALE/FIXED_PRICE/V1')));
 const adapter=JSON.parse(read('contracts/config/commerce/market-pay-adapter.json'));
 assert.equal(adapter.canonicalServiceId,null);assert.equal(adapter.genesisMembershipChange,false);assert.equal(adapter.deploymentStatus,'PROPOSED_UNDEPLOYED');
 assert.doesNotMatch(read('contracts/config/genesis-dapp-contract-map.json'),/HighStreetMarket/i);
});
const b32=n=>'0x'+n.toString(16).padStart(64,'0'),addr=n=>'0x'+n.toString(16).padStart(40,'0');
test('HSM-R02 independent SDK merchant transaction encoder against freshly compiled owning contracts',()=>{
 for(const [name,method,args] of [['MerchantRegistry420','register',[b32(1),b32(2),b32(3),addr(5)]],['ListingRegistry420','createListing',[b32(1),b32(2),b32(3),b32(4),b32(5),b32(6),fixedPrice,b32(8),addr(5),'100','2',42]],['ListingRegistry420','reviseListing',[b32(1),b32(2),b32(3),fixedPrice,b32(5),addr(5),'100','2',42]]]){
  assert.equal(encodeCommerceMerchantTransaction420(method,args),artifact(name).encodeFunctionData(method,args));
 }
});
