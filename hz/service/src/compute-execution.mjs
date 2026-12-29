import {validateArtifactBytes420} from "../../generate/src/media-safety.js";
// 420Hz production Compute provider. An approved operator transport executes
// Wallet/Compute-authorized intents; the app independently reads canonical state.
import {createHash} from "node:crypto";
import {ComputeMarketGenerationProvider420,selectComputeCandidate420} from "../../generate/src/compute-adapter.js";
import {buildGenerationRequest420,digest420,validateOutputManifest420} from "../../generate/src/schema.js";
import {GenerationError420} from "../../generate/src/errors.js";
import {createComputeAuthority420,computeRequestKey420,nativeAIRequest420} from "./compute-authority.mjs";
import {registryOptions} from "./registry.mjs";
const fail=(code="INTEGRITY_MISMATCH",message="canonical execution evidence mismatch")=>{throw new GenerationError420(code,message)};
const fn=(o,k)=>{if(typeof o?.[k]!=="function")throw Error("COMPUTE_TRANSPORT_REQUIRED:"+k);return o[k].bind(o)};
const copy=structuredClone;
const same=(a,b)=>digest420(a)===digest420(b);
const stable=c=>Object.fromEntries(["deploymentId","aiProviderId","nativeModelVersionId","offerId","offerRevision","computeProviderId","workerId","workerOperator","nodeId","resourceId","modelId","modelVersion","privacyPolicyId","verificationProfileId","computeRequirementId","outputSchemaCommitment","quotedPrice","quoteAsset","maxDurationSec","modes","supportsLyrics","supportsReferenceAudio","referenceAudioPaths","outputKinds"].map(k=>[k,c[k]]));
const canonicalStates=new Set(["ACCEPTED","RUNNING","RESULT_COMMITTED","VERIFIED","SETTLED","CANCELLED","EXPIRED","FAILED","DISPUTED","REFUNDED"]);
const success=new Set(["VERIFIED","SETTLED"]),failure=new Set(["EXPIRED","FAILED","REFUNDED"]);
const financialFields=["aiRequestId","computeRequestId","computeJobId","acceptedMatchRef","fundingRef","acceptedPrice","fundedAmount","maximumPrice","earnedAmount","payer","beneficiary","assignmentRef","resultCommitment","outputManifestCommitment","providerReceiptHash","verificationRef","verificationVerdict","entitlementRef","settlementRef","refundRef","refundAmount","residualRefundRef","residualObligationRef","sourceCheckpoint","finality","status"];
export const financialEvidence420=o=>Object.fromEntries(financialFields.map(k=>[k,o[k]??null]));
export const financialClosed420=e=>Boolean(!e?.resultVerificationPending&&(e?.status==="REFUNDED"||e?.status==="SETTLED"&&e.settlementRef&&e.earnedAmount!==null&&(BigInt(e.fundedAmount)===BigInt(e.earnedAmount)||e.residualRefundRef&&BigInt(e.refundAmount??0)+BigInt(e.earnedAmount)===BigInt(e.fundedAmount))));
export function createComputeExecutionClient420({config,authority,projection,transport,graph,clock=Date.now}){
 const discover=fn(transport,"discoverMusicDeployments"),submit=fn(transport,"submitAuthorized"),cancel=fn(transport,"cancelAuthorized"),manifest=fn(transport,"loadResultManifest"),artifact=fn(transport,"loadResultArtifact");
 async function environment(){const s=await authority.snapshot();if(s.graph!==graph)fail();return {chainId:String(config.chainId),computeGraphHash:graph}}
 async function discoverMusicGenerationCandidates(){
  const s=await authority.snapshot();if(s.graph!==graph)fail();const hints=await discover({chainId:String(config.chainId),computeGraphHash:graph,workloadClass:"MUSIC_GENERATION"});
  if(!Array.isArray(hints)||hints.length>128)fail("PROVIDER_REJECTED","discovery limit");
  const result=[],seen=new Set();
  for(const hint of hints){const c=await authority.candidate(s,hint,projection);if(!c)continue;const k=[c.deploymentId,c.workerId].join(":");if(seen.has(k))fail();seen.add(k);result.push(c)}
  return result;
 }
 async function prepareSubmission(expected){
  if(expected.deadline<=Math.floor(clock()/1000))fail("TIMEOUT","request deadline expired");
  const current=(await discoverMusicGenerationCandidates()).find(c=>same(stable(c),stable(expected.candidate)));
  if(!current)fail("NO_CAPACITY","quoted deployment, price or capacity changed");
  return authority.prepare(expected);
 }
 function check(expected,o){
  if(o?.authoritative!==true||o.finality!=="FINALIZED"||!canonicalStates.has(o.status)||o.aiRequestId!==expected.aiRequestId||o.payer!==expected.actor||o.computeProviderId!==expected.candidate.computeProviderId||o.resourceId!==expected.candidate.resourceId||o.workerId!==expected.candidate.workerId||String(o.acceptedPrice)!==expected.candidate.quotedPrice||String(o.maximumPrice)!==expected.maximumPrice||!o.fundingRef||!o.acceptedMatchRef||!o.computeRequestId||!o.computeJobId||!/^0x[0-9a-f]{64}$/.test(o.sourceCheckpoint))fail();
  const funded=BigInt(o.fundedAmount),accepted=BigInt(o.acceptedPrice),max=BigInt(o.maximumPrice);if(accepted<=0n||funded<accepted||funded>max)fail();
  if(success.has(o.status)){if(o.verificationVerdict!=="PASS"||!o.entitlementRef||!o.verificationRef||!o.resultCommitment||!o.outputManifestCommitment||!o.providerReceiptHash||o.earnedAmount===null||BigInt(o.earnedAmount)<0n||BigInt(o.earnedAmount)>accepted||o.status==="SETTLED"&&!o.settlementRef)fail()}
  if(o.status==="REFUNDED"&&(!o.refundRef||BigInt(o.refundAmount??0)!==funded))fail();
  if(o.residualRefundRef&&(o.status!=="SETTLED"||BigInt(o.refundAmount??0)+BigInt(o.earnedAmount)!==funded))fail();
  return o;
 }
 async function job(expected){return check(expected,await authority.observe(expected))}
 async function submitAuthorized({plan,authorizationRef,privateRequest,idempotencyKey}){
  if(!authorizationRef||plan.action!=="SUBMIT_MUSIC_GENERATION"||plan.expected.idempotencyKey!==idempotencyKey||digest420(privateRequest)!==plan.expected.requestDigest)fail("PROVIDER_REJECTED","unbound Compute submission");
  // The plan carries commitments, not raw generation data. The reviewed
  // transport handles encrypted private delivery and actual native signatures.
  await submit({plan:copy(plan),authorizationRef,privateRequest:copy(privateRequest),idempotencyKey});
  return job(plan.expected);
 }
 async function prepareCancellation(expected,observed){return authority.cancellation(expected,observed)}
 async function cancelAuthorized({plan,authorizationRef,idempotencyKey}){
  if(!authorizationRef||plan.action!=="CANCEL_MUSIC_GENERATION")fail("PROVIDER_REJECTED","unbound cancellation");
  await cancel({plan:copy(plan),authorizationRef,idempotencyKey});
  const o=await job(plan.expected);if(o.status!=="CANCELLED")fail("PROVIDER_UNAVAILABLE","cancellation not finalized");return o;
 }
 async function result(expected,o,provider){
  if(!success.has(o.status))fail();
  const raw=await manifest({aiRequestId:o.aiRequestId,computeJobId:o.computeJobId,resultCommitment:o.resultCommitment,actorRef:expected.actor});
  const out=validateOutputManifest420(raw,{providerId:provider.providerId,providerRevision:provider.providerRevision,modelId:expected.candidate.modelId,modelVersion:expected.candidate.modelVersion,providerJobRef:o.computeJobId});
  if("0x"+digest420(out)!==o.outputManifestCommitment||out.artifacts.length>32)fail("MALFORMED_RESULT","manifest is not the verified result");
  const seen=new Set();let size=0;
  for(const item of out.artifacts){
   if(seen.has(item.storageRef)||!expected.candidate.outputKinds.includes(item.kind)||!/^sha256:[0-9a-f]{64}$/.test(item.integrity)||expected.mode==="INSTRUMENTAL"&&item.kind==="LYRICS_TIMING")fail("MALFORMED_RESULT","unsupported result artifact");seen.add(item.storageRef);
   const bytes=await artifact({actorRef:expected.actor,aiRequestId:o.aiRequestId,computeJobId:o.computeJobId,storageRef:item.storageRef,integrity:item.integrity,maximumBytes:33554432});
   if(!Buffer.isBuffer(bytes)||!bytes.length||bytes.length>33554432||(size+=bytes.length)>67108864||"sha256:"+createHash("sha256").update(bytes).digest("hex")!==item.integrity)fail("INTEGRITY_MISMATCH","result artifact content mismatch");
   validateArtifactBytes420(item.kind,bytes);
  }
  return out;
 }
 async function resultArtifact(expected,item){
  const o=await job(expected);if(!success.has(o.status))fail();
  const out=await result(expected,o,{providerId:"420ai-compute-market",providerRevision:"hz-gca-3-v1:"+graph});
  if(!out.artifacts.some(x=>same(x,item)))fail("INTEGRITY_MISMATCH","artifact not in canonical result");
  const bytes=await artifact({actorRef:expected.actor,aiRequestId:o.aiRequestId,computeJobId:o.computeJobId,storageRef:item.storageRef,integrity:item.integrity,maximumBytes:33554432});
  if(!Buffer.isBuffer(bytes)||!bytes.length||bytes.length>33554432||"sha256:"+createHash("sha256").update(bytes).digest("hex")!==item.integrity)fail();validateArtifactBytes420(item.kind,bytes);return bytes;
 }
 return Object.freeze({environment,discoverMusicGenerationCandidates,prepareSubmission,submitAuthorized,job,prepareCancellation,cancelAuthorized,result,resultArtifact});
}
export class CanonicalComputeGenerationProvider420 extends ComputeMarketGenerationProvider420{
 constructor({computeClient,config,computeGraphHash,context,maximumPrice,authorizeIntent=async()=>fail("PROVIDER_REJECTED","Wallet authority required"),now=Date.now}){
  super({computeClient,authorizeIntent,chainId:String(config.chainId),computeGraphHash,maximumPrice,now});this.config=config;this.context=context;
 }
 get providerId(){return "420ai-compute-market"}
 get providerRevision(){return this.adapterRevision+":"+this.computeGraphHash}
 async descriptor(){
  const q=this.context.job?.quote;if(q&&this.context.operation!=="quote"&&this.quotes.has(q.quoteId))return copy(this.quotes.get(q.quoteId).descriptor);
  return super.descriptor();
 }
 async quote({request,modelId,modelVersion}){
  const descriptor=await this.descriptor(),r=buildGenerationRequest420(request,{expectedClientRequestId:request.clientRequestId??null});
  const candidates=await this.compute.discoverMusicGenerationCandidates(),chosen=selectComputeCandidate420(candidates,r,{modelId,modelVersion,maximumPrice:this.maximumPrice});
  const matches=candidates.filter(c=>c.computeProviderId===chosen.computeProviderId&&c.workerId===chosen.workerId&&c.resourceId===chosen.resourceId&&c.modelId===modelId&&c.modelVersion===modelVersion&&String(c.quotedPrice)===chosen.quotedPrice.toString());if(matches.length!==1)fail("NO_CAPACITY","ambiguous deployment candidate");
  const selected=matches[0],issuedAt=this.now(),expiresAt=Math.min(issuedAt+this.quoteTtlMs,this.context.job.deadlineAt);
  if(expiresAt<=issuedAt)fail("QUOTE_EXPIRED","quote expired");
  const core={providerId:this.providerId,providerRevision:this.providerRevision,modelId,modelVersion,clientRequestId:r.clientRequestId,requestDigest:digest420(r),amount:selected.quotedPrice,asset:selected.quoteAsset,capacity:{availableSlots:Number(selected.availableCapacityUnits),queueDepth:selected.queueDepth,estimatedStartMs:selected.estimatedStartMs},issuedAt,expiresAt};
  const quoteId="cmpq:"+digest420({...core,candidate:stable(selected)});this.quotes.set(quoteId,{selected,requestDigest:core.requestDigest,clientRequestId:core.clientRequestId,expiresAt,descriptor});
  return {schemaVersion:1,quoteId,...core};
 }
 expected(job,q,key){
  if(!q||q.requestDigest!==job.requestDigest||q.clientRequestId!==job.clientRequestId||q.selected.quotedPrice!==job.quote.amount||q.selected.quoteAsset!==job.quote.asset)fail("QUOTE_MISMATCH","durable quote binding missing");
  return {aiRequestId:nativeAIRequest420(this.config,this.computeGraphHash,job.actor,key),actor:job.actor,computeGraphHash:this.computeGraphHash,candidate:copy(q.selected),requestDigest:job.requestDigest,mode:job.request.mode,maximumPrice:job.quote.amount,deadline:Math.floor(job.deadlineAt/1000),idempotencyKey:key};
 }
 async submit({request,quote,idempotencyKey}){
  const job=this.context.job,q=this.quotes.get(quote.quoteId);
  if(!q||q.expiresAt<=this.now()||idempotencyKey!==computeRequestKey420(job)||digest420(request)!==job.requestDigest||!same(quote,job.quote))fail("QUOTE_MISMATCH","quote or submit identity mismatch");
  const expected=this.expected(job,q,idempotencyKey),plan=await this.compute.prepareSubmission(expected),authorizationRef=await this.authorizeIntent(copy(plan));
  const o=await this.compute.submitAuthorized({plan,authorizationRef,privateRequest:request,idempotencyKey});
  if(!["ACCEPTED","RUNNING","RESULT_COMMITTED","VERIFIED","SETTLED"].includes(o.status))fail("PROVIDER_UNAVAILABLE","Compute assignment not executable");
  this.bindings.set(o.computeJobId,{expected,providerJobRef:o.computeJobId,evidence:financialEvidence420(o)});
  return {providerJobRef:o.computeJobId,providerId:this.providerId,providerRevision:this.providerRevision,modelId:quote.modelId,modelVersion:quote.modelVersion,acceptedAt:this.now()};
 }
 async observeBinding(binding){
  if(!binding?.expected)fail("PROVIDER_UNAVAILABLE","durable canonical binding missing");
  const o=await this.compute.job(binding.expected);if(o.computeJobId!==binding.providerJobRef)fail();const prior=binding.evidence;
  for(const k of ["computeRequestId","computeJobId","acceptedMatchRef","fundingRef","payer","beneficiary","fundedAmount","acceptedPrice"])if(prior?.[k]!==undefined&&prior[k]!==o[k])fail();
  if(prior?.settlementRef&&prior.settlementRef!==o.settlementRef||prior?.refundRef&&prior.refundRef!==o.refundRef||prior?.residualRefundRef&&prior.residualRefundRef!==o.residualRefundRef)fail();
  binding.evidence=financialEvidence420(o);return o;
 }
 async poll({providerJobRef}){
  const binding=this.bindings.get(providerJobRef),o=await this.observeBinding(binding),evidence=financialEvidence420(o);
  if(success.has(o.status))return {...evidence,outputManifest:await this.compute.result(binding.expected,o,this),canonicalStatus:o.status,status:"SUCCEEDED"};
  if(o.status==="CANCELLED")return {...evidence,status:"CANCELLED",canonicalStatus:o.status};
  if(failure.has(o.status))return {...evidence,status:"FAILED",providerCode:o.status,retryable:false,canonicalStatus:o.status};
  return {...evidence,status:"RUNNING",phase:o.status,canonicalStatus:o.status};
 }
 async cancel({providerJobRef}){
  const binding=this.bindings.get(providerJobRef),o=await this.observeBinding(binding);
  if(o.status==="CANCELLED")return {status:"CANCELLED",providerJobRef,refundRef:o.refundRef};
  if(o.status==="REFUNDED")fail("PROVIDER_REJECTED","canonical job already refunded");
  const plan=await this.compute.prepareCancellation(binding.expected,o),authorizationRef=await this.authorizeIntent(copy(plan));
  const result=await this.compute.cancelAuthorized({plan,authorizationRef,idempotencyKey:"cancel:"+binding.expected.idempotencyKey});
  if(result.computeJobId!==providerJobRef)fail();binding.evidence=financialEvidence420(result);
  return {status:"CANCELLED",providerJobRef,refundRef:result.refundRef};
 }
 async execution(providerJobRef){return financialEvidence420(await this.observeBinding(this.bindings.get(providerJobRef)))}
 async reconcileJob(job,generation){
  const binding=this.bindings.get(job.providerJobRef),o=await this.observeBinding(binding),now=this.now(),next={...job,updatedAt:now,executionEvidence:financialEvidence420(o)};
  // A local timeout is not a canonical expiry/refund. Funded jobs remain
  // observable until real terminal evidence, including residual refunds.
  if(success.has(o.status)){
   if(job.privateRevoked===true){next.state="SUCCEEDED";next.outputManifest=null;next.lastError=null;return next;}
   if(job.request.referenceAudio&&generation.verifyReferenceRights({actor:job.actor,proof:job.rightsProof,scope:"GENERATION_REFERENCE",action:"RESULT",resource:job.request.referenceAudio.sourceRecordingId,storageRef:job.request.referenceAudio.storageRef,authorizationRef:job.request.referenceAudio.authorizationRef,requestDigest:job.requestDigest,jobId:job.jobId,at:now})!==true){next.state="FAILED";next.outputManifest=null;next.lastError={code:"REFERENCE_AUDIO_NOT_AUTHORIZED",retryable:false};return next}
   try{next.outputManifest=await this.compute.result(binding.expected,o,this);next.state="SUCCEEDED";next.lastError=null}catch(e){next.state="FAILED";next.outputManifest=null;next.lastError={code:e.code??"PROVIDER_UNAVAILABLE",retryable:false,providerCode:"RESULT_UNAVAILABLE_OR_UNVERIFIED"};next.executionEvidence={...next.executionEvidence,resultVerificationPending:true};}
  }else if(o.status==="CANCELLED"||failure.has(o.status)){
   next.outputManifest=null;next.state=o.status==="CANCELLED"||job.state==="CANCELLED"&&o.status==="REFUNDED"?"CANCELLED":"FAILED";
   next.lastError={code:o.status==="EXPIRED"?"TIMEOUT":next.state==="CANCELLED"?"CANCELLED":"PROVIDER_REJECTED",retryable:false,providerCode:o.status};
  }else{next.state="RUNNING";next.outputManifest=null;next.lastError=job.deadlineAt<=now?{code:"TIMEOUT",retryable:false,providerCode:"AWAIT_CANONICAL_TERMINATION"}:null}
  return next;
 }
}
export async function bindCanonicalCompute420(config,bindings,readers,env){
 if(!config.production)return bindings;
 const authority=createComputeAuthority420(config,registryOptions(config,env)),graph=(await authority.snapshot()).graph;
 const maximumPrice=env.HZ_COMPUTE_MAXIMUM_PRICE;if(typeof maximumPrice!=="string"||!/^([1-9][0-9]{0,77})$/.test(maximumPrice)||BigInt(maximumPrice)>=1n<<256n)throw Error("INVALID_CONFIG:HZ_COMPUTE_MAXIMUM_PRICE");
 const client=createComputeExecutionClient420({config,authority,projection:readers.compute,transport:bindings.computeTransport,graph});
 return bindComputeDomain420(config,bindings,client,graph,maximumPrice);
}
export function bindComputeDomain420(config,bindings,client,graph,maximumPrice){
 const deps=bindings.domainDependencies,resolve=async req=>new CanonicalComputeGenerationProvider420({computeClient:client,config,computeGraphHash:graph,context:req,maximumPrice});
 const prefix=JSON.stringify([String(config.chainId),graph,"hz-gca-3-v1"])+":";
 const check=fn(bindings,"checkDependencies");
 return Object.freeze({...bindings,checkDependencies:async c=>await check(c)===true&&(await client.environment()).computeGraphHash===graph,domainDependencies:Object.freeze({...deps,canonicalCompute:true,resolveGenerationProvider:resolve,loadGenerationArtifact:async(job,item,expected)=>{if(job.actor!==expected.actor||job.requestDigest!==expected.requestDigest)fail();return client.resultArtifact(expected,item)},
  async recoverComputeEffect(ctx,state){
   const job=state.jobs.get(ctx.resourceRef);if(!job||job.actor!==ctx.actorRef||!job.quote||!job.provider)return null;
   const provider=await resolve({job,operation:ctx.operation});let expected,oldBinding;
   if(ctx.operation==="submit"){const q=state.compute.quotes.get(prefix+job.quote.quoteId);if(!q)return null;expected=provider.expected(job,q,computeRequestKey420(job))}
   else if(ctx.operation==="cancel"){oldBinding=state.compute.bindings.get(prefix+job.providerJobRef);if(!oldBinding)return null;expected=oldBinding.expected}else return null;
   let o;try{o=await client.job(expected)}catch{return null}
   if(ctx.operation==="submit"&&!canonicalStates.has(o.status)||ctx.operation==="cancel"&&!["CANCELLED","REFUNDED","EXPIRED","FAILED"].includes(o.status))return null;
   if(oldBinding&&oldBinding.providerJobRef!==o.computeJobId)return null;
   return {requestKey:ctx.key,materialDigest:ctx.materialDigest,actorRef:ctx.actorRef,resourceRef:ctx.resourceRef,domain:ctx.domain,operation:ctx.operation,finality:"FINALIZED",proofRef:o.sourceCheckpoint,disposition:"APPLIED",job:{jobId:job.jobId,requestDigest:job.requestDigest,state:o.status==="CANCELLED"?"CANCELLED":failure.has(o.status)?"FAILED":ctx.operation==="submit"?"SUBMITTED":"CANCELLED",providerJobRef:o.computeJobId,quoteId:job.quote.quoteId,provider:job.provider},computeBinding:{key:prefix+o.computeJobId,value:{expected,providerJobRef:o.computeJobId,evidence:financialEvidence420(o)}}};
  }
 })});
}
