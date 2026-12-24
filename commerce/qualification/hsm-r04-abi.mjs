import test from 'node:test';
import assert from 'node:assert/strict';
import {Interface,keccak256,toUtf8Bytes} from 'ethers';
import {readFileSync} from 'node:fs';
import {join} from 'node:path';
import {ABIS,fixedPrice} from '../src/authority.mjs';
import {writeABIs,stateABIs} from '../web/core/wallet.js';
import * as buyer from '../web/buyer-order.js';
import * as pay from '../web/native-pay.js';
import {encodeCommerceMerchantTransaction420} from '../../packages/420-sdk/dist/commerce.js';
const names=new Set(['MarketPolicyRegistry420','ListingRegistry420','InventoryReservation420','OrderRegistry420','MarketPaySettlementAdapter420','InvoiceRegistry420','PaymentRegistry420','MerchantRegistry420']);
const artifact=name=>new Interface(JSON.parse(readFileSync(join(process.env.COMMERCE_ARTIFACT_DIR,name+'.sol',name+'.json'),'utf8')).abi);
const sigs=new Set();
function check(name,abi){
  const target=artifact(name), source=Array.isArray(abi)?new Interface(abi):new Interface(abi.fragments.map(x=>x.format('full')));
  for(const f of source.fragments){
    if(f.type!=='function')continue;
    const actual=target.getFunction(f.format('sighash'));
    assert.ok(actual,name+'.'+f.name);
    assert.equal(actual.selector,f.selector);
    for(const k of ['inputs','outputs'])assert.deepEqual(actual[k].map(x=>x.format('sighash')),f[k].map(x=>x.format('sighash')));
    sigs.add(name+'.'+f.format('sighash'));
  }
}
test('HSM-R04 affected compiled service and Wallet ABI compatibility',()=>{
 for(const list of [ABIS,writeABIs,stateABIs])for(const [name,abi] of Object.entries(list))if(names.has(name))check(name,abi);
 for(const [name,abi] of [['OrderRegistry420',buyer.orderABI],['OrderRegistry420',pay.orderABI],['ListingRegistry420',buyer.listingABI],['InventoryReservation420',buyer.inventoryABI],['InvoiceRegistry420',pay.invoiceABI],['PaymentRegistry420',pay.paymentABI],['PaymentRouter420',pay.routerABI],['CanonicalPayQuote420',pay.quoteABI],['MarketPaySettlementAdapter420',pay.adapterABI],['MerchantRegistry420',pay.merchantABI]])check(name,abi);
 check('OrderRegistry420',['function disputeOrder(bytes32,bytes32)','function cancelOrder(bytes32)','function cancelUnpaidOrders(bytes32,bytes32[])']);
 assert.ok(sigs.size>=15);
 console.log('Affected ABI signatures: '+sigs.size+'\n'+[...sigs].sort().join('\n'));
});
test('HSM-R04 retained merchant SDK encoding and frozen Genesis gate',()=>{
 const b32=n=>'0x'+n.toString(16).padStart(64,'0'),addr=n=>'0x'+n.toString(16).padStart(40,'0');
 for(const [method,args] of [['createListing',[b32(1),b32(2),b32(3),b32(4),b32(5),b32(6),fixedPrice,b32(8),addr(5),'100','2',42]],['reviseListing',[b32(1),b32(2),b32(3),fixedPrice,b32(5),addr(5),'100','2',42]]]){
   assert.equal(encodeCommerceMerchantTransaction420(method,args),artifact('ListingRegistry420').encodeFunctionData(method,args));
 }
 assert.equal(fixedPrice,keccak256(toUtf8Bytes('420/MARKET/SALE/FIXED_PRICE/V1')));
 const root=new URL('../../',import.meta.url);
 const decision=JSON.parse(readFileSync(new URL('config/genesis-application-decision-2.json',root),'utf8')).entries.find(e=>e.name==='HighStreetMarket');
 assert.deepEqual([decision.class,decision.contracts_required,decision.existing_authority,decision.readiness,decision.release_enabled],['GENESIS_USER_APP',false,'420 Market / 420Pay','external_only',false]);
});
