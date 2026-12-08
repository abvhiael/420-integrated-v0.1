import test from 'node:test';
import assert from 'node:assert/strict';
import {keccak256,encodeCreateRequest420,uintWord} from '../core/abi.js';
import {validateAiCreatedReceipt420} from '../core/transactions.js';

const id=digit=>'0x'+digit.repeat(64);
const address=digit=>'0x'+digit.repeat(40);

test('only one matching JobCreated from the reviewed contract establishes Wallet evidence',()=>{
  const to=address('1'),account=address('2'),intent={
    jobId:id('3'),modelVersionId:id('4'),workloadClass:id('5'),
    inputCommitment:id('6'),privacyPolicyId:id('7'),verificationProfileId:id('8'),
    maxSpend:'3',deadline:'10'
  };
  const data=encodeCreateRequest420(intent);
  const log={address:to,topics:[keccak256('JobCreated(bytes32,address,bytes32,bytes32,uint256,uint64)'),
    intent.jobId,'0x'+account.slice(2).padStart(64,'0'),intent.modelVersionId],
    data:intent.workloadClass+uintWord(3)+uintWord(10)};
  const result={txHash:id('9'),receipt:{transactionHash:id('9'),blockHash:id('a'),blockNumber:'0x11',logs:[log]}};
  assert.deepEqual(validateAiCreatedReceipt420(result,{to,account,intent,data}),
    {transactionHash:id('9'),blockHash:id('a'),blockNumber:'17'});
  for(const logs of [[{...log,address:address('b')}],[{...log,removed:true}],[log,log],[]]){
    assert.throws(()=>validateAiCreatedReceipt420({...result,receipt:{...result.receipt,logs}},{to,account,intent,data}),/expected JobCreated/);
  }
});

test('Indexer catch-up requires the creation receipt even when newer job events exist',async()=>{
  const {AiClientController420}=await import('../core/controller.js');
  const jobId=id('3'),blockHash=id('a'),transactionHash=id('9'),events=[];
  let walletHash=blockHash;
  const controller=new AiClientController420({config:{},
    ethereum:{request:async()=>({hash:walletHash})},onState:event=>events.push(event.type)});
  let job={jobId,chainId:'420',creation:{blockHash,blockNumber:'17',transactionHash:id('8')}};
  controller.readApi={chainId:'420',job:async()=>job};
  controller.createdEvidence.set(jobId,{blockHash,transactionHash,blockNumber:'17'});
  await assert.rejects(controller.loadJob(jobId),/not caught up/);
  job={...job,transactionHash:id('7'),creation:{...job.creation,transactionHash}};
  assert.equal(await controller.loadJob(jobId),job);
  assert.ok(events.includes('indexer-caught-up'));
  walletHash=id('f');
  await assert.rejects(controller.loadJob(jobId),/block was replaced/);
  await assert.rejects(controller.loadJob(jobId),/block was replaced/);
  assert.equal(events.at(-1),'indexer-reorged');
});
