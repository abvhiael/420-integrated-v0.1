// HZ-R09 isolated native qualification ONLY. No production keys, network, or operator authority.
import assert from "node:assert/strict";
import {readFile,writeFile,mkdir} from "node:fs/promises";
import {resolve} from "node:path";
import {Contract,ContractFactory,JsonRpcProvider,Wallet,NonceManager,ZeroAddress,ZeroHash,id,keccak256,getBytes,verifyMessage} from "ethers";
import {createComputeAuthority420,nativeAIRequest420} from "../../hz/service/src/compute-authority.mjs";
import {createComputeExecutionClient420,financialClosed420} from "../../hz/service/src/compute-execution.mjs";
import {dependencyIds} from "../../hz/service/src/config.mjs";
import {digest420,buildGenerationRequest420} from "../../hz/generate/src/schema.js";
import {sendSmartAccountExecution} from "../../wallet/web/core/execution.js";
import {waitForWalletReceipt420} from "../../wallet/web/core/transaction-lifecycle.js";

const CHAIN=31337, RPC="http://127.0.0.1:8545";
assert.equal(process.env.HZ_NATIVE_QUALIFICATION,"isolated-anvil-only");
const rpc=new JsonRpcProvider(RPC,CHAIN,{staticNetwork:true,cacheTimeout:-1});
assert.equal(BigInt(await rpc.send("eth_chainId",[])),BigInt(CHAIN));
assert.match(await rpc.send("web3_clientVersion",[]),/anvil/i);
const E=resolve("hz-r09-native-evidence");await mkdir(E,{recursive:true});
const records=[], deployments={};
const jstr=x=>JSON.stringify(x,(_,v)=>typeof v==="bigint"?v.toString():v,2);
async function save(){await writeFile(resolve(E,"native-transcript.json"),jstr({chainId:CHAIN,rpc:"loopback-only",deployments,records})+"\n")}
const A=async c=>(await c.getAddress()).toLowerCase();
const meta=id("HZ-R09 disposable qualification metadata");
const admin=await rpc.getSigner(0),operator=await rpc.getSigner(1),beneficiary=await rpc.getSigner(2),
 attestor=await rpc.getSigner(3),selector=await rpc.getSigner(4);
const gov=(await admin.getAddress()).toLowerCase(),op=(await operator.getAddress()).toLowerCase(),
 ben=(await beneficiary.getAddress()).toLowerCase();
const ownerKey=Wallet.createRandom().connect(rpc),owner=new NonceManager(ownerKey);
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
 verification=await deploy("ComputeJobIntegerProfileVerification420",[await A(matches),await A(auth),await A(policy)]);
 disputes=await deploy("ComputeDisputeResolution420",[await A(matches),await A(auth),await A(policy)]);
 entitlements=await deploy("ComputeVerifiedEntitlement420",[await A(matches),await A(auth),await A(verification),await A(disputes)]);
 jobs=await deploy("ComputeJobRegistry420",[await A(requests),await A(funding),await A(matches),await A(workers),await A(verification),await A(entitlements)]);
 for(const c of [funding,matches,workers,verification,entitlements])await tx(c,admin,"bindJobs",[await A(jobs)]);
 await tx(verification,admin,"setApprovedProfile",[await verification.PROFILE_ID(),true]);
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
 const privacy=id("hz-native-test-privacy"),profile=id("hz-native-audio-profile-not-qualified"),requirement=id("hz-native-requirement"),schema=id("hz-native-output-schema");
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
 loadResultManifest:async()=>{throw Error("no qualified audio verification profile")},loadResultArtifact:async()=>{throw Error("no qualified audio verification profile")},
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
async function cancelRefund(expected,o){
 const cancel=await client.prepareCancellation(expected,o);const cancelled=await client.cancelAuthorized({plan:cancel,authorizationRef:await transport.approve(cancel),idempotencyKey:"cancel:"+expected.idempotencyKey});assert.equal(cancelled.status,"CANCELLED");
 assert.equal(await rpc.getBalance(await A(vault)),price);
 await tx(entitlements,admin,"createTerminalRefundClaim",[o.computeJobId]);
 const job=await jobs.job(o.computeJobId);await transport.walletCall(entitlements,"claimPayerRefund",[o.computeJobId,job.revision]);await transport.walletCall(ai,"observeRefund",[expected.aiRequestId]);await finalize();
 const refunded=await client.job(expected);assert.equal(refunded.status,"REFUNDED");assert.equal(refunded.refundAmount,price.toString());assert.ok(financialClosed420(refunded));
 assert.equal(await rpc.getBalance(await A(vault)),0n);
 const a=await accounting.getAccounting(VAULT,ZeroAddress);assert.equal(a.recordedBalance,0n);assert.equal(a.reserved,0n);assert.equal(a.claimable,0n);
 records.push({canonicalRefund:refunded,smartAccountBalance:String(await rpc.getBalance(actor))});
}
await phase("native Wallet consent, finalized funding, cancellation and original payer refund",async()=>{
 const initial=await rpc.getBalance(actor),p=await intent("one");const o=await client.submitAuthorized({plan:p.plan,authorizationRef:p.authorizationRef,privateRequest:p.request,idempotencyKey:p.idempotencyKey});
 assert.equal(o.status,"ACCEPTED");assert.equal(o.fundedAmount,price.toString());assert.equal(await rpc.getBalance(actor),initial-price);assert.equal(await rpc.getBalance(await A(vault)),price);
 records.push({canonicalAccepted:o});await cancelRefund(p.expected,o);assert.equal(await rpc.getBalance(actor),initial);
});
await phase("interrupted native submission reconciles independently without duplicate funding",async()=>{
 const initial=await rpc.getBalance(actor),p=await intent("two");transport.loseNext();
 await assert.rejects(client.submitAuthorized({plan:p.plan,authorizationRef:p.authorizationRef,privateRequest:p.request,idempotencyKey:p.idempotencyKey}),/lost response/);
 const before=await jobs.nextJobNonce(),restarted=transport.recreate(),o=await restarted.job(p.expected);
 assert.equal(o.status,"ACCEPTED");assert.equal(await jobs.nextJobNonce(),before);assert.equal(await rpc.getBalance(await A(vault)),price);assert.equal(await rpc.getBalance(actor),initial-price);
 await assert.rejects(client.submitAuthorized({plan:p.plan,authorizationRef:p.authorizationRef,privateRequest:p.request,idempotencyKey:p.idempotencyKey}),/missing one-time/);
 assert.equal(await jobs.nextJobNonce(),before);assert.equal(await rpc.getBalance(await A(vault)),price);
 records.push({recoveredCanonicalAccepted:o});await cancelRefund(p.expected,o);assert.equal(await rpc.getBalance(actor),initial);
});
records.push({unqualified:"Positive AUDIO verification/settlement and native result-envelope mapping remain open; integer verifier is not a music verifier. PostgreSQL restart is retained from prior local run, not claimed against this chain."});
await save();await rpc.destroy();
