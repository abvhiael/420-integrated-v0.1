// Qualification-only local Compute ledger and deterministic audio renderer.
// Real provider execution/signing/durable receipt code; RPC fixture deliberately
// models the canonical ABI. Not a public provider, Solidity deployment or ML model.
import assert from "node:assert/strict";
import {createHash,createHmac,generateKeyPairSync} from "node:crypto";
import {mkdtemp,rm} from "node:fs/promises";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {ProviderRuntime420} from "../../../services/420ai-provider/src/runtime.js";
import {FileRuntimeStateStore420} from "../../../services/420ai-provider/src/state-store.js";
import {verifySignedObject420} from "../../../services/420ai-provider/src/canonical-json.js";
import {createComputeAuthority420} from "../src/compute-authority.mjs";
import {createComputeExecutionClient420,CanonicalComputeGenerationProvider420} from "../src/compute-execution.mjs";
import {dependencyIds} from "../src/config.mjs";
import {keccak256,canonicalRegistryAnchor} from "../src/registry.mjs";
import {digest420,validateOutputManifest420} from "../../generate/src/schema.js";
export const H=x=>"0x"+createHash("sha256").update(x).digest("hex");
export const A=x=>"0x"+H(x).slice(-40);
export const owner=A("local qualification owner");
const W=x=>BigInt(x).toString(16).padStart(64,"0"),Z=W(0),h=x=>x?x.slice(2):Z,a=x=>x?x.slice(2).padStart(64,"0"):Z;
const pack=xs=>"0x"+xs.join(""),sel=s=>keccak256(Buffer.from(s)).slice(0,10);
const states=["NONE","CREATED","FUNDED","MATCHED","ACCEPTED","RUNNING","RESULT_COMMITTED","VERIFIED","SETTLED","CANCELLED","EXPIRED","FAILED","DISPUTED","REFUNDED"];
const apNames=["providerRegistry","modelRegistry","jobManager","authorization","policyRegistry","deploymentRegistry","requestRegistry","resultRegistry","computeAdapter"];
const cpNames=["jobRegistry","fundingAdapter","matchRegistry","workerEvidence","verificationRouter","disputeResolver","settlementAdapter","providerRegistry","nodeRegistry","resourceRegistry","offerRegistry"];
const commitment=H("interface"),genesis=H("genesis"),checkpoint=H("finalized block"),code="0x6001",codeHash=keccak256(Buffer.from("6001","hex"));
const providerId=H("CMP provider"),workerId=H("CMP worker"),nodeId=H("node"),resourceId=H("resource"),deploymentId=H("deployment"),aiProviderId=H("AI provider"),modelVersionId=H("model version"),offerId=H("offer"),privacy=H("privacy policy"),verification=H("verification profile"),requirement=H("compute requirement"),schema=H("output schema"),operator=A("worker operator"),beneficiary=A("provider beneficiary"),payer=owner;
const capability={schema:"420hz-music-capabilities-v1",modelVersionId,modelId:"qualification:music",modelVersion:"1",maxDurationSec:60,modes:["VOCAL","INSTRUMENTAL"],supportsLyrics:true,supportsReferenceAudio:true,referenceAudioPaths:["AUTHORIZED_STORAGE_REF"],outputKinds:["MIX","STEM","LYRICS_TIMING","ARTWORK"],privacyPolicyId:privacy};
const manifest=JSON.stringify(capability),quote=420n;
const waveform=(seconds,frequency,amplitude=0.25)=>{const s=new Int16Array(seconds*8000);for(let i=0;i<s.length;i++)s[i]=Math.round(32767*amplitude*Math.sin(2*Math.PI*frequency*i/8000));return s};
function wav(samples){const bytes=Buffer.alloc(44+samples.length*2);bytes.write("RIFF");bytes.writeUInt32LE(bytes.length-8,4);bytes.write("WAVEfmt ",8);bytes.writeUInt32LE(16,16);bytes.writeUInt16LE(1,20);bytes.writeUInt16LE(1,22);bytes.writeUInt32LE(8000,24);bytes.writeUInt32LE(16000,28);bytes.writeUInt16LE(2,32);bytes.writeUInt16LE(16,34);bytes.write("data",36);bytes.writeUInt32LE(samples.length*2,40);for(let i=0;i<samples.length;i++)bytes.writeInt16LE(samples[i],44+i*2);return bytes}
export async function localCompute420(baseConfig={}, {actor=owner}={}){
 const owner=actor,payer=actor;
 const aiRoot=A("AI router"),cmpRoot=A("Compute router"),requestAuthority=A("signed request authority");
 const ap=Object.fromEntries(apNames.map(k=>[k,A("ai:"+k)])),cp=Object.fromEntries(cpNames.map(k=>[k,A("cmp:"+k)]));
 const config={production:true,chainId:420,networkId:"local-music",serviceId:H("hz service"),...baseConfig,registry:canonicalRegistryAnchor.address,commitment,dependencies:Object.fromEntries(Object.entries(dependencyIds).map(([k,id])=>[k,{id,ref:k==="protocolRegistry"?canonicalRegistryAnchor.address:k==="ai"?aiRoot:k==="computeMarket"?cmpRoot:A(k),version:1,commitment}]))};
 const graph=(root,parts,names)=>keccak256(Buffer.from(W(config.chainId)+a(root)+names.map(k=>a(parts[k])).join(""),"hex")),computeGraphHash=graph(cmpRoot,cp,cpNames),aiGraphHash=graph(aiRoot,ap,apNames);
 const options={url:"https://qualification.invalid",genesisHash:genesis,registryCodeHash:codeHash,serviceRef:A("hz"),descriptorHash:H("hz descriptor")};
 const jobs=new Map(),byCompute=new Map(),bySigned=new Map(),byMatch=new Map(),byPrice=new Map(),byEntitlement=new Map(),artifacts=new Map(),dir=await mkdtemp(join(tmpdir(),"hz-r09-")),keys=generateKeyPairSync("ed25519");
 let balance=100000n,escrow=0n,paid=0n,submissions=0,cancellations=0,renders=0,capacity=2,active=true,price=quote,tamper=null,lost=false,hidden=false;
 const money=()=>({payer:balance,escrow,provider:paid,total:balance+escrow+paid});
 const nativeManifest=args=>keccak256(Buffer.from(h(keccak256(Buffer.from("420/AI/CMP/MANIFEST/V1")))+W(config.chainId)+a(ap.computeAdapter)+args,"hex"));
 const nativeConsent=args=>keccak256(Buffer.from(args,"hex")); // deterministic fixture of native digest view; not an EVM signature
 const call=(to,data)=>{
  const sig=data.slice(0,10),args=data.slice(10),is=x=>sig===sel(x),one=x=>pack([x]),ref="0x"+args.slice(0,64);
  if(to===config.registry){
   const d=Object.values(config.dependencies).find(x=>h(keccak256(Buffer.from(x.id)))===args.slice(0,64));assert.ok(d);
   if(is("getService(bytes32)"))return pack([a(d.ref),h(codeHash),Z,W(1),W(1),W(1)]);
   if(is("getRegistrationProfile(bytes32,uint32)"))return pack([W(3),W(1),Z,h(commitment)]);
   if(is("isGenesisCanonicalServiceId(bytes32)"))return one(W(1));
  }
  if(to===aiRoot||to===cmpRoot){
   const parts=to===aiRoot?ap:cp;
   for(const [k,v] of Object.entries(parts))if(is(k+"()"))return one(a(v));
   if(is("componentGraphHash()"))return one(h(to===aiRoot?aiGraphHash:computeGraphHash));
   if(to===aiRoot&&is("canUseDeployment(bytes32)"))return one(W(active?1:0));
  }
  if(to===ap.computeAdapter){
   const parts={computeRouter:cmpRoot,jobs:ap.jobManager,aiProviders:ap.providerRegistry,models:ap.modelRegistry,deployments:ap.deploymentRegistry,computeJobs:cp.jobRegistry,computeMatches:cp.matchRegistry,computeFunding:cp.fundingAdapter,computeEntitlements:cp.settlementAdapter,computeProviders:cp.providerRegistry,computeRequests:requestAuthority};
   for(const [k,v] of Object.entries(parts))if(is(k+"()"))return one(a(v));
   if(is("computeManifestHash(bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint256,uint64)"))return nativeManifest(args);
   if(is("getBinding(bytes32)")){
    const j=jobs.get(ref);if(!j||hidden)throw Error("not materialized");
    const e=j.expected,c=e.candidate;return pack([h(j.signed),h(j.id),h(computeGraphHash),h(c.deploymentId),h(c.aiProviderId),h(c.computeProviderId),h(c.nativeModelVersionId),h(j.consent.workloadType),h(c.computeRequirementId),h(c.privacyPolicyId),h(c.verificationProfileId),h(c.outputSchemaCommitment),h(j.match),h(c.offerId),h(c.resourceId),a(payer),a(beneficiary),W(e.maximumPrice),W(tamper==="price"?421:c.quotedPrice),W(e.deadline),h(j.result),h(j.verificationRef),h(j.entitlement),h(j.settlement),h(j.refund),W(1),W(1)]);
   }
  }
  if(to===ap.jobManager&&is("computeAdapter()"))return one(a(ap.computeAdapter));
  if(to===cp.jobRegistry&&is("requestEvidence()"))return one(a(requestAuthority));
  if(to===ap.deploymentRegistry&&is("getDeployment(bytes32)")){assert.equal(ref,deploymentId);return pack([h(aiProviderId),h(modelVersionId),h(offerId),H("pricing").slice(2),h(keccak256(Buffer.from(manifest))),Z,h(H("region")),h(H("sla")),W(1),W(1),W(2),W(1)])}
  if(to===ap.providerRegistry&&is("providers(bytes32)"))return pack([a(operator),a(beneficiary),h(H("ai manifest")),h(H("security")),h(providerId),W(1),W(1),W(2),W(1)]);
  if(to===ap.modelRegistry&&is("modelVersions(bytes32)"))return pack([h(H("model")),W(1),h(H("artifact manifest")),h(H("weights")),h(H("runtime")),h(requirement),h(schema),h(verification),h(H("license")),W(1),W(2),W(1)]);
  if(to===cp.offerRegistry&&is("isEffective(bytes32)"))return one(W(active?1:0));
  if(to===cp.offerRegistry&&is("offer(bytes32)"))return pack([h(providerId),h(nodeId),h(resourceId),W(1),W(1),a(operator),a(beneficiary),h(H("class")),h(H("hardware")),h(H("runtime")),h(H("capabilities")),W(2),h(H("jurisdiction")),W(1),W(9999999999),h(H("pricing")),W(1),W(price),W(1),Z,W(1),W(price),W(price),Z,h(H("pricing terms")),W(1),Z,W(1),W(1)]);
  if(to===requestAuthority&&is("authorizationDigest((address,address,bytes32,bytes32,bytes32,bytes32,uint64,uint64,uint256,uint256))"))return nativeConsent(args);
  if(to===requestAuthority&&is("getRequest(bytes32)")){
   const j=bySigned.get(ref),c=j.consent;return pack([a(c.owner),a(c.payer),h(j.signed),h(c.manifestHash),h(c.workloadType),h(c.inputCommitment),h(c.outputSchemaCommitment),W(c.deadline),W(c.authorizationExpiry),W(c.maxSpend),W(c.nonce),W(1)]);
  }
  if(to===ap.requestRegistry&&is("getRequest(bytes32)")){const j=jobs.get(ref),e=j.expected,c=e.candidate;return pack([a(e.actor),h(c.nativeModelVersionId),h(j.consent.workloadType),e.requestDigest,h(c.privacyPolicyId),h(c.verificationProfileId),W(e.maximumPrice),W(e.deadline),h(j.signed),h(j.id),h(c.aiProviderId),W(states.indexOf(j.status))])}
  if(to===cp.jobRegistry&&is("job(bytes32)")){
   const j=byCompute.get(ref),c=j.consent;return pack([a(c.owner),h(j.signed),h(j.signed),h(c.manifestHash),h(c.workloadType),h(c.inputCommitment),h(c.outputSchemaCommitment),h(j.match),h(j.id),h(j.acceptance),h(j.assignment),a(j.assignment?operator:null),h(j.result),a(j.verificationRef?A("independent verifier"):null),h(j.verificationRef),h(j.settlement??j.refund),h(H("verification policy")),h(H("verification commitment")),W(1),W(c.deadline),W(j.revision),W(states.indexOf(j.status))]);
  }
  if(to===cp.matchRegistry&&is("getMatch(bytes32)")){const j=byMatch.get(ref);return pack([h(j.id),h(j.signed),h(j.consent.manifestHash),h(offerId),h(resourceId),h(providerId),h(nodeId),W(1),a(owner),a(operator),h(j.priceRef),h(j.acceptance),W(1)])}
  if(to===cp.matchRegistry&&is("priceReservationForJob(bytes32)"))return one(h(byCompute.get(ref).priceRef));
  if(to===cp.matchRegistry&&is("priceReservation(bytes32)")){const j=byPrice.get(ref),e=j.expected;return pack([h(j.id),h(j.match),h(offerId),h(j.signed),a(owner),a(payer),h(providerId),h(resourceId),W(1),a(beneficiary),h(H("pricing")),W(1),W(e.maximumPrice),W(e.maximumPrice),W(e.maximumPrice),h(H("dispute")),W(1),W(1),W(1),W(1),W(1),W(1),W(1)])}
  if(to===cp.fundingAdapter&&is("credit(bytes32)")){const j=byCompute.get(ref),e=j.expected;return pack([h(j.signed),a(owner),a(tamper==="payer"?A("wrong payer"):payer),W(e.maximumPrice),W(e.maximumPrice),W(e.deadline),h(H("safety"+j.id)),W(1),W(j.refund?1:0),W(j.entitlement?1:0),W(j.earned??0),h(j.entitlement?H("provider obligation"+j.id):null),h(j.residual?H("residual"+j.id):null),Z])}
  if(to===cp.fundingAdapter&&is("funded(bytes32,address,bytes32)"))return one(W(tamper==="funding"?0:1));
  if(to===cp.workerEvidence&&is("getAssignment(bytes32)")){
   const j=[...byCompute.values()].find(x=>x.assignment===ref);assert.ok(j);
   return pack([h(j.id),h(j.match),h(j.acceptance),h(resourceId),a(operator),W(1),h(j.result),h(j.receiptHash),h(tamper==="workerOutput"?H("wrong output"):j.outputHash),W(1)]);
  }
  if(to===cp.settlementAdapter&&is("entitlement(bytes32)")){const j=byEntitlement.get(ref),e=j.expected;return pack([h(j.id),h(j.signed),h(j.match),h(j.priceRef),h(j.verificationRef),h(j.result),a(A("independent verifier")),a(payer),h(providerId),h(resourceId),a(beneficiary),h(H("pricing")),W(1),W(e.maximumPrice),W(j.earned),W(e.maximumPrice),W(e.maximumPrice),W(1),W(1)])}
  if(to===cp.settlementAdapter&&is("settled(bytes32,bytes32,bytes32)")){const j=byCompute.get(ref);return one(W(j.settlement&&args.slice(64,128)===h(j.verificationRef)&&args.slice(128)===h(j.settlement)?1:0))}
  if(to===cp.settlementAdapter&&is("payerRefund(bytes32)")){const j=byCompute.get(ref);return pack([h(j.id),h(H("refund obligation"+j.id)),h(H("refund claim"+j.id)),h(j.residualPayout??j.refund),a(payer),W(j.residual??j.expected.maximumPrice),W(j.residual?1:0),W(1),W(j.residualPayout||j.refund?1:0)])}
  if(to===cp.settlementAdapter&&is("refunded(bytes32,bytes32)")){const j=byCompute.get(ref);return one(W(h(j.refund??j.residualPayout)===args.slice(64)?1:0))}
  throw Error("unknown fixture ABI "+to+" "+sig);
 };
 const fetcher=async(url,init)=>{
  const x=JSON.parse(init.body);let result,error;
  try{if(x.method==="eth_chainId")result="0x"+config.chainId.toString(16);
   else if(x.method==="eth_getBlockByNumber")result=x.params[0]==="0x0"?{number:"0x0",hash:genesis}:{number:"0x1",hash:checkpoint};
   else if(x.method==="eth_getCode"){assert.deepEqual(x.params[1],{blockHash:checkpoint,requireCanonical:true});result=code}
   else if(x.method==="eth_call"){assert.deepEqual(x.params[1],{blockHash:checkpoint,requireCanonical:true});result=call(x.params[0].to,x.params[0].data)}
   else throw Error("unknown RPC");
  }catch(e){error={code:-32000,message:e.message}}
  return new Response(JSON.stringify({jsonrpc:"2.0",id:x.id,...(error?{error}:{result})}),{status:200});
 };
 const authority=createComputeAuthority420(config,options,{fetcher});
 const projection={worker:async id=>({workerId:id,providerId,resourceId,nodeId,activeOfferIds:[offerId],availableCapacityUnits:String(capacity),finality:"finalized",authoritative:false})};
 const authorize=async plan=>"wallet:"+createHmac("sha256","qualification-only consent").update(digest420(plan)).digest("hex");
 const transport={
  discoverMusicDeployments:async()=>[{deploymentId,workerId,manifest:tamper==="manifest"?manifest+" ":manifest}],
  async submitAuthorized({plan,authorizationRef,privateRequest,idempotencyKey}){
   assert.equal(authorizationRef,await authorize(plan));assert.equal(digest420(privateRequest),plan.expected.requestDigest);assert.equal(plan.expected.idempotencyKey,idempotencyKey);
   if(jobs.has(plan.expected.aiRequestId))throw Error("duplicate execution attempted");
   assert.deepEqual(plan.steps.map(x=>x.method),["createRequest","registerSignedRequest","bindComputeRequest","createJob","fund","recordFunding","bindComputeJob","syncAcceptedMatch"]);
   const e=plan.expected,amount=BigInt(e.maximumPrice);assert.equal(e.actor,owner);assert.equal(plan.consent.payer,payer);assert.equal(amount,price);assert.ok(balance>=amount);assert.ok(capacity>0);
   const j={id:H(e.aiRequestId+":job"),signed:plan.signedRequestId,expected:structuredClone(e),consent:structuredClone(plan.consent),status:"ACCEPTED",revision:4,match:H(e.aiRequestId+":match"),priceRef:H(e.aiRequestId+":price"),acceptance:H(e.aiRequestId+":accept"),payload:structuredClone(privateRequest)};
   jobs.set(e.aiRequestId,j);byCompute.set(j.id,j);bySigned.set(j.signed,j);byMatch.set(j.match,j);byPrice.set(j.priceRef,j);balance-=amount;escrow+=amount;capacity--;submissions++;
   if(lost){lost=false;throw Error("connection lost after finalized execution")}
  },
  async cancelAuthorized({plan,authorizationRef}){assert.equal(authorizationRef,await authorize(plan));const j=jobs.get(plan.expected.aiRequestId);assert.equal(j.status,"ACCEPTED");assert.equal(plan.steps[0].args[1],String(j.revision));j.status="CANCELLED";j.revision++;cancellations++;capacity++},
  loadResultManifest:async({computeJobId})=>structuredClone(byCompute.get(computeJobId).manifest),
  loadResultArtifact:async({storageRef})=>Buffer.from(tamper==="artifact"?Buffer.from("substitution"):artifacts.get(storageRef))
 };
 const client=createComputeExecutionClient420({config,authority,projection,transport,graph:computeGraphHash});
 const provider=(job,operation)=>new CanonicalComputeGenerationProvider420({computeClient:client,config,computeGraphHash,context:{job,operation},maximumPrice:"500",authorizeIntent:authorize});
 function runtime(j){
  return new ProviderRuntime420({config:{chainId:String(config.chainId),computeGraphHash,providerId,runtimeId:"local-music-renderer",resourceIds:[resourceId]},signingKey:keys.privateKey,stateStore:new FileRuntimeStateStore420(join(dir,"runtime.json")),canonicalClient:{
   environment:async()=>({chainId:String(config.chainId),computeGraphHash}),
   job:async()=>({jobId:j.id,aiRequestId:j.expected.aiRequestId,computeRequestId:j.signed,assignmentRef:j.assignment,inputCommitment:j.expected.requestDigest,manifestHash:j.consent.manifestHash,providerId,resourceId,modelVersionId,workloadClass:"MUSIC_GENERATION",privacyPolicyId:privacy,verificationProfileId:verification,deadlineMs:j.expected.deadline*1000,status:j.status,resultCommitment:j.outputHash}),
   submitReceipt:async({signedManifest,signedReceipt,receiptId,idempotencyKey})=>{assert.ok(verifySignedObject420(signedManifest,keys.publicKey));assert.ok(verifySignedObject420(signedReceipt,keys.publicKey));assert.equal(receiptId,idempotencyKey);assert.equal(signedReceipt.payload.jobId,j.id);assert.equal(signedReceipt.payload.assignmentRef,j.assignment);assert.equal(signedReceipt.payload.resultCommitment,"0x"+digest420(j.manifest));j.outputHash=signedReceipt.payload.resultCommitment;j.receiptHash="0x"+signedReceipt.digest;j.result=keccak256(Buffer.from(h(keccak256(Buffer.from("420/COMPUTE/STRICT_RESULT/V1")))+W(config.chainId)+a(cp.workerEvidence)+h(j.id)+h(j.signed)+h(j.consent.manifestHash)+h(j.match)+h(j.acceptance)+h(j.assignment)+h(resourceId)+W(1)+a(operator)+h(j.receiptHash)+h(j.outputHash),"hex"));j.status="RESULT_COMMITTED";j.revision++;return {receiptId}}
  },privatePayloads:{get:async()=>Buffer.from(JSON.stringify(j.payload))},commitmentVerifier:async(payload,c)=>digest420(JSON.parse(payload.toString()))===c,executor:{async execute({payload}){
   const request=JSON.parse(payload.toString());renders++;
   const freq=110+parseInt(digest420(request.prompt).slice(0,2),16),instrument=waveform(request.durationSec,freq),voice=new Int16Array(instrument.length),mix=new Int16Array(instrument.length);
   if(request.mode==="VOCAL"){const syllables=(request.lyrics??"la").split(/\s+/);for(let i=0;i<voice.length;i++){const k=Math.min(syllables.length-1,Math.floor(i/voice.length*syllables.length)),f=180+(syllables[k].charCodeAt(0)||0);voice[i]=Math.round(5000*(Math.sin(2*Math.PI*f*i/8000)+0.25*Math.sin(2*Math.PI*f*3*i/8000)))}}
   const reference=request.referenceAudio?waveform(request.durationSec,220,0.1):null;
   if(reference)assert.equal(request.referenceAudio.storageRef,"local://approved-reference");
   for(let i=0;i<mix.length;i++)mix[i]=Math.max(-32768,Math.min(32767,instrument[i]+voice[i]+(reference?.[i]??0)));
   const items=[];const put=(kind,bytes,label)=>{const storageRef="local://"+j.id+"/"+kind+"/"+label;artifacts.set(storageRef,bytes);items.push({kind,storageRef,integrity:"sha256:"+createHash("sha256").update(bytes).digest("hex"),label})};
   put("MIX",wav(mix),"mix");put("STEM",wav(request.mode==="VOCAL"?voice:instrument),"stem");
   if(request.mode==="VOCAL"&&request.lyrics)put("LYRICS_TIMING",Buffer.from(JSON.stringify({lyrics:request.lyrics,durationSec:request.durationSec})),"lyrics");
   put("ARTWORK",Buffer.from('<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16"><rect width="16" height="16" fill="#'+digest420(request.prompt).slice(0,6)+'"/></svg>'),"artwork");
   j.manifest=validateOutputManifest420({providerId:"420ai-compute-market",providerRevision:"hz-gca-3-v1:"+computeGraphHash,modelId:capability.modelId,modelVersion:capability.modelVersion,providerJobRef:j.id,artifacts:items});return {resultCommitment:"0x"+digest420(j.manifest)};
  }}});
 }
 return {config,authority,client,provider,transport,authorize,computeGraphHash,owner,capability,money,artifacts,dir,get submissions(){return submissions},get cancellations(){return cancellations},get renders(){return renders},setCapacity:v=>{capacity=v},setPrice:v=>{price=BigInt(v)},setActive:v=>{active=v},setTamper:v=>{tamper=v},loseResponse:()=>{lost=true},hide:v=>{hidden=v},
  job:id=>byCompute.get(id),async execute(id){const j=byCompute.get(id);assert.equal(j.status,"ACCEPTED");j.status="RUNNING";j.assignment=H(id+":assignment");j.revision++;await runtime(j).process(id,"private-payload");assert.equal(j.status,"RESULT_COMMITTED");assert.equal((await runtime(j).resumeSubmission(id)).status,"submitted")},
  verify(id,earned=quote){const j=byCompute.get(id);assert.equal(j.status,"RESULT_COMMITTED");j.status="VERIFIED";j.revision++;j.verificationRef=H(id+":verification");j.entitlement=H(id+":entitlement");byEntitlement.set(j.entitlement,j);j.earned=BigInt(earned);if(j.earned<BigInt(j.expected.maximumPrice))j.residual=BigInt(j.expected.maximumPrice)-j.earned},
  settle(id){const j=byCompute.get(id);assert.equal(j.status,"VERIFIED");assert.ok(escrow>=j.earned);escrow-=j.earned;paid+=j.earned;j.status="SETTLED";j.settlement=H(id+":settlement");j.revision++;capacity++},
  expire(id){const j=byCompute.get(id);assert.ok(["ACCEPTED","RUNNING"].includes(j.status));j.status="EXPIRED";j.revision++;capacity++},
  refund(id){const j=byCompute.get(id);if(j.status==="SETTLED"){assert.ok(j.residual&&!j.residualPayout);escrow-=j.residual;balance+=j.residual;j.residualPayout=H(id+":residual payout")}else{assert.ok(["CANCELLED","EXPIRED","FAILED"].includes(j.status));const amount=BigInt(j.expected.maximumPrice);escrow-=amount;balance+=amount;j.refund=H(id+":refund");j.status="REFUNDED";j.revision++}},
  close:()=>rm(dir,{recursive:true,force:true})
 };
}
