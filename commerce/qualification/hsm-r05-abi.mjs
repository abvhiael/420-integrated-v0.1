import test from 'node:test';
import assert from 'node:assert/strict';
import {Interface} from 'ethers';
import {readFileSync} from 'node:fs';
import {join} from 'node:path';
import {ABIS,refundReadABI} from '../src/authority.mjs';
import {refundABI} from '../web/merchant-refund.js';
import {orderABI,invoiceABI,paymentABI,adapterABI} from '../web/native-pay.js';
test('HSM-R05 exact refund manager, ledger and Wallet ABI parity',()=>{
 const verified=new Set();
 const check=(name,abi)=>{
  const actual=new Interface(JSON.parse(readFileSync(join(process.env.COMMERCE_ARTIFACT_DIR,name+'.sol',name+'.json'),'utf8')).abi);
  const used=Array.isArray(abi)?new Interface(abi):abi;
  for(const f of used.fragments){if(f.type!=='function')continue;
   const canonical=actual.getFunction(f.format('sighash'));assert.ok(canonical,name+'.'+f.name);assert.equal(canonical.selector,f.selector);assert.equal(canonical.stateMutability,f.stateMutability,name+'.'+f.format('sighash')+' state mutability');
   for(const k of ['inputs','outputs'])assert.deepEqual(canonical[k].map(x=>x.format('sighash')),f[k].map(x=>x.format('sighash')));
   verified.add(name+'.'+f.format('sighash'));
  }
 };
 for(const [name,abi] of [['RefundManager420',refundReadABI],['RefundManager420',refundABI],['PaymentRegistry420',ABIS.PaymentRegistry420],['PaymentRegistry420',paymentABI],['InvoiceRegistry420',invoiceABI],['OrderRegistry420',orderABI],['MarketPaySettlementAdapter420',adapterABI]])check(name,abi);
 assert.ok(verified.size>=20);console.log('HSM-R05 exact ABI signatures: '+verified.size+'\n'+[...verified].sort().join('\n'));
});
