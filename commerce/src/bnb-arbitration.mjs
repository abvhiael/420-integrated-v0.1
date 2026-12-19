import {createHash} from 'node:crypto';
import {keccak256} from 'ethers';
import {finalizedArbitrationBinding} from './arbitration.mjs';
import {requireThat,wallet,bytes32} from './security.mjs';

const uuid=/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;
export class BnbArbitrationAuthority {
 constructor(config,{rpc,identity,signer,now=Date.now}){
  requireThat(config.arbitrationDomainId&&config.arbitrationOriginComponentId&&config.arbitration&&rpc&&identity&&signer,'bnb_authority_missing',503);
  bytes32(config.arbitrationDomainId);bytes32(config.arbitrationOriginComponentId);
  bytes32(config.genesisHash);bytes32(config.registry.codeHash);
  this.config=structuredClone(config);this.rpc=rpc;this.identity=identity;this.signer=signer;this.now=now;
 }
 async snapshot(){
  const deadline=this.now()+15000;
  const send=async(method,args)=>{
   requireThat(this.now()<deadline,'authority_deadline',503);
   const result=await this.rpc.send(method,args);
   requireThat(this.now()<deadline,'authority_deadline',503);return result;
  };
  requireThat(BigInt(await send('eth_chainId',[]))===BigInt(this.config.chainId),'chain_mismatch',503);
  const genesis=await send('eth_getBlockByNumber',['0x0',false]);
  requireThat(genesis?.hash===this.config.genesisHash,'genesis_mismatch',503);
  const block=await send('eth_getBlockByNumber',['finalized',false]);
  requireThat(block&&/^0x[0-9a-f]{64}$/.test(block.hash),'finality_unavailable',503);
  const age=this.now()/1000-Number(BigInt(block.timestamp));
  requireThat(age>=-5&&age<=120,'stale_authority',503);
  const tag={blockHash:block.hash,requireCanonical:true};
  requireThat(keccak256(await send('eth_getCode',[this.config.registry.address,tag]))===this.config.registry.codeHash,'registry_code_mismatch',503);
  const binding=await finalizedArbitrationBinding(this.config,{send,tag,deadline,now:this.now});
  return {binding,block,deadline,tag};
 }
 async prepare({reservation_id,property_id,claimant_subject,respondent_subject,claim_hash,requested_remedy_hash}){
  requireThat(uuid.test(reservation_id)&&uuid.test(property_id)&&typeof claimant_subject==='string'&&typeof respondent_subject==='string'&&claimant_subject!==respondent_subject,'invalid_booking_binding');
  bytes32(claim_hash);bytes32(requested_remedy_hash);
  const {binding,block,deadline}=await this.snapshot();
  const policy=await binding.policy();
  requireThat(policy.exists&&policy.active,'arbitration_policy_inactive',403);
  const [claimant,respondent]=await Promise.all([this.identity.walletFor(claimant_subject,block.hash),this.identity.walletFor(respondent_subject,block.hash)]);
  requireThat(claimant?.active===true&&respondent?.active===true&&claimant.subject===claimant_subject&&respondent.subject===respondent_subject&&claimant.blockHash===block.hash&&respondent.blockHash===block.hash&&wallet(claimant.wallet)!==wallet(respondent.wallet),'identity_binding_mismatch',403);
  requireThat(this.now()<deadline,'authority_deadline',503);
  return this.signer.issue('case-intent',{reservation_id,property_id,claimant_subject,respondent_subject,claim_hash,requested_remedy_hash,claimant_wallet:wallet(claimant.wallet),respondent_wallet:wallet(respondent.wallet),domain_id:binding.domainId,origin_component_id:binding.componentId,case_registry:wallet(binding.casesAddress),chain_id:Number(this.config.chainId),registry_verified:true,identity_binding_verified:true,canonical_checkpoint_verified:true,authority_revoked:false,policy_active:true});
 }
 async observe({reservation_id,property_id,case_id,claimant_subject,respondent_subject}){
  requireThat(uuid.test(reservation_id)&&uuid.test(property_id)&&claimant_subject!==respondent_subject,'invalid_booking_binding');
  bytes32(case_id);
  const {binding,block,deadline}=await this.snapshot();
  const record=await binding.getCase(case_id);
  const origin='0x'+createHash('sha256').update('420bnb.dispute.v1:'+reservation_id+':'+property_id).digest('hex');
  requireThat(record.exists&&record.domainId===binding.domainId&&record.originComponentId===binding.componentId&&record.originObjectId===origin,'case_binding_mismatch',403);
  const [claimant,respondent]=await Promise.all([this.identity.walletFor(claimant_subject,block.hash),this.identity.walletFor(respondent_subject,block.hash)]);
  requireThat(claimant?.active===true&&respondent?.active===true&&claimant.subject===claimant_subject&&respondent.subject===respondent_subject&&claimant.blockHash===block.hash&&respondent.blockHash===block.hash&&wallet(claimant.wallet)===wallet(record.claimant)&&wallet(respondent.wallet)===wallet(record.respondent),'identity_binding_mismatch',403);
  const state=['none','open','ruled','finalized'][Number(record.state)];
  requireThat(['open','ruled','finalized'].includes(state),'invalid_case_state',403);
  const height=Number(BigInt(block.number));
  requireThat(Number.isSafeInteger(height)&&height>0,'invalid_checkpoint',503);
  const claims={reservation_id,property_id,case_id,claimant_subject,respondent_subject,origin_object_id:origin,
   domain_id:record.domainId,origin_component_id:record.originComponentId,claim_hash:record.claimHash,requested_remedy_hash:record.requestedRemedyHash,
   claimant_wallet:wallet(record.claimant),respondent_wallet:wallet(record.respondent),case_registry:wallet(binding.casesAddress),
   chain_id:Number(this.config.chainId),block_height:height,block_hash:block.hash,revision:height,round:Number(record.round),state,
   registry_verified:true,identity_binding_verified:true,canonical_checkpoint_verified:true,authority_revoked:false};
  if(state==='finalized'){
   const ruling=await binding.getRuling(case_id,record.round);
   requireThat(ruling.exists&&wallet(ruling.resolver)===wallet(Number(record.round)===0?record.resolver:record.appealResolver)&&BigInt(block.timestamp)>BigInt(record.appealDeadline),'ruling_unverified',403);
   Object.assign(claims,{ruling_hash:bytes32(ruling.rulingHash),remedy_commitment:bytes32(ruling.remedyCommitment),outcome_code:Number(ruling.outcomeCode),ruling_verified:true,appeal_window_closed:true});
  }
  requireThat(this.now()<deadline,'authority_deadline',503);
  return this.signer.issue('case-observation',claims);
 }
}
