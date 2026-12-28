// HZ-R09 isolated native qualification ONLY. No production keys, network, or operator authority.
import assert from "node:assert/strict";
import {readFile,writeFile,mkdir} from "node:fs/promises";
import {resolve} from "node:path";
import {createHash,generateKeyPairSync} from "node:crypto";
import {ProviderRuntime420} from "../../services/420ai-provider/src/runtime.js";
import {FileRuntimeStateStore420} from "../../services/420ai-provider/src/state-store.js";
import {verifySignedObject420,digestObject420} from "../../services/420ai-provider/src/canonical-json.js";
import {Contract,ContractFactory,JsonRpcProvider,Wallet,NonceManager,ZeroAddress,ZeroHash,id,keccak256,getBytes,verifyMessage} from "ethers";
import {createComputeAuthority420,nativeAIRequest420} from "../../hz/service/src/compute-authority.mjs";
import {createComputeExecutionClient420,financialClosed420} from "../../hz/service/src/compute-execution.mjs";
import {dependencyIds} from "../../hz/service/src/config.mjs";
import {digest420,buildGenerationRequest420,validateOutputManifest420} from "../../hz/generate/src/schema.js";
import {sendSmartAccountExecution} from "../../wallet/web/core/execution.js";
import {waitForWalletReceipt420} from "../../wallet/web/core/transaction-lifecycle.js";

const CHAIN=31337, RPC="http://127.0.0.1:8545";
assert.equal(process.env.HZ_NATIVE_QUALIFICATION,"isolated-anvil-only");
const rpc=new JsonRpcProvider(RPC,CHAIN,{staticNetwork:true,cacheTimeout:-1});
assert.equal(BigInt(await rpc.send("eth_chainId",[])),BigInt(CHAIN));
assert.match(await rpc.send("web3_clientVersion",[]),/anvil/i);
const E=resolve("hz-r09-native-evidence");await mkdir(E,{recursive:true});
const records=[], deployments={}, outputs=new Map(), artifacts=new Map();let tamper=null;
const jstr=x=>JSON.stringify(x,(_,v)=>typeof v==="bigint"?v.toString():v,2);
async function save(){await writeFile(resolve(E,"native-transcript.json"),jstr({chainId:CHAIN,rpc:"loopback-only",deployments,records})+"\n")}
const A=async c=>(await c.getAddress()).toLowerCase();
const meta=id("HZ-R09 disposable qualification metadata");
const admin=await rpc.getSigner(0),operator=await rpc.getSigner(1),beneficiary=await rpc.getSigner(2),
 attestor=await rpc.getSigner(3),selector=await rpc.getSigner(4);
const gov=(await admin.getAddress()).toLowerCase(),op=(await operator.getAddress()).toLowerCase(),
 ben=(await beneficiary.getAddress()).toLowerCase();
const ownerKey=Wallet.createRandom().connect(rpc),owner=new NonceManager(ownerKey),verifierKey=Wallet.createRandom();
const verifier=verifierKey.address.toLowerCase();
const controller=ownerKey.address.toLowerCase();
await rpc.send("anvil_setBalance",[controller,"0x56bc75e2d63100000"]);
async function artifact(name){return JSON.parse(await readFile(resolve("contracts/out",name+".sol",name+".json"),"utf8"))}
async function deploy(name,args=[]){const art=await artifact(name);const c=await new ContractFactory(art.abi,art.bytecode.object,admin).deploy(...args);
 const r=await c.deploymentTransaction().wait();assert.equal(r.status,1);const addr=await A(c),code=await rpc.send("eth_getCode",[addr,"latest"]);
 assert.notEqual(code,"0x");deployments[name]={address:addr,tx:r.hash,codeHash:keccak256(code)};return c}
async function tx(c,who,method,args=[],value=0n){console.log("native call "+method+" "+await A(c));const t=await c.connect(who).getFunction(method)(...args,{value});const r=await t.wait();assert.equal(r.status,1);
 records.push({method,target:await A(c),tx:r.hash,block:r.blockNumber,actor:(await who.getAddress()).toLowerCase()});return r}
function event(c,r,name){for(const l of r.logs){try{const p=c.interface.parseLog(l);if(p?.name===name)return p.args}catch{}}throw Error("missing "+name)}
async function now(){return Number((await rpc.getBlock("latest")).timestamp)}
async function finalize(){const latest=BigInt(await rpc.send("eth_blockNumber",[]));await rpc.send("anvil_mine",["0x80","0x1"]);
 const f=await rpc.send("eth_getBlockByNumber",["finalized",false]);assert.ok(BigInt(f.number)>=latest,"native finalized checkpoint has not caught up");return f.hash}
async function phase(name,body){try{await body();records.push({phase:name,status:"PASS"});await save();console.log("PASS "+name)}catch(e){records.push({phase:name,status:"FAIL",error:String(e.shortMessage??e.message).slice(0,1000)});await save();throw e}}
let caps,auth,vaultPolicy,vaultRegistry,accounting,vault,requests,funding,providers,nodes,resources,offers,matches,workers,policy,verification,disputes,entitlements,jobs,cmp,ai,aiJobs,aiProviders,models,aiDeployment,registry,smart,smartState,client,authority,config,graph,transport;
let providerId,nodeId,resourceId,offerId,manifest,capability,workerId,actor;
const VAULT=id("hz-r09 isolated vault"),COMPONENT=id("420/COMPONENT/VAULT/V1"),price=420n;
let nonce=0;
const grant=async(who,component,action,scope,amount=0n)=>tx(caps,admin,"createGrant",[id("hz-grant-"+(++nonce)),who,component,action,scope,amount,0,0,0,0]);
const grantJob=async(who,job,action,amount=0n)=>grant(who,await auth.COMPONENT_COMPUTE(),action,await auth.scopeJob(job),amount);
const vid=s=>id("420/VAULT/"+s+"/V1");
await phase("actual contract deployment and role-scoped test participants",async()=>{
 caps=await deploy("CapabilityRegistry420");auth=await deploy("ComputeAuthorization420",[await A(caps)]);
 await tx(caps,admin,"registerProtocolComponent",[COMPONENT,gov]);await tx(caps,admin,"registerProtocolComponent",[await auth.COMPONENT_COMPUTE(),gov]);
 vaultPolicy=await deploy("CMPVaultAuthorization420",[await A(caps),VAULT]);const policies=await deploy("VaultPolicyRegistry420",[gov]);
 vaultRegistry=await deploy("VaultRegistry420",[await A(vaultPolicy),await A(policies)]);accounting=await deploy("VaultAccounting420",[await A(vaultRegistry)]);
 for(const name of ["AUTHORIZATION","ASSET","RELEASE","ACCOUNTING"])await tx(policies,admin,"setPolicy",[id(name),vid("POLICY/"+name),meta,ZeroHash,true]);
 vault=await deploy("AssetVault420",[VAULT,await A(vaultRegistry),await A(vaultPolicy),await A(accounting),gov]);
 await tx(vaultRegistry,admin,"registerVault",[VAULT,await A(vault),vid("TYPE/ESCROW"),id("AUTHORIZATION"),id("ASSET"),id("RELEASE"),id("ACCOUNTING"),ZeroHash,ZeroHash,ZeroHash]);
 requests=await deploy("ComputeJobSignedRequestAuthority420");funding=await deploy("ComputeEscrowFunding420",[await A(requests),await A(vault)]);
 providers=await deploy("ComputeProviderRegistry420",[gov]);nodes=await deploy("ComputeNodeRegistry420",[await A(providers),gov]);
 resources=await deploy("ComputeResourceRegistry420",[await A(nodes),gov]);offers=await deploy("ComputeOfferRegistry420",[await A(resources),await A(auth)]);
 matches=await deploy("ComputeAcceptedPriceMatch420",[await A(resources),await A(auth),await A(funding),await A(offers)]);
 workers=await deploy("ComputeJobMatchedWorkerEvidence420",[await A(matches),await A(auth)]);
 policy=await deploy("ComputeVerifierIndependencePolicy420",[gov,await attestor.getAddress(),await selector.getAddress()]);
 verification=await deploy("ComputeJobAudioManifestVerification420",[await A(matches),await A(auth),await A(policy)]);
 disputes=await deploy("ComputeDisputeResolution420",[await A(matches),await A(auth),await A(policy)]);
 entitlements=await deploy("ComputeVerifiedEntitlement420",[await A(matches),await A(auth),await A(verification),await A(disputes)]);
 jobs=await deploy("ComputeJobRegistry420",[await A(requests),await A(funding),await A(matches),await A(workers),await A(verification),await A(entitlements)]);
 for(const c of [funding,matches,workers,verification,entitlements])await tx(c,admin,"bindJobs",[await A(jobs)]);
 await tx(verification,admin,"setApprovedProfile",[await verification.AUDIO_PROFILE_ID(),true]);
 await tx(disputes,admin,"bindEntitlements",[await A(entitlements)]);await tx(disputes,admin,"bindJobs",[await A(jobs)]);await tx(funding,admin,"bindSettlement",[await A(entitlements)]);
 await tx(vaultPolicy,admin,"bindVault",[await A(vault)]);await tx(vaultPolicy,admin,"bindFunding",[await A(funding)]);await tx(vaultPolicy,admin,"bindSettlement",[await A(entitlements)]);
 const scope=await vaultPolicy.scopeForVault(VAULT);
 for(const action of ["CREATE_OBLIGATION","RELEASE_OBLIGATION","CANCEL_OBLIGATION"])await grant(await A(funding),COMPONENT,vid("ACTION/"+action),scope);
 for(const action of ["RELEASE_OBLIGATION","CLAIM"])await grant(await A(entitlements),COMPONENT,vid("ACTION/"+action),scope);
 await tx(vaultPolicy,admin,"seal");
 providerId=event(providers,await tx(providers,operator,"register",[meta,id("security"),ben]),"ProviderRegistered")[0];
 await tx(providers,admin,"activate",[providerId]);
 nodeId=event(nodes,await tx(nodes,operator,"register",[providerId,meta,id("endpoint"),(await now())+86400]),"NodeRegistered")[0];
 await tx(nodes,operator,"activate",[nodeId]);
 resourceId=event(resources,await tx(resources,operator,"register",[nodeId,await resources.GPU_INFERENCE(),meta,id("runtime"),id("capability"),16]),"ResourceRegistered")[0];
 await tx(resources,operator,"activate",[resourceId]);
 const pricing=id("cmp/fixed/native-420/v1");
 offerId=event(offers,await tx(offers,operator,"publish",[resourceId,pricing,1,price,(await now())+86400]),"OfferPublished")[0];
 assert.ok(await offers.isEffective(offerId));
 cmp=await deploy("ComputeRouter420",await Promise.all([jobs,funding,matches,workers,verification,disputes,entitlements,providers,nodes,resources,offers].map(A)));
 graph=await cmp.componentGraphHash();
 const aiAuth=await deploy("AIAuthorization420",[await A(caps)]);aiProviders=await deploy("AIProviderRegistry",[gov]);models=await deploy("AIModelRegistry",[gov]);
 aiDeployment=await deploy("AIModelDeploymentRegistry420",[await A(aiAuth),await A(aiProviders),await A(models)]);
 aiJobs=await deploy("AIJobManager",[gov]);ai=await deploy("AIComputeAdapter420",[await A(aiJobs),await A(aiAuth),await A(cmp),await A(aiProviders),await A(models),await A(aiDeployment)]);
 await tx(aiJobs,admin,"bindComputeAdapter",[await A(ai)]);
 const aiPolicy=await deploy("AIPolicyRegistry420",[gov]),aiReq=await deploy("AIRequestRegistry420",[await A(aiJobs)]),aiRes=await deploy("AIResultRegistry420",[await A(aiJobs)]);
 const aiRouter=await deploy("AIRouter420",await Promise.all([aiProviders,models,aiJobs,aiAuth,aiPolicy,aiDeployment,aiReq,aiRes,ai].map(A)));
 const aiProvider=id("hz-native-provider"),model=id("hz-native-model"),version=id("hz-native-version"),deploymentId=id("hz-native-deployment");
 const privacy=id("hz-native-test-privacy"),profile=await verification.AUDIO_PROFILE_ID(),requirement=id("hz-native-requirement"),schema=await verification.AUDIO_OUTPUT_SCHEMA();
 await tx(aiProviders,operator,"registerProvider",[aiProvider,op,ben,meta,meta,providerId]);await tx(aiProviders,operator,"activate",[aiProvider]);
 await tx(models,owner,"registerModel",[model,meta,meta]);await tx(models,owner,"registerVersion",[version,model,1,meta,meta,meta,requirement,schema,profile,meta]);
 capability={schema:"420hz-music-capabilities-v1",modelVersionId:version,modelId:"qualification:music",modelVersion:"1",maxDurationSec:60,modes:["VOCAL","INSTRUMENTAL"],supportsLyrics:true,supportsReferenceAudio:false,referenceAudioPaths:[],outputKinds:["MIX"],privacyPolicyId:privacy};
 manifest=JSON.stringify(capability);
 await tx(aiDeployment,operator,"registerDeployment",[deploymentId,aiProvider,version,offerId,pricing,keccak256(Buffer.from(manifest)),(await now())+86400,meta,meta]);
 await tx(aiDeployment,operator,"setState",[deploymentId,2]);workerId=id("hz-native-worker-advisory");
 const entryPoint=await deploy("EntryPoint420"),factory=await deploy("SmartAccountFactory420",[await A(entryPoint),await A(caps)]);
 const salt=id("hz-r09 disposable owner");actor=(await factory.getFunction("getAddress")(controller,controller,salt)).toLowerCase();
 await tx(factory,owner,"createAccount",[controller,controller,salt]);const art=await artifact("SmartAccount420");smart=new Contract(actor,art.abi,owner);
 const funded=await owner.sendTransaction({to:actor,value:100000n});assert.equal((await funded.wait()).status,1);
 smartState={deployed:true,controllerIsOwner:true,owner:controller,smartAccount:actor,factoryAddress:await A(factory),entryPoint:await A(entryPoint),capabilityRegistry:await A(caps),authorizationEpoch:await smart.authorizationEpoch(),expectedChainId:CHAIN};
 registry=await deploy("ProtocolRegistry",[gov]);const commitment=id("hz-native-interface");
 for(const [k,c] of [["ai",aiRouter],["computeMarket",cmp]]){
   assert.ok(await registry.isGenesisCanonicalServiceId(id(dependencyIds[k])));
   await tx(registry,admin,"publishRegisteredService",[id(dependencyIds[k]),await A(c),meta,1,true,3,meta,ZeroHash,commitment]);
 }
 // Direct authority constructor for disposable chain only. No weakening of production registryOptions.
 config={production:true,chainId:CHAIN,networkId:"isolated-hz-r09",serviceId:id("hz-native-service"),registry:await A(registry),commitment,dependencies:{
 ai:{id:dependencyIds.ai,ref:await A(aiRouter),version:1,commitment},computeMarket:{id:dependencyIds.computeMarket,ref:await A(cmp),version:1,commitment}}};
 const genesis=await rpc.send("eth_getBlockByNumber",["0x0",false]);
 await finalize();
 authority=createComputeAuthority420(config,{url:RPC,genesisHash:genesis.hash,registryCodeHash:deployments.ProtocolRegistry.codeHash});
 const snapshot=await authority.snapshot();assert.equal(snapshot.graph,graph);
 const projection={worker:async w=>{assert.equal(w,workerId);return {authoritative:false,workerId,providerId,resourceId,nodeId,activeOfferIds:[offerId],availableCapacityUnits:"2",finality:"finalized"}}};
 const walletRpc={request:async(method,params=[])=>{
   if(method==="eth_sendTransaction"){assert.equal(params.length,1);const t=params[0];assert.equal(t.from,controller);assert.equal(t.to,actor);const sent=await owner.sendTransaction({to:t.to,data:t.data,value:BigInt(t.value)});return sent.hash}
   assert.ok(["eth_chainId","eth_call","eth_estimateGas","eth_getTransactionReceipt","eth_getBlockByNumber","eth_blockNumber"].includes(method));return rpc.send(method,params)
 }};
 async function walletCall(c,method,args=[],value=0n){
   const submitted=await sendSmartAccountExecution(walletRpc,controller,smartState,{target:await A(c),data:c.interface.encodeFunctionData(method,args),value,expectedChainId:CHAIN});
   const confirmed=await waitForWalletReceipt420(walletRpc,submitted.txHash,{expectedChainId:CHAIN,attempts:15,delayMs:100});
   records.push({method,actor,target:await A(c),tx:submitted.txHash,block:confirmed.receipt.blockNumber,wallet:"SmartAccount420 owner"});
   return await rpc.getTransactionReceipt(submitted.txHash);
 }
 const approved=new Set();
 const approve=async plan=>{const d="0x"+digest420(plan),sig=await ownerKey.signMessage(getBytes(d));approved.add(sig);return sig};
 function verifyApproval(plan,sig){assert.ok(approved.delete(sig),"missing one-time test Wallet approval");assert.equal(verifyMessage(getBytes("0x"+digest420(plan)),sig).toLowerCase(),controller);assert.equal(plan.chainId,String(CHAIN));assert.equal(plan.expected.actor,actor)}
 let lose=false;
 transport={
 discoverMusicDeployments:async()=>[{deploymentId,workerId,manifest}],
 async submitAuthorized({plan,authorizationRef,privateRequest,idempotencyKey}){
  verifyApproval(plan,authorizationRef);assert.equal(digest420(privateRequest),plan.expected.requestDigest);assert.equal(idempotencyKey,plan.expected.idempotencyKey);
  const e=plan.expected,s=plan.steps;assert.deepEqual(s.map(x=>x.method),["createRequest","registerSignedRequest","bindComputeRequest","createJob","fund","recordFunding","bindComputeJob","syncAcceptedMatch"]);
  assert.deepEqual(s.map(x=>x.target),await Promise.all([aiJobs,requests,ai,jobs,funding,jobs,ai,ai].map(A)));
  await walletCall(aiJobs,s[0].method,s[0].args);
  const d=await requests.authorizationDigest(plan.consent);assert.equal(d,plan.signedRequestId);
  const sig=await ownerKey.signMessage(getBytes(d));assert.equal(await smart.isValidSignature(d,sig),"0x1626ba7e");
  await walletCall(requests,"registerSignedRequest",[plan.consent,sig,sig]);await walletCall(ai,s[2].method,s[2].args);
  const created=await walletCall(jobs,s[3].method,s[3].args),job=event(jobs,created,"JobCreated")[0];
  await walletCall(funding,"fund",[job],BigInt(s[4].value));await walletCall(jobs,"recordFunding",[job,1,job]);await walletCall(ai,"bindComputeJob",[e.aiRequestId,job]);
  const matched=event(matches,await walletCall(matches,"propose",[job,resourceId,offerId]),"MatchProposed")[1];
  await walletCall(jobs,"recordMatch",[job,2,matched]);await grantJob(op,job,await auth.ACTION_ACCEPT_MATCH(),price);await tx(matches,operator,"acceptMatch",[job,3]);
  await walletCall(ai,"syncAcceptedMatch",[e.aiRequestId]);await finalize();
  if(lose){lose=false;throw Error("qualification-only lost response after native finality")}
 },
 async cancelAuthorized({plan,authorizationRef}){verifyApproval(plan,authorizationRef);assert.deepEqual(plan.steps.map(x=>x.method),["recordCancellation","syncTermination"]);assert.deepEqual(plan.steps.map(x=>x.target),await Promise.all([jobs,ai].map(A)));
  await walletCall(jobs,"recordCancellation",plan.steps[0].args);await walletCall(ai,"syncTermination",plan.steps[1].args);await finalize()},
 loadResultManifest:async({computeJobId})=>{const out=structuredClone(outputs.get(computeJobId));if(tamper==="manifest")out.artifacts[0].label="substituted";return out},
 loadResultArtifact:async({storageRef})=>tamper==="artifact"?Buffer.from("substituted"):Buffer.from(artifacts.get(storageRef)),
 approve,loseNext(){lose=true},walletCall
 };
 client=createComputeExecutionClient420({config,authority,projection,transport,graph});
 transport.recreate=()=>createComputeExecutionClient420({config,authority:createComputeAuthority420(config,{url:RPC,genesisHash:genesis.hash,registryCodeHash:deployments.ProtocolRegistry.codeHash}),projection,transport,graph});
});
async function intent(n){
 const candidates=await client.discoverMusicGenerationCandidates();assert.equal(candidates.length,1);const c=candidates[0];
 const request=buildGenerationRequest420({clientRequestId:"hz-native-"+n,prompt:"isolated music qualification",durationSec:15,mode:"INSTRUMENTAL"});
 const key="hz-native-qualification-"+n,expected={aiRequestId:nativeAIRequest420(config,graph,actor,key),actor,computeGraphHash:graph,candidate:c,requestDigest:digest420(request),mode:request.mode,maximumPrice:price.toString(),deadline:(await now())+3600,idempotencyKey:key};
 const plan=await client.prepareSubmission(expected);
 return {expected,plan,request,authorizationRef:await transport.approve(plan),idempotencyKey:key};
}
const providerIdentity={providerId:"420ai-compute-market",providerRevision:"hz-gca-3-v1:"+graph};
const providerKeys=generateKeyPairSync("ed25519");
const hashBytes=bytes=>createHash("sha256").update(bytes).digest("hex");
function renderWav(seconds){
 const count=seconds*8000,buf=Buffer.alloc(44+count*2);
 buf.write("RIFF");buf.writeUInt32LE(buf.length-8,4);buf.write("WAVEfmt ",8);buf.writeUInt32LE(16,16);
 buf.writeUInt16LE(1,20);buf.writeUInt16LE(1,22);buf.writeUInt32LE(8000,24);buf.writeUInt32LE(16000,28);
 buf.writeUInt16LE(2,32);buf.writeUInt16LE(16,34);buf.write("data",36);buf.writeUInt32LE(count*2,40);
 for(let i=0;i<count;i++)buf.writeInt16LE(Math.round(4500*Math.sin(2*Math.PI*(220+110*Math.floor(i/4000)%4)*i/8000)),44+2*i);
 return buf;
}
await phase("independent audio artifact verification and canonical paid settlement",async()=>{
 const initial=await rpc.getBalance(actor),p=await intent("audio");
 const accepted=await client.submitAuthorized({plan:p.plan,authorizationRef:p.authorizationRef,privateRequest:p.request,idempotencyKey:p.idempotencyKey});
 const jobId=accepted.computeJobId,aiId=p.expected.aiRequestId;
 assert.equal(accepted.status,"ACCEPTED");assert.equal(await rpc.getBalance(await A(vault)),price);
 assert.equal(p.expected.candidate.verificationProfileId,await verification.AUDIO_PROFILE_ID());
 await grantJob(op,jobId,await auth.ACTION_EXECUTE_ATTEMPT());await grantJob(op,jobId,await auth.ACTION_SUBMIT_RECEIPT());
 await tx(workers,operator,"acceptAssignment",[jobId,resourceId,(await jobs.job(jobId)).revision]);
 await tx(ai,admin,"syncExecution",[aiId]);await finalize();
 let signedEvidence=null;
 const providerClient={
  environment:async()=>client.environment(),
  async job(id_){
   const j=await jobs.job(id_),a=await workers.getAssignment(j.assignmentRef);
   return {jobId:id_,aiRequestId:aiId,computeRequestId:j.requestId,assignmentRef:j.assignmentRef,inputCommitment:j.inputCommitment.slice(2),
    manifestHash:j.manifestHash,providerId,resourceId,modelVersionId:p.expected.candidate.nativeModelVersionId,workloadClass:"MUSIC_GENERATION",
    privacyPolicyId:p.expected.candidate.privacyPolicyId,verificationProfileId:p.expected.candidate.verificationProfileId,deadlineMs:Number(j.deadline)*1000,
    status:["NONE","CREATED","FUNDED","MATCHED","ACCEPTED","RUNNING","RESULT_COMMITTED","VERIFIED","SETTLED","CANCELLED","EXPIRED","FAILED","DISPUTED","REFUNDED"][Number(j.status)],
    resultCommitment:a.outputHash===ZeroHash?null:a.outputHash};
  },
  async submitReceipt({signedManifest,signedReceipt,receiptId,idempotencyKey}){
   assert.ok(verifySignedObject420(signedManifest,providerKeys.publicKey));assert.ok(verifySignedObject420(signedReceipt,providerKeys.publicKey));
   assert.equal(receiptId,idempotencyKey);assert.equal(signedReceipt.payload.jobId,jobId);assert.equal(signedReceipt.payload.assignmentRef,(await jobs.job(jobId)).assignmentRef);
   assert.equal(signedReceipt.payload.manifestDigest,signedManifest.digest);
   assert.equal(signedReceipt.payload.resultCommitment,"0x"+digest420(outputs.get(jobId)));
   const receiptHash="0x"+digestObject420(signedReceipt),outHash=signedReceipt.payload.resultCommitment;
   const c=event(workers,await tx(workers,operator,"commitResult",[jobId,receiptHash,outHash]),"WorkerResultCommitted")[2];
   assert.notEqual(c,outHash);
   await tx(jobs,operator,"recordResult",[jobId,(await jobs.job(jobId)).revision,c]);await tx(ai,admin,"syncExecution",[aiId]);await finalize();
   signedEvidence={signedManifest,signedReceipt,receiptHash,outHash};return {receiptId,canonicalResult:c};
  }
 };
 const providerRuntime=new ProviderRuntime420({config:{chainId:String(CHAIN),computeGraphHash:graph,providerId,runtimeId:"isolated-music-integrity-renderer",resourceIds:[resourceId]},
  canonicalClient:providerClient,signingKey:providerKeys.privateKey,stateStore:new FileRuntimeStateStore420("/tmp/hz-r09-audio-provider-state.json"),
  privatePayloads:{get:async()=>Buffer.from(JSON.stringify(p.request))},commitmentVerifier:async(bytes,c)=>digest420(JSON.parse(bytes.toString()))===c,
  executor:{async execute({payload}){const req=JSON.parse(payload.toString()),wav=renderWav(req.durationSec),storageRef="local://"+jobId+"/MIX";
   artifacts.set(storageRef,wav);
   const out=validateOutputManifest420({...providerIdentity,modelId:p.expected.candidate.modelId,modelVersion:p.expected.candidate.modelVersion,providerJobRef:jobId,artifacts:[{kind:"MIX",storageRef,integrity:"sha256:"+hashBytes(wav),label:"mix"}]});
   outputs.set(jobId,out);return {resultCommitment:"0x"+digest420(out)};
  }}});
 assert.equal((await providerRuntime.process(jobId,"private-music-input")).status,"submitted");
 assert.equal((await client.job(p.expected)).status,"RESULT_COMMITTED");
 // Separate verifier independently retrieves and validates the privately held output.
 assert.ok(signedEvidence);assert.ok(verifySignedObject420(signedEvidence.signedManifest,providerKeys.publicKey));
 assert.ok(verifySignedObject420(signedEvidence.signedReceipt,providerKeys.publicKey));
 const out=validateOutputManifest420(await transport.loadResultManifest({computeJobId:jobId}),{...providerIdentity,modelId:p.expected.candidate.modelId,modelVersion:p.expected.candidate.modelVersion,providerJobRef:jobId});
 const item=out.artifacts[0],bytes=await transport.loadResultArtifact({storageRef:item.storageRef});
 assert.equal("sha256:"+hashBytes(bytes),item.integrity);assert.equal(bytes.toString("ascii",0,4),"RIFF");
 assert.equal(bytes.toString("ascii",8,12),"WAVE");assert.equal(bytes.readUInt32LE(4),bytes.length-8);assert.equal(bytes.readUInt32LE(40),bytes.length-44);
 assert.equal(bytes.readUInt16LE(20),1);assert.equal(bytes.readUInt16LE(22),1);assert.equal(bytes.readUInt32LE(24),8000);
 assert.equal(bytes.readUInt16LE(34),16);assert.equal(bytes.readUInt32LE(40),p.request.durationSec*8000*2);assert.ok(bytes.subarray(44).some(x=>x!==0));
 assert.equal("0x"+digest420(out),signedEvidence.outHash);
 const j=await jobs.job(jobId),a=await workers.getAssignment(j.assignmentRef);
 assert.equal(a.outputHash,signedEvidence.outHash);assert.equal(a.receiptHash,signedEvidence.receiptHash);
 assert.equal(a.resultCommitment,j.resultCommitment);
 const report={schema:"HZ_AUDIO_INTEGRITY_REVIEW_V1",jobId,assignmentRef:j.assignmentRef,manifestHash:a.outputHash,receiptHash:a.receiptHash,artifactIntegrity:item.integrity,bytes:bytes.length,durationSec:p.request.durationSec,approved:true,scope:"artifact integrity; not proof of model inference"};
 const reportHash="0x"+digest420(report);
 const validUntil=(await now())+86400;
 for(const [party,role] of [[actor,"payer-owner"],[op,"worker-operator"],[verifier,"independent-verifier"]]){
   await tx(policy,attestor,"attest",[party,id("controller:"+role),id("independent reviewed "+role),validUntil]);
 }
 const profile=await verification.AUDIO_PROFILE_ID();
 await tx(policy,selector,"appoint",[jobId,verifier,profile,actor,actor,op,id("independent-review-appointment"),validUntil]);
 await grantJob(verifier,jobId,await auth.ACTION_VERIFY_RESULT());
 const v={jobId,requestId:j.requestId,manifestHash:j.manifestHash,matchId:j.matchId,assignmentRef:j.assignmentRef,resultCommitment:j.resultCommitment,verifier,profileId:profile,approved:true,expectedRevision:j.revision,expiry:(await now())+600,nonce:1};
 const sig=verifierKey.signingKey.sign(await verification.verdictDigest(v)).serialized,
 reviewSig=verifierKey.signingKey.sign(await verification.reviewDigest(v,a.receiptHash,a.outputHash,reportHash)).serialized;
 // Neither signature-only, a changed report, nor a changed manifest may advance a job.
 await assert.rejects(verification.submitVerdict.staticCall(v,sig));
 await assert.rejects(verification.submitAudioVerdict.staticCall(v,sig,a.receiptHash,a.outputHash,id("altered report"),reviewSig));
 await assert.rejects(verification.submitAudioVerdict.staticCall(v,sig,a.receiptHash,id("altered manifest"),reportHash,reviewSig));
 assert.equal(Number((await jobs.job(jobId)).status),6);
 await tx(verification,admin,"submitAudioVerdict",[v,sig,a.receiptHash,a.outputHash,reportHash,reviewSig]);
 await grantJob(gov,jobId,await auth.ACTION_SETTLE(),price);
 await tx(entitlements,admin,"finalizeVerifiedEarning",[jobId,(await jobs.job(jobId)).revision]);await tx(ai,admin,"syncVerifiedEntitlement",[aiId]);await finalize();
 let observed=await client.job(p.expected);assert.equal(observed.status,"VERIFIED");
 assert.equal(observed.resultCommitment,j.resultCommitment);assert.equal(observed.outputManifestCommitment,a.outputHash);assert.equal(observed.providerReceiptHash,a.receiptHash);
 assert.deepEqual(await client.result(p.expected,observed,providerIdentity),out);
 for(const fault of ["manifest","artifact"]){tamper=fault;await assert.rejects(client.result(p.expected,observed,providerIdentity));tamper=null}
 await tx(entitlements,admin,"createProviderClaim",[jobId,(await jobs.job(jobId)).revision]);
 const claim=await entitlements.providerClaim(jobId),revision=(await jobs.job(jobId)).revision;
 await assert.rejects(entitlements.connect(beneficiary).claimProvider.staticCall(jobId,revision));
 await rpc.send("evm_setNextBlockTimestamp",[Number(claim.createdAt+await matches.CHALLENGE_WINDOW()+1n)]);await rpc.send("evm_mine",[]);
 assert.ok(await disputes.providerReleaseAllowed(jobId));
 const benBefore=await rpc.getBalance(ben);
 const paid=await tx(entitlements,beneficiary,"claimProvider",[jobId,revision]);
 const benAfter=await rpc.getBalance(ben);assert.equal(benAfter+paid.gasUsed*paid.gasPrice-benBefore,price);
 await tx(ai,admin,"observeSettlement",[aiId]);await finalize();
 observed=await client.job(p.expected);assert.equal(observed.status,"SETTLED");assert.equal(observed.earnedAmount,price.toString());assert.ok(financialClosed420(observed));
 assert.deepEqual(await client.result(p.expected,observed,providerIdentity),out);
 assert.equal(await rpc.getBalance(actor),initial-price);assert.equal(await rpc.getBalance(await A(vault)),0n);
 const acct=await accounting.getAccounting(VAULT,ZeroAddress);assert.equal(acct.recordedBalance,0n);assert.equal(acct.reserved,0n);assert.equal(acct.claimable,0n);
 await assert.rejects(entitlements.connect(beneficiary).claimProvider.staticCall(jobId,revision));
 records.push({audioIntegrityReview:report,reportHash,finalizedSettlement:observed,negativeChecks:["signature-only","substituted report","substituted manifest","substituted artifact","premature payout","duplicate payout"]});
});
records.push({scope:"Disposable audio artifact integrity qualification, not public network approval, model inference correctness or artistic quality. Prior native refund/recovery and integer reference retained."});
await save();await rpc.destroy();
