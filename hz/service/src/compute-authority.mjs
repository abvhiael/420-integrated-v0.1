import {safeFetch420,boundedText420} from "./outbound.mjs";
// Direct finalized AI/Compute graph and economic evidence. Indexer projections
// are discovery hints only; no application signing, custody or settlement.
import {createRegistry420,keccak256} from "./registry.mjs";
import {digest420,buildGenerationRequest420,validateOutputManifest420} from "../../generate/src/schema.js";
import {GenerationError420} from "../../generate/src/errors.js";
const bad=(message="canonical Compute evidence mismatch")=>{throw new GenerationError420("INTEGRITY_MISMATCH",message)};
const unavailable=()=>{throw new GenerationError420("PROVIDER_UNAVAILABLE","canonical Compute state unavailable")};
const hex=(x,n)=>typeof x==="string"&&new RegExp("^0x[0-9a-f]{"+n+"}$").test(x)&&!/^0x0+$/.test(x);
const h=x=>{if(!hex(x,64))bad("invalid native identifier");return x.slice(2)};
const a=x=>{if(!hex(x,40))bad("invalid canonical address");return x.slice(2).padStart(64,"0")};
const w=x=>{let b;try{b=BigInt(x)}catch{bad("invalid unsigned quantity")}if(b<0n||b>=1n<<256n)bad("invalid unsigned quantity");return b.toString(16).padStart(64,"0")};
const n=x=>BigInt("0x"+x);
const id=x=>"0x"+x, addr=x=>{if(!/^0{24}[0-9a-f]{40}$/.test(x))bad();const y="0x"+x.slice(24);a(y);return y};
const b=x=>{if(x===w(1))return true;if(x===w(0))return false;bad()};
const nonzero=x=>x!==w(0);
const eq=(v,x)=>{if(v!==x)bad()};
const words=(r,count)=>{if(typeof r!=="string"||!new RegExp("^0x[0-9a-f]{"+64*count+"}$").test(r))bad("unexpected canonical ABI response");return r.slice(2).match(/.{64}/g)};
const selector=s=>keccak256(Buffer.from(s)).slice(0,10);
const audioWorkload=keccak256(Buffer.from("420/AI/WORKLOAD/AUDIO/V1"));
const states=["NONE","CREATED","FUNDED","MATCHED","ACCEPTED","RUNNING","RESULT_COMMITTED","VERIFIED","SETTLED","CANCELLED","EXPIRED","FAILED","DISPUTED","REFUNDED"];
const terminal=new Set(["CANCELLED","EXPIRED","FAILED","REFUNDED"]);
const aiParts=["providerRegistry","modelRegistry","jobManager","authorization","policyRegistry","deploymentRegistry","requestRegistry","resultRegistry","computeAdapter"];
const cmpParts=["jobRegistry","fundingAdapter","matchRegistry","workerEvidence","verificationRouter","disputeResolver","settlementAdapter","providerRegistry","nodeRegistry","resourceRegistry","offerRegistry"];
const cleanText=(v,max=128)=>typeof v==="string"&&v.length>0&&v.length<=max;
const safeNumber=x=>{const v=Number(n(x));if(!Number.isSafeInteger(v)||v<0)bad();return v};
const required=(o,k)=>{if(typeof o?.[k]!=="function")throw Error("COMPUTE_TRANSPORT_REQUIRED:"+k);return o[k].bind(o)};
export function computeRequestKey420(job){
 return "hzgen-submit:"+digest420({clientRequestId:job.clientRequestId,requestDigest:job.requestDigest,quoteId:job.quote.quoteId,providerId:job.provider.providerId,providerRevision:job.provider.providerRevision,modelId:job.provider.modelId,modelVersion:job.provider.modelVersion});
}
export function nativeAIRequest420(config,graph,actor,key){
 return "0x"+digest420(["420hz-ai-request-v1",config.chainId,config.networkId,config.serviceId,graph,actor,key]);
}
export function createComputeAuthority420(config,options,{fetcher=safeFetch420,clock=Date.now}={}){
 const registry=createRegistry420(config,options,{fetcher});let serial=0;
 async function rpc(method,params){
  const requestId=++serial;
  const res=await fetcher(options.url,{method:"POST",redirect:"error",headers:{"Content-Type":"application/json"},body:JSON.stringify({jsonrpc:"2.0",id:requestId,method,params}),signal:AbortSignal.timeout(5000)});
  if(!res.ok)unavailable();const raw=await boundedText420(res,4194304);
  let out;try{out=JSON.parse(raw)}catch{bad()}
  if(out?.id!==requestId||out.jsonrpc!=="2.0"||out.error||!Object.hasOwn(out,"result"))unavailable();return out.result;
 }
 async function snapshot(){
  const resolve=role=>registry.resolve({...config.dependencies[role],registry:config.registry,chainId:config.chainId,networkId:config.networkId});
  const [ai,cmp]=await Promise.all([resolve("ai"),resolve("computeMarket")]);
  eq(ai.sourceCheckpoint,cmp.sourceCheckpoint);
  const block={blockHash:ai.sourceCheckpoint,requireCanonical:true};
  const call=async(to,sig,args,count)=>words(await rpc("eth_call",[{to,data:selector(sig)+args},block]),count);
  const read=(to,sig,args="",count=1)=>call(to,sig,args,count);
  const parts=async(root,names)=>Object.fromEntries(await Promise.all(names.map(async name=>[name,addr((await read(root,name+"()"))[0])])));
  const [ap,cp,ag,cg]=await Promise.all([parts(ai.ref,aiParts),parts(cmp.ref,cmpParts),read(ai.ref,"componentGraphHash()"),read(cmp.ref,"componentGraphHash()")]);
  const graph=(root,p,names)=>keccak256(Buffer.from(w(config.chainId)+a(root)+names.map(k=>a(p[k])).join(""),"hex"));
  eq(id(ag[0]),graph(ai.ref,ap,aiParts));eq(id(cg[0]),graph(cmp.ref,cp,cmpParts));
  const adapter=ap.computeAdapter;
  const checks={computeRouter:cmp.ref,jobs:ap.jobManager,aiProviders:ap.providerRegistry,models:ap.modelRegistry,deployments:ap.deploymentRegistry,computeJobs:cp.jobRegistry,computeMatches:cp.matchRegistry,computeFunding:cp.fundingAdapter,computeEntitlements:cp.settlementAdapter,computeProviders:cp.providerRegistry};
  const [bindings,requestEvidence,adapterRequest,managerAdapter]=await Promise.all([Promise.all(Object.entries(checks).map(async([k,v])=>eq(addr((await read(adapter,k+"()"))[0]),v))),read(cp.jobRegistry,"requestEvidence()"),read(adapter,"computeRequests()"),read(ap.jobManager,"computeAdapter()")]);
  eq(requestEvidence[0],adapterRequest[0]);eq(addr(managerAdapter[0]),adapter);
  const requestAuthority=addr(requestEvidence[0]);
  return {read,ai:ap,cmp:cp,aiRoot:ai.ref,cmpRoot:cmp.ref,graph:id(cg[0]),checkpoint:ai.sourceCheckpoint,requestAuthority};
 }
 async function candidate(s,entry,projection){
  // The endpoint manifest is committed by the actual AI deployment. It is a
  // narrow 420Hz consumer format, not an invented protocol registry identity.
  if(!entry||!hex(entry.deploymentId,64)||!hex(entry.workerId,64)||typeof entry.manifest!=="string"||entry.manifest.length>16384)bad("invalid discovery hint");
  const dep=await s.read(s.ai.deploymentRegistry,"getDeployment(bytes32)",h(entry.deploymentId),12);
  if(!b(dep[11])||n(dep[10])!==2n||!b((await s.read(s.aiRoot,"canUseDeployment(bytes32)",h(entry.deploymentId)))[0]))return null;
  eq(keccak256(Buffer.from(entry.manifest)),id(dep[4]));
  let m;try{m=JSON.parse(entry.manifest)}catch{bad("invalid deployment manifest")}
  if(m?.schema!=="420hz-music-capabilities-v1"||m.modelVersionId!==id(dep[1])||!cleanText(m.modelId,256)||!cleanText(m.modelVersion)||!Number.isInteger(m.maxDurationSec)||m.maxDurationSec<15||!Array.isArray(m.modes)||!m.modes.length||m.modes.some(v=>!["VOCAL","INSTRUMENTAL"].includes(v))||typeof m.supportsLyrics!=="boolean"||typeof m.supportsReferenceAudio!=="boolean"||!Array.isArray(m.referenceAudioPaths)||m.referenceAudioPaths.some(v=>v!=="AUTHORIZED_STORAGE_REF")||!Array.isArray(m.outputKinds)||!m.outputKinds.includes("MIX")||m.outputKinds.some(v=>!["MIX","STEM","LYRICS_TIMING","ARTWORK"].includes(v))||!hex(m.privacyPolicyId,64))bad("invalid committed music capabilities");
  const [provider,model,offer,effective,worker]=await Promise.all([s.read(s.ai.providerRegistry,"providers(bytes32)",dep[0],9),s.read(s.ai.modelRegistry,"modelVersions(bytes32)",dep[1],12),s.read(s.cmp.offerRegistry,"offer(bytes32)",dep[2],29),s.read(s.cmp.offerRegistry,"isEffective(bytes32)",dep[2]),projection.worker(entry.workerId)]);
  if(!b(effective[0])||!b(offer[27])||!b(offer[28])||n(offer[18])!==1n||n(offer[17])===0n||!b(provider[8])||!b(model[11]))return null;
  eq(offer[0],provider[4]);
  if(worker?.authoritative!==false||worker.workerId!==entry.workerId||worker.providerId!==id(offer[0])||worker.resourceId!==id(offer[2])||worker.nodeId!==id(offer[1])||!worker.activeOfferIds?.includes(id(dep[2]))||worker.finality!=="finalized")return null;
  const available=BigInt(worker.availableCapacityUnits),cap=n(offer[11]);if(available<=0n||available>cap||available>BigInt(Number.MAX_SAFE_INTEGER))return null;
  return Object.freeze({computeProviderId:id(offer[0]),workerId:entry.workerId,workerOperator:addr(offer[5]),nodeId:id(offer[1]),resourceId:id(offer[2]),deploymentId:entry.deploymentId,aiProviderId:id(dep[0]),nativeModelVersionId:id(dep[1]),offerId:id(dep[2]),offerRevision:n(offer[25]).toString(),modelId:m.modelId,modelVersion:m.modelVersion,maxDurationSec:m.maxDurationSec,modes:m.modes,supportsLyrics:m.supportsLyrics,supportsReferenceAudio:m.supportsReferenceAudio,referenceAudioPaths:m.referenceAudioPaths,outputKinds:m.outputKinds,privacyPolicyId:m.privacyPolicyId,verificationProfileId:id(model[7]),computeRequirementId:id(model[5]),outputSchemaCommitment:id(model[6]),availableCapacityUnits:available.toString(),queueDepth:0,estimatedStartMs:0,quotedPrice:n(offer[17]).toString(),quoteAsset:"$420",reputationScore:0,slaScore:0,finality:"finalized",authoritative:false,sourceCheckpoint:s.checkpoint});
 }
 async function observe(expected){
  // Only a positively read canonical binding can reconcile an interrupted
  // effect. RPC absence, stale projections and partial bindings are not proof.
  const s=await snapshot();eq(s.graph,expected.computeGraphHash);
  const aiId=h(expected.aiRequestId),[binding,request]=await Promise.all([s.read(s.ai.computeAdapter,"getBinding(bytes32)",aiId,27),s.read(s.ai.requestRegistry,"getRequest(bytes32)",aiId,12)]);
  if(!b(binding[25])||!b(binding[26]))unavailable();
  const c=expected.candidate,jobId=id(binding[1]),reqId=id(binding[0]);h(jobId);h(reqId);
  eq(binding[2],h(s.graph));eq(binding[3],h(c.deploymentId));eq(binding[4],h(c.aiProviderId));eq(binding[5],h(c.computeProviderId));eq(binding[6],h(c.nativeModelVersionId));eq(binding[7],h(audioWorkload));eq(binding[8],h(c.computeRequirementId));eq(binding[9],h(c.privacyPolicyId));eq(binding[10],h(c.verificationProfileId));eq(binding[11],h(c.outputSchemaCommitment));eq(binding[13],h(c.offerId));eq(binding[14],h(c.resourceId));eq(binding[15],a(expected.actor));eq(binding[17],w(expected.maximumPrice));eq(binding[18],w(c.quotedPrice));eq(binding[19],w(expected.deadline));
  eq(request[0],a(expected.actor));eq(request[1],h(c.nativeModelVersionId));eq(request[2],h(audioWorkload));eq(request[3],expected.requestDigest);eq(request[4],h(c.privacyPolicyId));eq(request[5],h(c.verificationProfileId));eq(request[6],w(expected.maximumPrice));eq(request[7],w(expected.deadline));eq(request[8],binding[0]);eq(request[9],binding[1]);eq(request[10],binding[4]);
  const [job,credit,match,priceRef,signed]=await Promise.all([s.read(s.cmp.jobRegistry,"job(bytes32)",binding[1],22),s.read(s.cmp.fundingAdapter,"credit(bytes32)",binding[1],14),s.read(s.cmp.matchRegistry,"getMatch(bytes32)",binding[12],13),s.read(s.cmp.matchRegistry,"priceReservationForJob(bytes32)",binding[1]),s.read(s.requestAuthority,"getRequest(bytes32)",binding[0],12)]);
  const price=await s.read(s.cmp.matchRegistry,"priceReservation(bytes32)",priceRef[0],23);
  eq(job[0],a(expected.actor));eq(job[1],binding[0]);eq(job[2],binding[0]);eq(job[4],binding[7]);eq(job[5],expected.requestDigest);eq(job[6],binding[11]);eq(job[7],binding[12]);eq(job[19],binding[19]);
  const nativeManifest=(await s.read(s.ai.computeAdapter,"computeManifestHash(bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint256,uint64)",aiId+binding[3]+binding[6]+binding[8]+binding[9]+binding[10]+binding[7]+expected.requestDigest+binding[11]+binding[17]+binding[19]))[0];eq(job[3],nativeManifest);
  const expectedNonce="0x"+digest420(["420hz-compute-consent-v1",expected.aiRequestId,expected.requestDigest]);eq(signed[10],w(expectedNonce));
  const nativeConsent=(await s.read(s.requestAuthority,"authorizationDigest((address,address,bytes32,bytes32,bytes32,bytes32,uint64,uint64,uint256,uint256))",signed[0]+signed[1]+signed[3]+signed[4]+signed[5]+signed[6]+signed[7]+signed[8]+signed[9]+signed[10]))[0];eq(nativeConsent,binding[0]);
  eq(signed[0],a(expected.actor));eq(signed[1],binding[15]);eq(signed[2],binding[0]);eq(signed[3],job[3]);eq(signed[4],job[4]);eq(signed[5],job[5]);eq(signed[6],job[6]);eq(signed[7],binding[19]);eq(signed[9],binding[17]);if(!b(signed[11])||signed[8]!==signed[7])bad();
  if(!b(match[12])||!b(price[22])||!b(credit[7]))bad();
  eq(match[0],binding[1]);eq(match[1],binding[0]);eq(match[2],job[3]);eq(match[3],binding[13]);eq(match[4],binding[14]);eq(match[5],binding[5]);eq(match[6],h(c.nodeId));eq(match[8],a(expected.actor));eq(match[9],a(c.workerOperator));eq(match[10],priceRef[0]);eq(match[11],job[9]);
  eq(price[0],binding[1]);eq(price[1],binding[12]);eq(price[2],binding[13]);eq(price[3],binding[0]);eq(price[4],a(expected.actor));eq(price[5],binding[15]);eq(price[6],binding[5]);eq(price[7],binding[14]);eq(price[8],match[7]);eq(price[9],binding[16]);eq(price[12],binding[18]);
  eq(credit[0],binding[0]);eq(credit[1],a(expected.actor));eq(credit[2],binding[15]);eq(credit[4],binding[17]);eq(credit[5],binding[19]);if(!nonzero(credit[6])||n(credit[3])<n(binding[18])||n(credit[3])>n(binding[17])||n(price[13])!==n(credit[3])||n(price[14])>n(binding[17])||n(credit[10])>n(binding[18]))bad("funding or accepted price mismatch");
  const status=states[safeNumber(job[21])];if(!status||["NONE","CREATED","FUNDED","MATCHED"].includes(status))unavailable();
  if(!terminal.has(status)&&job[8]!==binding[1])bad("funding reference mismatch");
  if(!b(credit[8])&&!b(credit[9])&&status!=="REFUNDED"&&!b((await s.read(s.cmp.fundingAdapter,"funded(bytes32,address,bytes32)",binding[1]+job[0]+binding[1]))[0]))bad("escrow backing not proven");
  if(nonzero(job[10]))eq(job[11],a(c.workerOperator));
  let earned=null,entitlementRef=null,settlementRef=null,refundRef=null,outputManifestCommitment=null,providerReceiptHash=null;
  if(["VERIFIED","SETTLED"].includes(status)){
   if(!nonzero(job[12])||!nonzero(job[14])||!nonzero(binding[22])||binding[20]!==job[12]||binding[21]!==job[14])unavailable();
   // The worker's canonical result is a compound Keccak commitment, not
   // the raw SHA-256 output manifest. Independently resolve and verify its preimage
   // at the same finalized checkpoint before accepting any artifact.
   const worker=await s.read(s.cmp.workerEvidence,"getAssignment(bytes32)",job[10],10);
   eq(worker[0],binding[1]);eq(worker[1],binding[12]);eq(worker[2],job[9]);eq(worker[3],binding[14]);eq(worker[4],job[11]);
   if(!b(worker[9])||n(worker[5])===0n||!nonzero(worker[7])||!nonzero(worker[8]))bad("worker result preimage incomplete");
   const resultDomain=h(keccak256(Buffer.from("420/COMPUTE/STRICT_RESULT/V1")));
   const compound=keccak256(Buffer.from(resultDomain+w(config.chainId)+a(s.cmp.workerEvidence)+binding[1]+binding[0]+job[3]+worker[1]+worker[2]+job[10]+worker[3]+worker[5]+worker[4]+worker[7]+worker[8],"hex"));
   eq(compound,id(job[12]));eq(worker[6],job[12]);
   providerReceiptHash=id(worker[7]);outputManifestCommitment=id(worker[8]);
   const e=await s.read(s.cmp.settlementAdapter,"entitlement(bytes32)",binding[22],19);
   if(!b(e[18]))bad();eq(e[0],binding[1]);eq(e[1],binding[0]);eq(e[2],binding[12]);eq(e[3],priceRef[0]);eq(e[4],job[14]);eq(e[5],job[12]);eq(e[6],job[13]);eq(e[7],binding[15]);eq(e[8],binding[5]);eq(e[9],binding[14]);eq(e[10],binding[16]);eq(e[13],binding[18]);eq(e[15],credit[3]);if(n(e[14])>n(binding[18])||n(e[16])>n(binding[17]))bad();
   entitlementRef=id(binding[22]);earned=n(e[14]).toString();
   if(status==="SETTLED"){if(!nonzero(job[15])||binding[23]!==job[15]||!b((await s.read(s.cmp.settlementAdapter,"settled(bytes32,bytes32,bytes32)",binding[1]+job[14]+job[15]))[0]))unavailable();settlementRef=id(job[15]);}
  }
  if(status==="REFUNDED"){if(!nonzero(job[15])||binding[24]!==job[15]||!b((await s.read(s.cmp.settlementAdapter,"refunded(bytes32,bytes32)",binding[1]+job[15]))[0]))unavailable();refundRef=id(job[15]);}
  let refundAmount=null,residualRefundRef=null;
  if(status==="REFUNDED"||status==="SETTLED"&&earned!==null&&n(credit[3])>BigInt(earned)){
   const pr=await s.read(s.cmp.settlementAdapter,"payerRefund(bytes32)",binding[1],9);
   eq(pr[0],binding[1]);eq(pr[4],binding[15]);if(!b(pr[7])||b(pr[6])!==(status==="SETTLED")||n(pr[5])!==(status==="SETTLED"?n(credit[3])-BigInt(earned):n(credit[3])))bad("refund accounting mismatch");
   if(b(pr[8])){if(!nonzero(pr[3])||!b((await s.read(s.cmp.settlementAdapter,"refunded(bytes32,bytes32)",binding[1]+pr[3]))[0]))bad();refundAmount=n(pr[5]).toString();if(status==="SETTLED")residualRefundRef=id(pr[3]);else eq(refundRef,id(pr[3]));}
   else if(status==="REFUNDED")bad();
  }
  return Object.freeze({authoritative:true,finality:"FINALIZED",sourceCheckpoint:s.checkpoint,status,computeRequestId:reqId,computeJobId:jobId,aiRequestId:expected.aiRequestId,acceptedMatchRef:id(binding[12]),fundingRef:jobId,computeProviderId:c.computeProviderId,workerId:c.workerId,resourceId:c.resourceId,acceptedPrice:c.quotedPrice,fundedAmount:n(credit[3]).toString(),maximumPrice:expected.maximumPrice,earnedAmount:earned,beneficiary:addr(binding[16]),payer:expected.actor,assignmentRef:nonzero(job[10])?id(job[10]):null,revision:n(job[20]).toString(),resultCommitment:nonzero(job[12])?id(job[12]):null,outputManifestCommitment,providerReceiptHash,verificationRef:nonzero(job[14])?id(job[14]):null,verificationVerdict:entitlementRef?"PASS":null,entitlementRef,settlementRef,refundRef,refundAmount,residualRefundRef,residualObligationRef:nonzero(credit[12])?id(credit[12]):null});
 }
 async function prepare(expected){
  const s=await snapshot();eq(s.graph,expected.computeGraphHash);
  const c=expected.candidate,aiId=h(expected.aiRequestId),deadline=w(expected.deadline),maximum=w(expected.maximumPrice),nonce="0x"+digest420(["420hz-compute-consent-v1",expected.aiRequestId,expected.requestDigest]);
  const args=aiId+h(c.deploymentId)+h(c.nativeModelVersionId)+h(c.computeRequirementId)+h(c.privacyPolicyId)+h(c.verificationProfileId)+h(audioWorkload)+expected.requestDigest+h(c.outputSchemaCommitment)+maximum+deadline;
  const manifest=id((await s.read(s.ai.computeAdapter,"computeManifestHash(bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint256,uint64)",args))[0]);
  const consent={owner:expected.actor,payer:expected.actor,manifestHash:manifest,workloadType:audioWorkload,inputCommitment:"0x"+expected.requestDigest,outputSchemaCommitment:c.outputSchemaCommitment,deadline:expected.deadline,authorizationExpiry:expected.deadline,maxSpend:expected.maximumPrice,nonce};
  const consentArgs=a(consent.owner)+a(consent.payer)+h(manifest)+h(audioWorkload)+expected.requestDigest+h(c.outputSchemaCommitment)+deadline+deadline+maximum+w(nonce);
  const signedRequestId=id((await s.read(s.requestAuthority,"authorizationDigest((address,address,bytes32,bytes32,bytes32,bytes32,uint64,uint64,uint256,uint256))",consentArgs))[0]);
  // Native request and owner transaction intents. The authorized execution
  // transport must acquire real Wallet signatures and actual role-authorized
  // funding/match/assignment operations, never fabricate them from the plan.
  return Object.freeze({schemaVersion:"420hz-compute-execution-intent-v1",action:"SUBMIT_MUSIC_GENERATION",chainId:String(config.chainId),operationId:expected.aiRequestId,canonicalAuthority:false,requiresWalletAuthorization:true,secretMaterialManaged:false,expected,consent,signedRequestId,steps:[
   {target:s.ai.jobManager,method:"createRequest",args:[expected.aiRequestId,c.nativeModelVersionId,audioWorkload,consent.inputCommitment,c.privacyPolicyId,c.verificationProfileId,expected.maximumPrice,expected.deadline]},
   {target:s.requestAuthority,method:"registerSignedRequest",args:[consent,"OWNER_EIP712_SIGNATURE","PAYER_EIP712_SIGNATURE"]},
   {target:s.ai.computeAdapter,method:"bindComputeRequest",args:[expected.aiRequestId,signedRequestId,c.deploymentId,s.graph]},
   {target:s.cmp.jobRegistry,method:"createJob",args:[signedRequestId,signedRequestId,manifest,audioWorkload,consent.inputCommitment,c.outputSchemaCommitment,expected.deadline]},
   {target:s.cmp.fundingAdapter,method:"fund",args:["CANONICAL_CREATED_JOB_ID"],value:expected.maximumPrice},
   {target:s.cmp.jobRegistry,method:"recordFunding",args:["CANONICAL_CREATED_JOB_ID","CANONICAL_JOB_REVISION","CANONICAL_CREATED_JOB_ID"]},
   {target:s.ai.computeAdapter,method:"bindComputeJob",args:[expected.aiRequestId,"CANONICAL_CREATED_JOB_ID"]},
   {target:s.ai.computeAdapter,method:"syncAcceptedMatch",args:[expected.aiRequestId]}
  ]});
 }
 async function cancellation(expected,observed){
  const s=await snapshot();eq(s.graph,expected.computeGraphHash);
  const now=await observe(expected);eq(now.computeJobId,observed.computeJobId);if(now.status!=="ACCEPTED")throw new GenerationError420("PROVIDER_REJECTED","canonical job is not cancellable before execution");
  return Object.freeze({schemaVersion:"420hz-compute-execution-intent-v1",action:"CANCEL_MUSIC_GENERATION",chainId:String(config.chainId),operationId:"cancel:"+expected.aiRequestId,canonicalAuthority:false,requiresWalletAuthorization:true,secretMaterialManaged:false,expected,steps:[{target:s.cmp.jobRegistry,method:"recordCancellation",args:[now.computeJobId,now.revision]},{target:s.ai.computeAdapter,method:"syncTermination",args:[expected.aiRequestId]}]});
 }
 return Object.freeze({snapshot,candidate,observe,prepare,cancellation});
}
