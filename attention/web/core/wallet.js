const ADDRESS=/^0x[0-9a-fA-F]{40}$/;
const HASH=/^0x[0-9a-fA-F]{64}$/;
const sleep=ms=>new Promise(resolve=>setTimeout(resolve,ms));
export class AttentionWallet420{
  constructor(provider){if(!provider||typeof provider.request!=='function')throw new Error('EIP-1193 wallet required');this.provider=provider;this.account=null;this.chainId=null;this.listeners=[];}
  async connect(expectedChainId){
    const accounts=await this.provider.request({method:'eth_requestAccounts'});
    const chainId=String(await this.provider.request({method:'eth_chainId'})).toLowerCase();
    const account=String(accounts?.[0]||'').toLowerCase();
    if(!ADDRESS.test(account))throw new Error('wallet returned no valid account');
    if(expectedChainId&&chainId!==expectedChainId.toLowerCase())throw new Error('WRONG_NETWORK');
    this.account=account;this.chainId=chainId;return Object.freeze({account,chainId});
  }
  installInvalidation(onInvalidate){
    const invalidate=reason=>{this.account=null;this.chainId=null;onInvalidate(reason);};
    for(const event of ['accountsChanged','chainChanged','disconnect'])if(typeof this.provider.on==='function'){const fn=()=>invalidate(event);this.provider.on(event,fn);this.listeners.push([event,fn]);}
  }
  dispose(){if(typeof this.provider.removeListener==='function')for(const [e,fn] of this.listeners)this.provider.removeListener(e,fn);this.listeners=[];this.account=null;this.chainId=null;}
}
export function executionGate({config,wallet,review,intent}={}) {
  if(!wallet?.account)return {ok:false,reason:'WALLET_NOT_CONNECTED'};
  const chainId=config?.network?.chainId?.toLowerCase();
  if(!chainId||wallet.chainId?.toLowerCase()!==chainId)return {ok:false,reason:'WRONG_NETWORK'};
  if(!intent||intent.account!==wallet.account.toLowerCase()||intent.chainId!==chainId){
    return {ok:false,reason:'ATTENTION_INTENT_REQUIRED'};
  }
  if(review?.canonical!==true||!HASH.test(review.source?.blockHash)){
    return {ok:false,reason:'CANONICAL_REVIEW_REQUIRED'};
  }
  if(review.source.chainId?.toLowerCase()!==chainId)return {ok:false,reason:'REVIEW_CHAIN_MISMATCH'};
  const expected=intent.transaction,tx=review.transaction;
  if(config.registry?.[intent.targetKey]?.toLowerCase()!==expected.to||tx?.to?.toLowerCase()!==expected.to){
    return {ok:false,reason:'UNEXPECTED_TRANSACTION_TARGET'};
  }
  const value=tx.value??'0x0';
  if((intent.kind==='claim-unused'&&review.refundAmount!==intent.refundAmount)||
    review.kind!==intent.kind||tx.data?.toLowerCase()!==expected.data||
    !/^0x[0-9a-f]{1,64}$/i.test(value)||BigInt(value)!==BigInt(expected.value)){
    return {ok:false,reason:'ATTENTION_REVIEW_MISMATCH'};
  }
  return {ok:true,reason:null};
}

export async function submitReviewedAttentionTransaction({wallet,config,review,intent,trackNonce=false,onState=()=>{}}={}) {
  const assertReview=()=>{
    const gate=executionGate({config,wallet,review,intent});
    if(!gate.ok)throw new Error(gate.reason);
  };
  const assertProvider=async()=>{
    const [accounts,chainId]=await Promise.all([
      wallet.provider.request({method:'eth_accounts'}),
      wallet.provider.request({method:'eth_chainId'})
    ]);
    if(accounts?.[0]?.toLowerCase()!==intent.account||chainId?.toLowerCase()!==intent.chainId){
      throw new Error('WALLET_AUTHORITY_CHANGED');
    }
    assertReview();
  };
  assertReview();
  await assertProvider();
  const tx={from:intent.account,...intent.transaction};
  const gas=await wallet.provider.request({method:'eth_estimateGas',params:[tx]});
  onState({state:'SIMULATED',gas});
  await assertProvider();
  assertReview();
  const request={...tx,chainId:intent.chainId,gas};
  if(trackNonce){
    const nonce=await wallet.provider.request({method:'eth_getTransactionCount',params:[intent.account,'pending']});
    if(typeof nonce!=='string'||!/^0x[0-9a-f]+$/i.test(nonce))throw new Error('Wallet nonce unavailable');
    await assertProvider();
    assertReview();
    request.nonce=nonce;
    onState({state:'SUBMITTING',nonce});
  }
  const txHash=await wallet.provider.request({method:'eth_sendTransaction',params:[request]});
  if(!HASH.test(txHash))throw new Error('wallet returned invalid transaction hash');
  onState({state:'SUBMITTED',txHash});
  return txHash;
}
export async function waitForAttentionTransaction(provider,txHash,{minConfirmations=1,pollIntervalMs=1500,timeoutMs=120000,chainId,isCurrent=()=>true,onState=()=>{}}={}){
  if(!HASH.test(txHash))throw new Error('invalid transaction hash');
  const deadline=Date.now()+timeoutMs;
  const timedOut=()=>Object.assign(new Error('transaction confirmation timed out'),{code:'TX_TIMEOUT'});
  const read=async(method,params=[])=>{
    let timer;
    try{
      return await Promise.race([provider.request({method,params}),
        new Promise((_,reject)=>{timer=setTimeout(()=>reject(timedOut()),Math.max(0,deadline-Date.now()));})]);
    }finally{clearTimeout(timer);}
  };
  const session=async()=>{
    if(!isCurrent()||(chainId&&String(await read('eth_chainId')).toLowerCase()!==chainId.toLowerCase())||!isCurrent()){
      throw new Error('WALLET_AUTHORITY_CHANGED');
    }
  };
  while(Date.now()<=deadline){
    await session();
    const receipt=await read('eth_getTransactionReceipt',[txHash]);
    if(receipt){
      if(String(receipt.transactionHash).toLowerCase()!==txHash.toLowerCase()||
        !HASH.test(receipt.blockHash)||!/^0x[0-9a-f]+$/i.test(receipt.blockNumber)||
        !['0x0','0x1'].includes(receipt.status))throw new Error('RECEIPT_IDENTITY_MISMATCH');
      const block=await read('eth_getBlockByNumber',[receipt.blockNumber,false]);
      await session();
      if(!block||String(block.hash).toLowerCase()!==receipt.blockHash.toLowerCase()){
        const result={state:'REORGED',txHash,receipt};onState(result);return result;
      }
      const latest=BigInt(await read('eth_blockNumber')),included=BigInt(receipt.blockNumber);
      await session();
      const confirmations=latest>=included?Number(latest-included+1n):0;
      const state=confirmations>=minConfirmations?(receipt.status==='0x0'?'REVERTED':'CONFIRMED'):'INCLUDED';const s={state,txHash,receipt,confirmations};onState(s);if(state!=='INCLUDED')return s;
    }else{onState({state:'PENDING',txHash});}
    await sleep(Math.min(pollIntervalMs,Math.max(0,deadline-Date.now())));
  }
  throw timedOut();
}
