import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {Interface} from 'ethers';
import {ABIS} from '../src/authority.mjs';
test('HSM-R08 cancel and complete ABI exactly match canonical compiled OrderRegistry',()=>{
 const canonical=new Interface(JSON.parse(readFileSync((process.env.HSM_R08_ORDER_ABI??(process.env.COMMERCE_ARTIFACT_DIR+'/OrderRegistry420.sol/OrderRegistry420.json')),'utf8')).abi),consumed=new Interface(ABIS.OrderRegistry420);
 for(const method of ['cancelOrder','completeOrder']){
  assert.equal(consumed.getFunction(method).format('sighash'),canonical.getFunction(method).format('sighash'));
  assert.equal(consumed.getFunction(method).selector,canonical.getFunction(method).selector);
  assert.equal(consumed.getFunction(method).stateMutability,'nonpayable');
 }
});
