import {preparePrivateDelivery420,preparePrivateInput420,privateRequest420,privateScope420,retrievePrivateResult420} from './private-execution.js';
import {AiWalletSession420} from './wallet.js';
import {AiReadApi420} from './read-api.js';
import {encodeCreateRequest420,encodeCancel420,encodeOpenDispute420,keccak256,randomBytes32} from './abi.js';
import {submitReviewedAiTransaction420,validateAiCreatedReceipt420} from './transactions.js';
import {clientReadiness420} from './config.js';

export class AiClientController420{
  constructor({config,ethereum=globalThis.ethereum,fetchImpl=globalThis.fetch,onState=()=>{}}={}){
    this.config=config;this.ethereum=ethereum;this.fetchImpl=fetchImpl;this.onState=onState;this.wallet=null;this.readApi=null;this.disposeWallet=null;this.pending=null;this.privateDraft=null;this.privateResults=new Map();this.createdEvidence=new Map();
    const readiness=clientReadiness420(config);this.onState({type:'readiness',...readiness});
    if(config.readApi?.baseUrl&&config.network?.chainId)this.readApi=new AiReadApi420({baseUrl:config.readApi.baseUrl,chainId:BigInt(config.network.chainId),fetchImpl});
  }
  async connect(){if(!this.config.features.walletConnection)throw Error('wallet connection disabled');this.wallet=new AiWalletSession420(this.ethereum);const session=await this.wallet.connect(this.config.network.chainId);this.disposeWallet=this.wallet.installInvalidation((reason)=>{this.clearReview();this.privateResults.clear();this.createdEvidence.clear();this.onState({type:'wallet-invalidated',reason});});this.onState({type:'wallet-connected',...session});return session;}
  async discover(){if(!this.readApi)throw Error('AI read API not configured');const [models,versions,deployments,policies]=await Promise.all([this.readApi.models({limit:100}),this.readApi.modelVersions({limit:100}),this.readApi.deployments({limit:100}),this.readApi.policies({limit:100})]);const result={models:models.items??models,versions:versions.items??versions,deployments:deployments.items??deployments,policies:policies.items??policies};this.onState({type:'discovery',...result});return result;}
  async loadJob(jobId){
    if(!this.readApi)throw Error('AI read API not configured');
    const id=jobId.toLowerCase(), evidence=this.createdEvidence.get(id);
    if(evidence){
      const block=await this.ethereum.request({method:'eth_getBlockByNumber',params:['0x'+BigInt(evidence.blockNumber).toString(16),false]});
      if(block?.hash?.toLowerCase()!==evidence.blockHash){
        this.createdEvidence.delete(id);this.privateResults.delete(id);
        this.onState({type:'indexer-reorged',jobId:id});
        throw Object.assign(Error('Wallet receipt block was replaced'),{code:'AI_RECEIPT_REORG'});
      }
    }
    const job=await this.readApi.job(jobId);
    if(evidence&&(job.jobId?.toLowerCase()!==id||String(job.chainId)!==this.readApi.chainId||
      job.creation?.transactionHash?.toLowerCase()!==evidence.transactionHash||
      job.creation?.blockHash?.toLowerCase()!==evidence.blockHash||
      String(job.creation?.blockNumber)!==evidence.blockNumber))throw Error('Indexer has not caught up to the Wallet receipt');
    this.onState({type:'job',job});
    if(evidence)this.onState({type:'indexer-caught-up',jobId:id});
    return job;
  }
  prepareRequest({modelVersionId,workloadClass,privateInput,privacyPolicyId,verificationProfileId,maxSpend,deadline,jobId=randomBytes32()}){
    if(!this.config.features.requestCreation)throw Error('request creation disabled until deployment materialization');
    if(typeof privateInput!=='string'||!privateInput.length)throw Error('private input required');
    this.privateDraft?.fill(0);
    this.privateDraft=this.config.privateExecution?.providerPublicKey?preparePrivateInput420(privateInput):null;
    const inputCommitment=keccak256(this.privateDraft??privateInput);const intent=Object.freeze({jobId,modelVersionId,workloadClass,inputCommitment,privacyPolicyId,verificationProfileId,maxSpend:String(maxSpend),deadline:String(deadline)});
    this.pending={kind:'CREATE',intent,data:encodeCreateRequest420(intent)};this.onState({type:'review',kind:'CREATE',intent});return this.pending;
  }
  prepareCancel(jobId){if(!this.config.features.requestCancellation)throw Error('request cancellation disabled until deployment materialization');this.privateDraft?.fill(0);this.privateDraft=null;const intent=Object.freeze({jobId});this.pending={kind:'CANCEL',intent,data:encodeCancel420(jobId)};this.onState({type:'review',kind:'CANCEL',intent});return this.pending;}
  prepareDispute(jobId,disputeRef){if(!this.config.features.disputeOpening)throw Error('dispute opening disabled until deployment materialization');this.privateDraft?.fill(0);this.privateDraft=null;const intent=Object.freeze({jobId,disputeRef});this.pending={kind:'DISPUTE',intent,data:encodeOpenDispute420(jobId,disputeRef)};this.onState({type:'review',kind:'DISPUTE',intent});return this.pending;}
  clearReview(){this.privateDraft?.fill(0);this.privateDraft=null;this.pending=null;this.onState({type:'review-cleared'});}
  async submitReviewed(){
    if(!this.pending)throw Error('no reviewed transaction');if(!this.wallet?.account)throw Error('wallet not connected');
    const frozen=this.pending;this.pending=null;
    const wallet=this.wallet, account=wallet.account, chainId=wallet.chainId;
    const frame=this.privateDraft;this.privateDraft=null;
    let delivery,scope;
    try{
      if(frame&&frozen.kind==='CREATE'){
        scope=privateScope420(chainId,account,frozen.intent.jobId,frozen.intent.inputCommitment);
        delivery=await preparePrivateDelivery420({providerPublicKey:this.config.privateExecution.providerPublicKey,scope,frame});
      }
    }finally{frame?.fill(0);}
    if(this.wallet!==wallet||wallet.account!==account||wallet.chainId!==chainId)throw Error('wallet context changed');
    const result=await submitReviewedAiTransaction420({wallet:this.wallet,to:this.config.contracts.jobManager,data:frozen.data,policy:this.config.transactions,onState:(state)=>this.onState({type:'transaction',kind:frozen.kind,...state})});
    if(frozen.kind==='CREATE'){
      const evidence=validateAiCreatedReceipt420(result,{to:this.config.contracts.jobManager,account,intent:frozen.intent,data:frozen.data});
      if(this.wallet!==wallet||wallet.account!==account||wallet.chainId!==chainId)throw Error('wallet context changed');
      this.createdEvidence.set(frozen.intent.jobId.toLowerCase(),evidence);
    }
    this.onState({type:'transaction-confirmed',kind:frozen.kind,result});
    if(delivery){
      if(this.wallet!==wallet||wallet.account!==account||wallet.chainId!==chainId)throw Error('wallet context changed');
      this.privateResults.set(scope[2],{scope,keys:delivery.keys,envelope:delivery.envelope,txHash:result.txHash});
      await this.deliverPrivateInput(scope[2]);
    }
    if(frozen.intent.jobId&&this.readApi){try{await this.loadJob(frozen.intent.jobId);}catch(error){if(error.code!=='AI_RECEIPT_REORG')this.onState({type:'indexer-pending',jobId:frozen.intent.jobId});}}
    return result;
  }
  async deliverPrivateInput(jobId){
    const state=this.privateResults.get(jobId.toLowerCase());
    if(!state||state.scope[1]!==this.wallet?.account)throw Error('private request unavailable on this device');
    await privateRequest420(this.fetchImpl,{action:'deliver',requestId:state.scope[2],txHash:state.txHash,envelope:state.envelope});
  }
  async retrievePrivateResult(jobId){
    const state=this.privateResults.get(jobId.toLowerCase());
    if(!state||state.scope[1]!==this.wallet?.account)throw Error('private request unavailable on this device');
    const result=await retrievePrivateResult420(this.fetchImpl,state);
    if(this.privateResults.get(state.scope[2])!==state||state.scope[1]!==this.wallet?.account)throw Error('wallet context changed');
    return result;
  }
  dispose(){this.clearReview();this.privateResults.clear();this.createdEvidence.clear();this.disposeWallet?.();this.wallet?.dispose();this.wallet=null;this.pending=null;}
}
