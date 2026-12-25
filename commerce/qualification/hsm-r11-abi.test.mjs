import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {join} from 'node:path';
import {Interface} from 'ethers';
import {profileABI,nameABI} from '../src/identity-names.mjs';
test('HSM-R11 canonical Identity/Names ABI selectors and output tuple compatibility',()=>{
 for(const [name,abi] of [['Identity420',profileABI],['Names420',nameABI]]){
  const canonical=new Interface(JSON.parse(readFileSync(join(process.env.HSM_R11_ABI_DIR,name+'.sol',name+'.json'),'utf8')).abi),consumed=new Interface(abi);
  for(const fn of consumed.fragments){const actual=canonical.getFunction(fn.format('sighash'));assert.ok(actual);assert.equal(actual.selector,fn.selector);assert.equal(actual.stateMutability,fn.name==='protocolVersion'?'pure':'view');assert.deepEqual(actual.outputs.map(p=>p.format('sighash')),fn.outputs.map(p=>p.format('sighash')));}
 }
});
