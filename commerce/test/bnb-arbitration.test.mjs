import test from 'node:test';
import assert from 'node:assert/strict';
import {BnbArbitrationAuthority} from '../src/bnb-arbitration.mjs';
const hash='0x'+'ab'.repeat(32);
const config={chainId:'420',genesisHash:hash,registry:{address:'0x'+'12'.repeat(20),codeHash:hash},arbitrationDomainId:hash,arbitrationOriginComponentId:hash,arbitration:{}};
const signer={issue(){assert.fail('must not issue proof');}};
const identity={walletFor(){assert.fail('must not query identity on invalid chain');}};
test('BnB verifier rejects mismatched chain',async()=>{
 const authority=new BnbArbitrationAuthority(config,{rpc:{async send(method){assert.equal(method,'eth_chainId');return '0x1';}},identity,signer});
 await assert.rejects(authority.snapshot(),{code:'chain_mismatch'});
});
test('BnB verifier rejects wrong genesis',async()=>{
 const authority=new BnbArbitrationAuthority(config,{rpc:{async send(method){return method==='eth_chainId'?'0x1a4':{hash:'0x'+'cd'.repeat(32)};}},identity,signer});
 await assert.rejects(authority.snapshot(),{code:'genesis_mismatch'});
});
test('BnB verifier rejects stale finalized block',async()=>{
 const authority=new BnbArbitrationAuthority(config,{now:()=>2000000,rpc:{async send(method,args){if(method==='eth_chainId')return '0x1a4';if(args[0]==='0x0')return {hash};return {hash,timestamp:'0x1'};}},identity,signer});
 await assert.rejects(authority.snapshot(),{code:'stale_authority'});
});
test('BnB verifier rejects invalid booking identifiers before RPC',async()=>{
 const authority=new BnbArbitrationAuthority(config,{rpc:{send(){assert.fail('unexpected RPC');}},identity,signer});
 await assert.rejects(authority.observe({reservation_id:'invalid',property_id:'invalid',case_id:hash,claimant_subject:'a',respondent_subject:'b'}),{code:'invalid_booking_binding'});
});
