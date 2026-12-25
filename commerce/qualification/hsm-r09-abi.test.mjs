import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {join} from 'node:path';
import {Interface} from 'ethers';
import {ABIS} from '../src/authority.mjs';
test('HSM-R09 canonical merchant invoice and fulfilment ABIs',()=>{
 for(const [name,method] of [['InvoiceRegistry420','createMerchantInvoice'],['OrderRegistry420','recordFulfillment'],['OrderRegistry420','cancelOrder']]){
  const actual=new Interface(JSON.parse(readFileSync(join(process.env.HSM_R09_ABI_DIR,name+'.sol',name+'.json'),'utf8')).abi),consumed=new Interface(ABIS[name]);
  assert.equal(consumed.getFunction(method).format('sighash'),actual.getFunction(method).format('sighash'));
  assert.equal(consumed.getFunction(method).selector,actual.getFunction(method).selector);
  assert.equal(actual.getFunction(method).stateMutability,'nonpayable');
 }
});
