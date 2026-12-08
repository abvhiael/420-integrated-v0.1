import {timingSafeEqual} from 'node:crypto';
import {keccak256} from '../../../ai/web/core/abi.js';
import {openPrivate420,privateFrame420,privateKeys420,privateScope420,sealPrivate420} from '../../../ai/web/core/private-execution.js';

const hash=/^0x[0-9a-f]{64}$/;
const account=/^0x[0-9a-f]{40}$/;
const unavailable=()=>new Response(JSON.stringify({error:'PRIVATE_EXECUTION_UNAVAILABLE'}),{
  status:409,headers:{'Content-Type':'application/json','Cache-Control':'no-store'}
});

export class PrivateExecution420{
  constructor({canonical,providerKey,store,origin,now=Date.now,retentionMs=86400000}){
    if(!canonical?.approvedRequest||!canonical?.jobForRequest||!providerKey||!store||!origin||
       !Number.isSafeInteger(retentionMs)||retentionMs<=0)throw Error('private execution is unconfigured');
    Object.assign(this,{canonical,providerKey,store,origin,now,retentionMs});
  }

  async handle(request){
    if(request.method!=='POST'||new URL(request.url).pathname!=='/v1/private-execution'||
       request.headers.get('origin')!==this.origin||
       request.headers.get('content-type')!=='application/json')return unavailable();
    try{
      const reader=request.body.getReader();
      let size=0;
      const chunks=[];
      for(;;){
        const {value,done}=await reader.read();
        if(done)break;
        size+=value.length;
        if(size>46000){await reader.cancel();return unavailable();}
        chunks.push(Buffer.from(value));
      }
      const body=JSON.parse(Buffer.concat(chunks).toString('utf8'));
      if(!hash.test(body.requestId))return unavailable();
      let result;
      if(body.action==='deliver'){await this.deliver(body);result={accepted:true};}
      else if(body.action==='retrieve')result=await this.retrieve(body);
      else return unavailable();
      return Response.json(result,{headers:{'Cache-Control':'no-store'}});
    }catch{return unavailable();}
  }

  async deliver({requestId,txHash,envelope}){
    if(!hash.test(requestId)||!hash.test(txHash))throw Error('approval required');
    const approved=await this.canonical.approvedRequest(requestId,txHash);
    if(!approved||approved.requestId!==requestId||!account.test(approved.requester)||
       !hash.test(approved.inputCommitment)||!Number.isSafeInteger(approved.deadlineMs)||
       approved.deadlineMs<=this.now())throw Error('approval unavailable');
    const scope=privateScope420(approved.chainId,approved.requester,requestId,approved.inputCommitment);
    const keys=await privateKeys420(this.providerKey,envelope.clientPublicKey,scope);
    const frame=await openPrivate420(keys.input,scope,'input',envelope);
    try{
      if(frame.length<33||frame.length>32800||keccak256(frame)!==scope[3])throw Error('input commitment mismatch');
      const previous=await this.store.get(requestId);
      if(previous&&(previous.envelope.nonce!==envelope.nonce||previous.envelope.ciphertext!==envelope.ciphertext||
        previous.envelope.clientPublicKey!==envelope.clientPublicKey))throw Error('delivery already bound');
      if(!previous)await this.store.put(requestId,{scope,txHash,envelope:{
        nonce:envelope.nonce,ciphertext:envelope.ciphertext,clientPublicKey:envelope.clientPublicKey
      },expiresAt:Math.min(approved.deadlineMs+this.retentionMs,this.now()+this.retentionMs)});
    }finally{frame.fill(0);}
  }

  async execution(job){
    const record=await this.record(job.aiRequestId);
    const canonical=await this.canonical.jobForRequest(job.aiRequestId);
    if(canonical?.jobId!==job.jobId||canonical.assignmentRef!==job.assignmentRef||
       record.scope[0]!==BigInt(job.chainId??record.scope[0]).toString()||record.scope[3]!==job.inputCommitment)throw Error('private assignment mismatch');
    const approval=await this.canonical.approvedRequest(job.aiRequestId,record.txHash);
    if(!approval||JSON.stringify(privateScope420(approval.chainId,approval.requester,approval.requestId,approval.inputCommitment))!==
       JSON.stringify(record.scope))throw Error('request approval unavailable');
    const keys=await privateKeys420(this.providerKey,record.envelope.clientPublicKey,record.scope);
    const frame=await openPrivate420(keys.input,record.scope,'input',record.envelope);
    if(frame.length<32||keccak256(frame)!==job.inputCommitment){frame.fill(0);throw Error('input commitment mismatch');}
    return {payload:frame.subarray(32),save:async bytes=>{
      const result=privateFrame420(bytes);
      try{
        const resultCommitment=keccak256(result);
        const envelope=await sealPrivate420(keys.result,record.scope,'result',result);
        await this.store.put(job.aiRequestId,{...record,result:{jobId:job.jobId,assignmentRef:job.assignmentRef,resultCommitment,envelope}});
        return resultCommitment;
      }finally{result.fill(0);}
    }};
  }

  async record(requestId){
    const record=await this.store.get(requestId);
    if(!record)throw Error('private delivery unavailable');
    if(record.expiresAt<=this.now()){
      await this.store.delete?.(requestId);
      throw Error('private delivery unavailable');
    }
    return record;
  }

  async retrieve({requestId,proof}){
    if(!/^[0-9a-f]{64}$/.test(proof))throw Error('retrieval proof required');
    const record=await this.record(requestId);
    const keys=await privateKeys420(this.providerKey,record.envelope.clientPublicKey,record.scope);
    if(!timingSafeEqual(Buffer.from(proof,'hex'),Buffer.from(keys.proof,'hex')))throw Error('retrieval denied');
    const job=await this.canonical.jobForRequest(requestId);
    const result=record.result;
    if(!result||job?.status!=='SETTLED'||job.jobId!==result.jobId||
       job.assignmentRef!==result.assignmentRef||job.resultCommitment!==result.resultCommitment)
      throw Error('canonical settlement unavailable');
    return {resultCommitment:result.resultCommitment,envelope:result.envelope};
  }
}
