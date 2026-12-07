import test from 'node:test';
import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {Readable} from 'node:stream';
import {generateKeyPairSync} from 'node:crypto';
import {AiClientController420} from '../../../ai/web/core/controller.js';
import {keccak256,selector,uintWord} from '../../../ai/web/core/abi.js';
import {PrivateExecution420} from '../src/private-execution.js';
import {createPrivateApproval420,createPrivateJobResolver420} from '../src/private-approval.js';
import {ProviderRuntime420} from '../src/runtime.js';

const id=byte=>'0x'+byte.repeat(64);
const address=byte=>'0x'+byte.repeat(40);
const origin='https://ai.420integrated.org';
const requestId=id('1'),jobId=id('2'),txHash=id('3'),blockHash=id('4');
const requester=address('a'),jobManager=address('b'),aiAdapter=address('c'),computeJobs=address('d'),entitlements=address('e');
const prompt='private prompt marker 9db591',output='private result marker 3407c5';
const now=1700000000000;

test('Wallet receipt gates encrypted delivery and canonical settlement gates private retrieval',async t=>{
  const pair=await crypto.subtle.generateKey({name:'ECDH',namedCurve:'P-256'},false,['deriveBits']);
  const providerPublicKey=Buffer.from(await crypto.subtle.exportKey('raw',pair.publicKey)).toString('hex');
  const networkTraffic=[],privateTraffic=[],logs=[],publicReceipts=[],records=new Map(),states=new Map();
  let tx,receipt,reorg=false,rejectWallet=true,paid=false,job;
  const rpc=async(method,params)=>{
    switch(method){
      case 'eth_requestAccounts':return [requester];
      case 'eth_chainId':return '0x420';
      case 'eth_estimateGas':return '0x10000';
      case 'eth_getTransactionReceipt':return receipt;
      case 'eth_getTransactionByHash':return tx;
      case 'eth_getBlockByNumber':return {hash:reorg&&params[0]!=='finalized'?id('f'):blockHash};
      case 'eth_blockNumber':return '0x10';
      case 'eth_call':{
        const [{to,data},at]=params;
        assert.deepEqual(at,{blockHash,requireCanonical:true});
        const words=Array(to===aiAdapter?27:to===computeJobs?22:1).fill(uintWord(0));
        if(to===aiAdapter){
          assert.equal(data,selector('getBinding(bytes32)')+requestId.slice(2));
          [words[0],words[1],words[2]]=[job.computeRequestId.slice(2),jobId.slice(2),id('f').slice(2)];
          words[25]=uintWord(1);
        }else if(to===computeJobs){
          words[1]=job.computeRequestId.slice(2);words[10]=job.assignmentRef.slice(2);
          words[12]=job.resultCommitment?.slice(2)??uintWord(0);
          words[14]=id('a').slice(2);words[15]=id('b').slice(2);
          words[21]=uintWord({RUNNING:5,RESULT_COMMITTED:6,VERIFIED:7,SETTLED:8}[job.status]);
        }else{
          assert.equal(to,entitlements);
          assert.equal(data,selector('settled(bytes32,bytes32,bytes32)')+jobId.slice(2)+id('a').slice(2)+id('b').slice(2));
          words[0]=uintWord(paid?1:0);
        }
        return '0x'+words.join('');
      }
      case 'eth_sendTransaction':{
        if(rejectWallet)throw Error('Wallet rejected');
        const [{from,to,data}]=params;
        tx={from,to,input:data,hash:txHash,blockHash};
        const words=data.slice(10).match(/.{64}/g);
        receipt={status:'0x1',transactionHash:txHash,blockHash,blockNumber:'0x10',
          logs:[{address:jobManager,topics:[keccak256('JobCreated(bytes32,address,bytes32,bytes32,uint256,uint64)'),
            requestId,'0x'+from.slice(2).padStart(64,'0'),'0x'+words[1]],data:'0x'+words[2]+words[6]+words[7]}]};
        job={jobId,aiRequestId:requestId,computeRequestId:id('6'),inputCommitment:'0x'+words[3],
          assignmentRef:id('7'),status:'RUNNING',providerId:id('8'),resourceId:id('9'),deadlineMs:now+60000,
          modelVersionId:id('a'),workloadClass:id('b'),privacyPolicyId:id('c'),verificationProfileId:id('d'),manifestHash:id('e')};
        return txHash;
      }
      default:throw Error('unexpected RPC method');
    }
  };
  const canonical={approvedRequest:createPrivateApproval420({rpc,chainId:'0x420',jobManager}),
    jobForRequest:createPrivateJobResolver420({rpc,chainId:'0x420',computeGraphHash:id('f'),aiAdapter,computeJobs,entitlements})};
  const privateDelivery=new PrivateExecution420({canonical,providerKey:pair.privateKey,origin,now:()=>now,
    store:{get:async k=>records.get(k),put:async(k,v)=>records.set(k,structuredClone(v))}});
  const server=createServer(async (incoming,outgoing)=>{
    const options={method:incoming.method,headers:incoming.headers};
    if(incoming.method==='POST')Object.assign(options,{body:Readable.toWeb(incoming),duplex:'half'});
    const request=new Request(origin+incoming.url,options);
    const response=await privateDelivery.handle(request);
    outgoing.writeHead(response.status,Object.fromEntries(response.headers));
    outgoing.end(Buffer.from(await response.arrayBuffer()));
  });
  await new Promise((resolve,reject)=>{server.once('error',reject);server.listen(0,'127.0.0.1',resolve);});
  t.after(()=>new Promise(resolve=>server.close(resolve)));
  const endpoint='http://127.0.0.1:'+server.address().port;
  const controller=new AiClientController420({
    config:{network:{chainId:'0x420'},contracts:{jobManager},features:{walletConnection:true,requestCreation:true},
      privateExecution:{providerPublicKey}},
    ethereum:{request:async({method,params})=>{networkTraffic.push({method,params});return rpc(method,params);}},
    fetchImpl:async(path,options)=>{
      privateTraffic.push(JSON.parse(options.body));
      const response=await fetch(endpoint+path,{...options,headers:{...options.headers,Origin:origin}});
      assert.equal(response.headers.get('cache-control'),'no-store');
      return response;
    }
  });
  await controller.connect();
  const prepare=()=>controller.prepareRequest({jobId:requestId,privateInput:prompt,modelVersionId:id('a'),
    workloadClass:id('b'),privacyPolicyId:id('c'),verificationProfileId:id('d'),maxSpend:'9',deadline:String(now/1000+60)});
  prepare();
  await assert.rejects(controller.submitReviewed(),/Wallet rejected/);
  assert.equal(privateTraffic.length,0);
  rejectWallet=false;
  const draft=prepare();
  assert.ok(!JSON.stringify(draft).includes(prompt));
  assert.notEqual(draft.intent.inputCommitment,keccak256(prompt));
  await controller.submitReviewed();
  await controller.deliverPrivateInput(requestId);
  assert.equal(records.size,1);
  const posted=privateTraffic[0];
  const tampered=structuredClone(posted);
  tampered.envelope.nonce='ff'.repeat(12);
  await assert.rejects(privateDelivery.deliver(tampered));
  reorg=true;
  await assert.rejects(privateDelivery.execution(job),/approval unavailable/);
  reorg=false;

  const runtime=new ProviderRuntime420({config:{chainId:'0x420',computeGraphHash:id('f'),providerId:job.providerId,runtimeId:'local'},
    canonicalClient:{environment:async()=>({chainId:'0x420',computeGraphHash:id('f')}),job:async()=>job,
      submitReceipt:async evidence=>{publicReceipts.push(evidence);job={...job,status:'RESULT_COMMITTED',
        resultCommitment:evidence.signedReceipt.payload.resultCommitment};return {accepted:true};}},
    stateStore:{get:async k=>states.get(k),put:async value=>states.set(value.jobId,structuredClone(value))},
    privateDelivery,signingKey:generateKeyPairSync('ed25519').privateKey,now:()=>now,logger:record=>logs.push(record),
    executor:{execute:async({payload})=>{assert.equal(new TextDecoder().decode(payload),prompt);
      return {privateResult:Buffer.from(output),evidenceRef:output};}}
  });
  await runtime.process(jobId);
  await assert.rejects(controller.retrievePrivateResult(requestId),/unavailable/);
  job={...job,status:'VERIFIED'};
  await assert.rejects(controller.retrievePrivateResult(requestId),/unavailable/);
  job={...job,status:'SETTLED'};
  await assert.rejects(controller.retrievePrivateResult(requestId),/unavailable/);
  paid=true;
  await assert.rejects(privateDelivery.retrieve({requestId,proof:'00'.repeat(32)}),/denied/);
  assert.equal(await controller.retrievePrivateResult(requestId),output);
  const anonymous=await fetch(endpoint+'/v1/private-execution?requestId='+requestId);
  assert.equal(anonymous.status,409);
  assert.deepEqual(await anonymous.json(),{error:'PRIVATE_EXECUTION_UNAVAILABLE'});
  await runtime.process(jobId);
  assert.equal(publicReceipts.length,1);

  const publicSurfaces=JSON.stringify({networkTraffic,publicReceipts,logs,states:[...states.values()]});
  const stored=JSON.stringify([...records.values()]);
  const proof=privateTraffic.at(-1).proof;
  for(const marker of [prompt,output,Buffer.from(prompt).toString('hex'),Buffer.from(output).toString('hex'),proof]){
    assert.equal(publicSurfaces.includes(marker),false);
    assert.equal(stored.includes(marker),false);
  }
  assert.ok(!publicSurfaces.includes(posted.envelope.ciphertext));
  controller.dispose();
  await assert.rejects(controller.retrievePrivateResult(requestId),/unavailable/);
});
