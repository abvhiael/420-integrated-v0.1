import {waitForAttentionTransaction} from './wallet.js';

const HASH=/^0x[0-9a-f]{64}$/i;
const QTY=/^0x[0-9a-f]+$/i;
const CREATED='0xce24233329f6078d63a65c10c184f6de55308ae0a22415b57d8ceae23c16a1a2';
const FUNDED='0xf5317246b1280f9cdfa4e36ed4cf0d02b1f02180e7ea02f9271cb356eb37469e';
async function bounded(run,timeoutMs) {
  let timer;
  try{
    return await Promise.race([run(),new Promise((_,reject)=>{
      timer=setTimeout(()=>reject(new Error('Reconciliation request timed out')),timeoutMs);
    })]);
  }finally{clearTimeout(timer);}
}
const equalHex=(a,b)=>typeof a==='string'&&typeof b==='string'&&a.toLowerCase()===b.toLowerCase();
const assert=(condition,code)=>{if(!condition)throw Object.assign(new Error(code),{code});};
export const isSponsorReceiptAction=kind=>kind==='create-campaign'||kind==='fund-campaign';
export const sponsorReceiptKey=(chainId,account)=>'420attention:sponsor:'+chainId.toLowerCase()+':'+account.toLowerCase();

export function sponsorReceiptJournal(storage,key) {
  return {
    read:()=>JSON.parse(storage.getItem(key)??'null'),
    save:record=>storage.setItem(key,JSON.stringify(record)),
    clear:()=>storage.removeItem(key)
  };
}

// Only explicit Wallet cancellation proves that an attempted send was declined.
export async function submitTrackedSponsor({journal,intent,submit}) {
  assert(!journal.read(),'SPONSOR_TRANSACTION_PENDING');
  let pending;
  try {
    return await submit(event=>{
      if(event.state==='SUBMITTING'){
        pending={intent,nonce:event.nonce,txHash:null};
        journal.save(pending);
      }
      if(event.state==='SUBMITTED')journal.save({...pending,txHash:event.txHash});
    });
  } catch(error) {
    if(pending&&error?.code===4001)journal.clear();
    throw error;
  }
}

export function verifySponsorTransaction(tx,receipt,{intent,nonce,txHash}) {
  assert(equalHex(tx?.hash,txHash)&&equalHex(tx?.blockHash,receipt.blockHash)&&
    tx.blockNumber===receipt.blockNumber&&tx.transactionIndex===receipt.transactionIndex&&
    (!tx.chainId||(QTY.test(tx.chainId)&&BigInt(tx.chainId)===BigInt(intent.chainId)))&&
    equalHex(tx.from,intent.account)&&equalHex(receipt.from,intent.account)&&equalHex(tx.to,receipt.to)&&
    QTY.test(tx.value)&&QTY.test(tx.nonce)&&QTY.test(nonce)&&
    BigInt(tx.nonce)===BigInt(nonce),'SUBMITTED_TRANSACTION_MISMATCH');

  // A canonical zero-value self-send at this nonce consumes it without funding or creation.
  if(equalHex(tx.to,intent.account)&&tx.input==='0x'&&BigInt(tx.value)===0n)return 'CANCELLED';
  assert(equalHex(tx.to,intent.transaction.to)&&equalHex(tx.input,intent.transaction.data)&&
    BigInt(tx.value)===BigInt(intent.transaction.value),'SUBMITTED_TRANSACTION_MISMATCH');
  return 'MATCHED';
}

export function sponsorCampaignEvent(receipt,intent) {
  const creation=intent.kind==='create-campaign';
  const topic=creation?CREATED:FUNDED;
  const sponsor='0x'+'0'.repeat(24)+intent.account.slice(2);
  const matches=(Array.isArray(receipt.logs)?receipt.logs:[]).filter(log=>
    equalHex(log?.address,intent.transaction.to)&&equalHex(log?.topics?.[0],topic));
  assert(matches.length===1,'CAMPAIGN_EVENT_UNVERIFIED');
  const log=matches[0],id=log.topics[1];
  assert(log.removed!==true&&log.topics.length===(creation?4:3)&&HASH.test(id)&&
    BigInt(id)!==0n&&equalHex(log.topics[2],sponsor)&&HASH.test(log.data)&&
    equalHex(log.transactionHash,receipt.transactionHash)&&equalHex(log.blockHash,receipt.blockHash)&&
    log.blockNumber===receipt.blockNumber&&log.transactionIndex===receipt.transactionIndex&&QTY.test(log.logIndex),
  'CAMPAIGN_EVENT_UNVERIFIED');
  if(creation){
    assert(equalHex(log.topics[3],'0x'+intent.transaction.data.slice(138,202))&&
      equalHex(log.data,'0x'+intent.transaction.data.slice(202,266)),'CAMPAIGN_EVENT_UNVERIFIED');
  }else{
    assert(equalHex(id,'0x'+intent.transaction.data.slice(10))&&
      BigInt(log.data)===BigInt(intent.transaction.value),'CAMPAIGN_EVENT_UNVERIFIED');
  }
  return id.toLowerCase();
}

export async function reconcileSponsorReceipt({provider,record,treasury,loadCampaign,isCurrent=()=>true,
  minConfirmations=1,pollIntervalMs=1500,timeoutMs=120000,onState=()=>{}}) {
  const {intent,txHash}=record;
  const read=(method,params=[])=>bounded(()=>provider.request({method,params}),Math.min(8000,timeoutMs));
  const session=async()=>{
    assert(isCurrent()&&equalHex(await read('eth_chainId'),intent.chainId)&&isCurrent(),'WALLET_AUTHORITY_CHANGED');
  };
  const confirmation=await waitForAttentionTransaction(provider,txHash,{
    chainId:intent.chainId,isCurrent,minConfirmations,pollIntervalMs,timeoutMs,
    onState:event=>{if(!['CONFIRMED','REVERTED'].includes(event.state))onState(event);}
  });
  if(confirmation.state==='REORGED')return confirmation;
  const {receipt}=confirmation;
  await session();
  const disposition=verifySponsorTransaction(await read('eth_getTransactionByHash',[txHash]),receipt,record);
  await session();
  if(disposition==='CANCELLED'||confirmation.state==='REVERTED'){
    const block=await read('eth_getBlockByNumber',[receipt.blockNumber,false]);
    await session();
    if(!equalHex(block?.hash,receipt.blockHash))return {state:'REORGED',txHash,receipt};
    return {state:disposition==='CANCELLED'?'CANCELLED':'REVERTED',txHash,receipt};
  }
  const campaignId=sponsorCampaignEvent(receipt,intent);
  onState({state:'INDEXER_PENDING',txHash,campaignId});
  let page;
  try{page=await bounded(()=>loadCampaign(campaignId),Math.min(8000,timeoutMs));}catch{return {state:'INDEXER_PENDING',txHash,campaignId};}
  const source=page?.source,campaign=page?.campaign;
  if(page?.canonical!==true||!equalHex(source?.chainId,intent.chainId)||
    !/^\d+$/.test(source?.blockNumber)||BigInt(source.blockNumber)<BigInt(receipt.blockNumber)||
    !equalHex(campaign?.campaignId,campaignId)||!equalHex(campaign.sponsor,intent.account)){
    return {state:'INDEXER_PENDING',txHash,campaignId};
  }
  const checkpoint='0x'+BigInt(source.blockNumber).toString(16);
  const [block,inclusion]=await Promise.all([read('eth_getBlockByNumber',[checkpoint,false]),
    read('eth_getBlockByNumber',[receipt.blockNumber,false])]);
  if(!equalHex(inclusion?.hash,receipt.blockHash))return {state:'REORGED',txHash,receipt};
  assert(HASH.test(source.blockHash)&&equalHex(block?.hash,source.blockHash),'INDEXER_CHECKPOINT_UNVERIFIED');

  const data=await read('eth_call',[{to:treasury,data:'0x87af3ae6'+campaignId.slice(2)},
    {blockHash:source.blockHash,requireCanonical:true}]);
  assert(typeof data==='string'&&/^0x[0-9a-f]{384}$/i.test(data),'CAMPAIGN_ACCOUNTING_UNVERIFIED');
  const words=data.slice(2).match(/.{64}/g).map(word=>BigInt('0x'+word));
  assert(words[0]===BigInt(intent.account)&&['funded','reserved','paid','refunded'].every((key,i)=>
    typeof campaign[key]==='string'&&/^\d+$/.test(campaign[key])&&BigInt(campaign[key])===words[i+1])&&
    words[5]===(campaign.closed===true?1n:0n),'CAMPAIGN_ACCOUNTING_UNVERIFIED');
  await session();
  const current=await read('eth_getBlockByNumber',[receipt.blockNumber,false]);
  if(!equalHex(current?.hash,receipt.blockHash))return {state:'REORGED',txHash,receipt};
  await session();
  return {state:'INDEXED',txHash,campaignId,page};
}
