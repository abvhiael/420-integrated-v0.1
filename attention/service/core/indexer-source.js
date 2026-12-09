import {Interface} from 'ethers';
import {assertPublicAttentionValue420} from './privacy.js';
const EVENT_ABI=[
 'event CampaignCreated(bytes32 indexed campaignId,address indexed sponsor,address indexed verifier,uint256 declaredBudget)',
 'event CampaignActivated(bytes32 indexed campaignId)','event CampaignPaused(bytes32 indexed campaignId)','event CampaignClosed(bytes32 indexed campaignId)','event CampaignCancelled(bytes32 indexed campaignId)',
 'event CampaignFunded(bytes32 indexed campaignId,address indexed sponsor,uint256 amount)','event RewardReserved(bytes32 indexed campaignId,bytes32 indexed rewardId,uint256 amount)','event RewardReleased(bytes32 indexed campaignId,bytes32 indexed rewardId,address indexed recipient,uint256 amount)','event CampaignRefunded(bytes32 indexed campaignId,address indexed sponsor,uint256 amount)',
 'event GlobalConsentSet(address indexed account,bool enabled,uint64 revision,bytes32 policyHash)','event CampaignConsentSet(address indexed account,bytes32 indexed campaignId,bool enabled,uint64 revision,bytes32 policyHash)',
 'event AttentionProofCommitted(bytes32 indexed proofId,bytes32 indexed campaignId,address indexed account,uint64 attentionUnits,bytes32 evidenceHash)',
 'event RewardAccrued(bytes32 indexed rewardId,bytes32 indexed campaignId,address indexed account,uint256 amount,bytes32 proofId)','event RewardClaimed(bytes32 indexed rewardId,address indexed account,uint256 amount)'
];
const campaignView=new Interface(['function campaign(bytes32) view returns (address sponsor,address verifier,bytes32 metadataHash,bytes32 audiencePolicyHash,uint256 declaredBudget,uint256 rewardPerUnit,uint256 maxRewardPerAccount,uint64 startsAt,uint64 endsAt,uint8 state)']);
const proofView=new Interface(['function proof(bytes32) view returns (bytes32 campaignId,address account,address verifier,uint64 observedAt,uint64 attentionUnits,bytes32 evidenceHash,bool exists)']);
const iface=new Interface(EVENT_ABI);
const HASH=/^0x[0-9a-f]{64}$/i;
const HEIGHT=/^\d+$/;
const quantity=v=>'0x'+BigInt(v).toString(16);
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
const jsonSafe=v=>typeof v==='bigint'?v.toString():v;
async function fetchJson(fetchImpl,url,options,retries,baseMs){
  let last;for(let i=0;i<=retries;i++){try{const r=await fetchImpl(url,{signal:AbortSignal.timeout(5000),cache:'no-store',credentials:'omit',referrerPolicy:'no-referrer',...options});if(r.ok)return await r.json();if(r.status<500&&r.status!==429)throw Object.assign(new Error('upstream '+r.status),{permanent:true});last=new Error('upstream '+r.status);}catch(e){if(e.permanent)throw e;last=e;}if(i<retries)await sleep(baseMs*(2**i));}throw last;
}
export class AttentionIndexerSource420{
  constructor({chainId,indexerBaseUrl,rpcUrl,contracts,fetchImpl=globalThis.fetch,maxRetries=3,retryBaseMs=100}){
    this.chainId=String(chainId);this.indexer=indexerBaseUrl.replace(/\/$/,'');this.rpc=rpcUrl;this.contracts=contracts;this.fetch=fetchImpl;this.maxRetries=maxRetries;this.retryBaseMs=retryBaseMs;
  }
  async rpcRequest(method,params){
    const body={jsonrpc:'2.0',id:1,method,params};
    const response=await fetchJson(this.fetch,this.rpc,{method:'POST',headers:{'content-type':'application/json'},body:JSON.stringify(body)},this.maxRetries,this.retryBaseMs);
    if(response?.error||response?.result==null)throw new Error('Attention RPC request failed');
    return response.result;
  }
  async rpcCall(to,data,blockHash){
    return this.rpcRequest('eth_call',[{to,data},{blockHash,requireCanonical:true}]);
  }
  async verifyBlock(blockNumber,blockHash){
    const block=await this.rpcRequest('eth_getBlockByNumber',[quantity(blockNumber),false]);
    if(block.number!==quantity(blockNumber)||block.hash?.toLowerCase()!==blockHash)throw new Error('Attention canonical block mismatch');
    return block;
  }
  async checkpoint(){
    const response=await fetchJson(this.fetch,`${this.indexer}/v1/status?chainId=${this.chainId}`,{},this.maxRetries,this.retryBaseMs);
    const status=response?.data;
    if(response?.apiVersion!=='v1'||status?.chainId!==this.chainId||
      !HEIGHT.test(status.indexedHead)||!HASH.test(status.indexedHeadHash))throw new Error('Attention Indexer checkpoint unavailable');
    return {chainId:this.chainId,blockNumber:status.indexedHead,blockHash:status.indexedHeadHash.toLowerCase()};
  }
  async verifyCheckpoint(checkpoint){
    const chain=await this.rpcRequest('eth_chainId',[]);
    if(chain!==quantity(this.chainId))throw new Error('Attention RPC chain mismatch');
    const block=await this.verifyBlock(checkpoint.blockNumber,checkpoint.blockHash);
    if(typeof block.timestamp!=='string'||!/^0x[0-9a-f]{1,16}$/i.test(block.timestamp)){
      throw new Error('Attention checkpoint timestamp unavailable');
    }
    const latest=await this.rpcRequest('eth_blockNumber',[]);
    if(!/^0x[0-9a-f]+$/i.test(latest)||BigInt(latest)<BigInt(checkpoint.blockNumber)||
      BigInt(latest)-BigInt(checkpoint.blockNumber)>12n)throw new Error('Attention Indexer checkpoint lag exceeds limit');
    return BigInt(block.timestamp).toString();
  }
  async logs(address){
    const out=[];const seen=new Set();let cursor=null;
    do{const q=new URLSearchParams({chainId:this.chainId,address,limit:'200',direction:'asc'});if(cursor)q.set('cursor',cursor);const p=await fetchJson(this.fetch,`${this.indexer}/v1/logs?${q}`,{},this.maxRetries,this.retryBaseMs);if(p?.apiVersion!=='v1'||!p?.data||!Array.isArray(p.data.items))throw new Error('invalid Indexer log response');out.push(...p.data.items);cursor=p.data.nextCursor??null;if(cursor){if(typeof cursor!=='string'||seen.has(cursor))throw new Error('invalid Indexer cursor');seen.add(cursor);}}while(cursor);return out;
  }
  async enrich(event){
    if(event.eventName==='CampaignCreated'){const data=campaignView.encodeFunctionData('campaign',[event.fields.campaignId]);const raw=await this.rpcCall(this.contracts.campaignRegistry,data,event.blockHash);const c=campaignView.decodeFunctionResult('campaign',raw);Object.assign(event.fields,{sponsor:c.sponsor,verifier:c.verifier,metadataHash:c.metadataHash,audiencePolicyHash:c.audiencePolicyHash,declaredBudget:c.declaredBudget.toString(),rewardPerUnit:c.rewardPerUnit.toString(),maxRewardPerAccount:c.maxRewardPerAccount.toString(),startsAt:c.startsAt.toString(),endsAt:c.endsAt.toString()});}
    if(event.eventName==='AttentionProofCommitted'){const data=proofView.encodeFunctionData('proof',[event.fields.proofId]);const raw=await this.rpcCall(this.contracts.proofRegistry,data,event.blockHash);const p=proofView.decodeFunctionResult('proof',raw);Object.assign(event.fields,{campaignId:p.campaignId,account:p.account,verifier:p.verifier,observedAt:p.observedAt.toString(),attentionUnits:p.attentionUnits.toString(),evidenceHash:p.evidenceHash});}
    return event;
  }
  async rebuildSnapshot(previousCheckpoint){
    const checkpoint=await this.checkpoint();
    checkpoint.blockTimestamp=await this.verifyCheckpoint(checkpoint);
    if(previousCheckpoint?.blockHash===checkpoint.blockHash&&previousCheckpoint.blockNumber===checkpoint.blockNumber){
      return {checkpoint,events:null};
    }
    const checkedBlocks=new Map([[checkpoint.blockNumber,checkpoint.blockHash]]);
    const addresses=[this.contracts.campaignRegistry,this.contracts.attentionTreasury,this.contracts.consentRegistry,this.contracts.proofRegistry,this.contracts.rewardRegistry].filter(Boolean);
    const events=[];
    for(const address of addresses){
      for(const log of await this.logs(address)){
        if(!HEIGHT.test(log.blockNumber))throw new Error('invalid Attention log height');
        if(BigInt(log.blockNumber)>BigInt(checkpoint.blockNumber))continue;
        if(log.chainId!==this.chainId||log.address?.toLowerCase()!==address.toLowerCase()||
          !HASH.test(log.blockHash)||!HASH.test(log.transactionHash))throw new Error('invalid Attention log provenance');
        const number=String(log.blockNumber),hash=log.blockHash.toLowerCase();
        if(!checkedBlocks.has(number)){
          await this.verifyBlock(number,hash);
          checkedBlocks.set(number,hash);
        }
        if(checkedBlocks.get(number)!==hash)throw new Error('conflicting Attention log block');
        const parsed=iface.parseLog({topics:log.topics,data:log.data});
        if(!parsed)continue;
        const fields={};
        parsed.fragment.inputs.forEach((input,i)=>{fields[input.name]=jsonSafe(parsed.args[i]);});
        assertPublicAttentionValue420(fields);
        events.push(await this.enrich({chainId:log.chainId,blockNumber:number,blockHash:hash,
          transactionHash:log.transactionHash,transactionIndex:log.transactionIndex,logIndex:log.logIndex,
          contractAddress:log.address,eventName:parsed.name,fields}));
      }
    }
    const end=await this.checkpoint();
    if(end.blockNumber!==checkpoint.blockNumber||end.blockHash!==checkpoint.blockHash)throw new Error('Attention Indexer checkpoint changed during rebuild');
    if(await this.verifyCheckpoint(checkpoint)!==checkpoint.blockTimestamp){
      throw new Error('Attention checkpoint timestamp changed during rebuild');
    }
    return {checkpoint,events};
  }
}
