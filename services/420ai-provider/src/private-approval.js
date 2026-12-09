import {keccak256,selector} from '../../../ai/web/core/abi.js';

const create=selector('createRequest(bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint256,uint64)');
const created=keccak256('JobCreated(bytes32,address,bytes32,bytes32,uint256,uint64)');

export function createPrivateApproval420({rpc,chainId,jobManager,minConfirmations=1}){
  if(!/^0x[0-9a-f]{40}$/.test(jobManager)||!Number.isSafeInteger(minConfirmations)||minConfirmations<1)
    throw Error('invalid private approval configuration');
  return async (requestId,txHash)=>{
    const [actualChain,receipt,transaction,head]=await Promise.all([
      rpc('eth_chainId',[]),rpc('eth_getTransactionReceipt',[txHash]),
      rpc('eth_getTransactionByHash',[txHash]),rpc('eth_blockNumber',[])
    ]);
    if(BigInt(actualChain)!==BigInt(chainId)||receipt?.status!=='0x1'||receipt.transactionHash!==txHash||
       transaction?.hash!==txHash||transaction.blockHash!==receipt.blockHash||
       transaction.to?.toLowerCase()!==jobManager||!/^0x[0-9a-f]{40}$/.test(transaction.from)||
       BigInt(head)-BigInt(receipt.blockNumber)+1n<BigInt(minConfirmations))return null;
    const block=await rpc('eth_getBlockByNumber',[receipt.blockNumber,false]);
    if(!block||block.hash!==receipt.blockHash)return null;
    const calldata=transaction.input;
    if(calldata?.length!==522||!/^0x[0-9a-f]+$/.test(calldata)||!calldata.startsWith(create))return null;
    const word=index=>calldata.slice(10+64*index,74+64*index);
    if('0x'+word(0)!==requestId)return null;
    const requester=transaction.from;
    const events=receipt.logs.filter(log=>!log.removed&&log.address?.toLowerCase()===jobManager&&
      log.topics?.length===4&&log.topics[0]===created&&log.topics[1]===requestId&&
      log.topics[2]==='0x'+requester.slice(2).padStart(64,'0')&&log.topics[3]==='0x'+word(1)&&
      log.data==='0x'+word(2)+word(6)+word(7));
    const deadlineMs=Number(BigInt('0x'+word(7))*1000n);
    if(events.length!==1||!Number.isSafeInteger(deadlineMs))return null;
    return {chainId,requestId,requester,inputCommitment:'0x'+word(3),deadlineMs};
  };
}

const zero='0x'+'0'.repeat(64);
const statuses=['NONE','CREATED','FUNDED','MATCHED','ACCEPTED','RUNNING','RESULT_COMMITTED','VERIFIED',
  'SETTLED','CANCELLED','EXPIRED','FAILED','DISPUTED','REFUNDED'];

export function createPrivateJobResolver420({rpc,chainId,computeGraphHash,aiAdapter,computeJobs,entitlements}){
  if(![aiAdapter,computeJobs,entitlements].every(value=>/^0x[0-9a-f]{40}$/.test(value))||
     !/^0x[0-9a-f]{64}$/.test(computeGraphHash))throw Error('invalid private job configuration');
  return async requestId=>{
    if(!/^0x[0-9a-f]{64}$/.test(requestId)||BigInt(await rpc('eth_chainId',[]))!==BigInt(chainId))return null;
    const block=await rpc('eth_getBlockByNumber',['finalized',false]);
    if(!/^0x[0-9a-f]{64}$/.test(block?.hash))return null;
    const at={blockHash:block.hash,requireCanonical:true};
    const call=async(to,signature,args,length)=>{
      const data=await rpc('eth_call',[{to,data:selector(signature)+args.map(arg=>arg.slice(2)).join('')},at]);
      if(typeof data!=='string'||data.length!==2+64*length||!/^0x[0-9a-f]+$/.test(data))
        throw Error('invalid canonical job projection');
      return data.slice(2).match(/.{64}/g).map(word=>'0x'+word);
    };
    const binding=await call(aiAdapter,'getBinding(bytes32)',[requestId],27);
    const [computeRequestId,jobId,graph]=binding;
    if(BigInt(binding[25])!==1n||jobId===zero||graph!==computeGraphHash)return null;
    const job=await call(computeJobs,'job(bytes32)',[jobId],22);
    if(job[1]!==computeRequestId)return null;
    const status=statuses[Number(BigInt(job[21]))];
    const assignmentRef=job[10],resultCommitment=job[12];
    if(!status)return null;
    if(status==='SETTLED'){
      if([assignmentRef,resultCommitment,job[14],job[15]].includes(zero))return null;
      const [paid]=await call(entitlements,'settled(bytes32,bytes32,bytes32)',[jobId,job[14],job[15]],1);
      if(BigInt(paid)!==1n)return null;
    }
    return {chainId,jobId,assignmentRef,resultCommitment,status};
  };
}
