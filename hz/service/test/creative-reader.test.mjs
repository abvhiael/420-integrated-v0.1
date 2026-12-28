import test from "node:test";
import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import {createServer} from "node:http";
import {dependencyIds} from "../src/config.mjs";
import {keccak256,canonicalRegistryAnchor} from "../src/registry.mjs";
import {readCreativeConfig,createCreativeReader420} from "../src/creative-reader.mjs";
const plan=JSON.parse(await readFile(new URL("../../../contracts/config/creative-deployment-v1.json",import.meta.url),"utf8"));
const hex=(n,c)=>"0x"+c.repeat(n),word=n=>BigInt(n).toString(16).padStart(64,"0"),addr=a=>a.slice(2).padStart(64,"0"),hash=s=>keccak256(Buffer.from(s)),selector=s=>hash(s).slice(0,10);
const code="0x6001600055",codeHash=keccak256(Buffer.from(code.slice(2),"hex")),genesis=hex(64,"a");
const config={production:true,chainId:420,networkId:"qualification",serviceId:hex(64,"d"),registry:canonicalRegistryAnchor.address,commitment:hex(64,"e"),dependencies:Object.fromEntries(Object.entries(dependencyIds).map(([role,id])=>[role,{id,ref:role==="protocolRegistry"?canonicalRegistryAnchor.address:hex(40,"1"),version:1,commitment:hex(64,"f")}]))};
const creative={serviceId:hex(64,"b"),descriptorHash:hex(64,"7"),interfaceCommitment:hex(64,"8"),manifestHash:hex(64,"9"),releaseVersion:1,modules:Object.fromEntries(plan.modules.map((m,i)=>[m.field,{address:"0x"+(i+200).toString(16).padStart(40,"0"),version:m.version,codeHash}]))};
const env={HZ_RPC_URL:"https://rpc.example.test",HZ_GENESIS_HASH:genesis,HZ_REGISTRY_CODE_HASH:canonicalRegistryAnchor.codeHash,HZ_SERVICE_REF:hex(40,"2"),HZ_SERVICE_DESCRIPTOR_HASH:hex(64,"3"),HZ_CREATIVE_BINDINGS_JSON:JSON.stringify(creative)};
test("reject unbound or incomplete Creative deployment configuration",()=>{
 assert.equal(Object.keys(readCreativeConfig(config,env).modules).length,20);
 for(const bad of [{...creative,serviceId:config.serviceId},{...creative,manifestHash:null},{...creative,modules:{}},{...creative,modules:{...creative.modules,profiles:{...creative.modules.profiles,address:creative.modules.protocol.address}}}])assert.throws(()=>readCreativeConfig(config,{...env,HZ_CREATIVE_BINDINGS_JSON:JSON.stringify(bad)}),/CREATIVE_AUTHORITY_UNVERIFIED/);
});
test("finalized Registry extension and all active module commitments, scoped direct authorization reads",async()=>{
 const opts=readCreativeConfig(config,env),modules=Object.values(opts.modules),byKey=new Map(modules.map(m=>[m.key.slice(2),m]));
 const state={session:"none",attestorAllowed:true,wrongReceipt:false,wrongInput:false,wrongBlock:false,playbackState:1,height:1,descriptor:opts.descriptorHash,manifest:opts.manifestHash,wrongModule:false,wrongCode:false,consent:true,creator:true,distribution:true,chain:"0x1a4"};
 const checkpoint=()=> "0x"+(state.height+16).toString(16).padStart(64,"0");
 const attestor=hex(40,"a"),sessionId=hex(64,"a"),listener=hex(64,"b"),txHash=hex(64,"c");let intent;
 const resolutionRaw=()=> "0x"+word(18)+word(2)+word(3)+"4".repeat(64)+"5".repeat(64)+"6".repeat(64)+"7".repeat(64)+"8".repeat(64)+word(30000)+word(state.playbackState);
 const calls=[];const server=createServer(async(req,res)=>{
  const chunks=[];for await(const c of req)chunks.push(c);const q=JSON.parse(Buffer.concat(chunks));calls.push(q);
  let result;
  const pinned={blockHash:checkpoint(),requireCanonical:true};
  if(q.method==="eth_chainId")result=state.chain;
  else if(q.method==="eth_getBlockByNumber")result=q.params[0]==="0x0"?{number:"0x0",hash:genesis}:{number:"0x"+state.height.toString(16),hash:q.params[0]==="finalized"||!state.wrongBlock?checkpoint():hex(64,"1")};
  else if(q.method==="eth_getBlockByHash")result={hash:checkpoint(),number:"0x"+state.height.toString(16)};
  else if(q.method==="eth_getTransactionReceipt")result={status:state.wrongReceipt?"0x0":"0x1",transactionHash:txHash,from:attestor,to:opts.modules.playback.address,blockHash:checkpoint(),blockNumber:"0x"+state.height.toString(16)};
  else if(q.method==="eth_getTransactionByHash")result={hash:txHash,from:attestor,to:opts.modules.playback.address,input:state.wrongInput?"0x1234":intent.calldata,value:"0x0",blockHash:checkpoint(),blockNumber:"0x"+state.height.toString(16)};
  else if(q.method==="eth_getCode"){assert.deepEqual(q.params[1],pinned);result=state.wrongCode&&q.params[0]===opts.modules.recordings.address?"0x6000":code}
  else if(q.method==="eth_call"){
   assert.deepEqual(q.params[1],pinned);
   const {to,data}=q.params[0],sig=data.slice(0,10),args=data.slice(10);
   if(to===config.registry){
    if(sig===selector("getService(bytes32)"))result="0x"+addr(opts.modules.protocol.address)+codeHash.slice(2)+word(0)+word(1)+word(1)+word(1);
    else if(sig===selector("getRegistrationProfile(bytes32,uint32)"))result="0x"+word(3)+state.manifest.slice(2)+word(0)+opts.interfaceCommitment.slice(2);
    else if(sig===selector("approvedServiceIds(bytes32)"))result="0x"+word(1);
    else if(sig===selector("isGenesisCanonicalServiceId(bytes32)"))result="0x"+word(0);
    else if(sig===selector("serviceDescriptorHash(bytes32)"))result=state.descriptor;
   }else if(to===opts.modules.protocol.address){
    const m=byKey.get(args.slice(0,64));assert.ok(m);assert.equal(args.slice(64,128),word(m.version));
    if(sig===selector("resolveActiveModule(bytes32,uint32,bytes32)")){assert.equal(args.slice(128),opts.manifestHash.slice(2));result="0x"+addr(state.wrongModule&&m===opts.modules.recordings?opts.modules.works.address:m.address)}
    else if(sig===selector("moduleRuntimeCodeHash(bytes32,uint32)"))result=m.codeHash;
   }else if(to===opts.modules.profiles.address){
    if(sig===selector("isActive(uint256)"))result="0x"+word(1);
    else if(sig===selector("isAuthorized(uint256,address)"))result="0x"+word(state.creator?1:0);
   }else if(to===opts.modules.authorization.address&&sig===selector("hasScopedConsent(uint256,uint256,uint256,uint8,bytes32)")){assert.equal(args.slice(192,256),word(0));result="0x"+word(state.consent?1:0)}
   else if(to===opts.modules.recordings.address&&sig===selector("canDistribute(uint256,uint256,uint256)"))result="0x"+word(state.distribution?1:0);
   else if(to===opts.modules.resolver.address&&sig===selector("resolvePublished(uint256,uint256)")){assert.equal(args,word(21)+word(18));result=resolutionRaw()}
   else if(to===opts.modules.playback.address){
    if(sig===selector("attestors(address)"))result="0x"+word(state.attestorAllowed?1:0);
    else if(sig===selector("activeListenerSession(bytes32)"))result=state.session==="open"?sessionId:"0x"+word(0);
    else if(sig===selector("sessions(bytes32)"))result=state.session==="none"?"0x"+"0".repeat(640):"0x"+addr(attestor)+listener.slice(2)+word(21)+word(18)+keccak256(Buffer.from(resolutionRaw().slice(2),"hex")).slice(2)+word(1)+word(30000)+word(state.session==="close"?30000:0)+word(state.session==="close"?1:0)+word(state.session==="open"?0:1);
   }
  }
  res.setHeader("Content-Type","application/json");res.end(JSON.stringify({jsonrpc:"2.0",id:q.id,result}));
 });
 await new Promise(r=>server.listen(0,"127.0.0.1",r));
 const reader=createCreativeReader420(config,{...opts,rpc:{...opts.rpc,registryCodeHash:codeHash}},{fetcher:(_url,init)=>fetch("http://127.0.0.1:"+server.address().port,init)});
 const actor={creatorId:"17",account:hex(40,"4")};
 const grant={consentId:"1",subjectCreatorId:"16",granteeCreatorId:"17",account:actor.account,purpose:"REFERENCE_AUDIO",scopeCommitment:hex(64,"5")};
 try{
  assert.equal((await reader.verifyDeployment()).moduleCount,20);
  assert.equal(calls.filter(q=>q.method==="eth_call"&&q.params[0].data.startsWith(selector("resolveActiveModule(bytes32,uint32,bytes32)"))).length,20);
  assert.equal((await reader.creatorAuthorization(actor)).authorized,true);
  assert.equal((await reader.scopedConsent(grant)).authorized,true);
  assert.equal((await reader.recordingDistribution({...actor,recordingId:"18"})).authorized,true);
  const media=await reader.publishedPlayback({releaseId:"21",recordingId:"18"});assert.equal(media.locatorHash,hex(64,"7"));assert.equal(media.state,"ACTIVE");assert.equal(media.revision,"2");assert.equal(media.durationMs,30000);
  state.playbackState=3;await assert.rejects(reader.publishedPlayback({releaseId:"21",recordingId:"18"}),/CREATIVE_AUTHORITY_UNVERIFIED/);state.playbackState=1;
  assert.equal(await reader.verifyPlaybackAttestor(attestor),true);
  const openRequest={operation:"open",id:sessionId,attestor,listener,release:"21",recording:"18"};
  state.attestorAllowed=false;await assert.rejects(reader.preparePlaybackAttestation(openRequest),/AUTHORITY_UNVERIFIED/);state.attestorAllowed=true;
  intent=await reader.preparePlaybackAttestation(openRequest);
  assert.equal(intent.calldata,selector("openSession(bytes32,bytes32,uint256,uint256)")+sessionId.slice(2)+listener.slice(2)+word(21)+word(18));
  state.session="open";
  for(const key of ["wrongReceipt","wrongInput","wrongBlock"]){state[key]=true;await assert.rejects(reader.confirmPlaybackAttestation(intent,txHash),/AUTHORITY_UNVERIFIED/);state[key]=false}
  assert.equal((await reader.confirmPlaybackAttestation(intent,txHash)).finality,"FINALIZED");
  await assert.rejects(reader.preparePlaybackAttestation(openRequest),/AUTHORITY_UNVERIFIED/);
  intent=await reader.preparePlaybackAttestation({operation:"close",id:sessionId,attestor,observedMs:30000});assert.equal(intent.calldata,selector("closeSession(bytes32,uint64)")+sessionId.slice(2)+word(30000));
  state.session="close";assert.equal((await reader.confirmPlaybackAttestation(intent,txHash)).operation,"close");
  state.session="open";intent=await reader.preparePlaybackAttestation({operation:"terminate",id:sessionId,attestor});state.session="terminate";assert.equal((await reader.confirmPlaybackAttestation(intent,txHash)).operation,"terminate");
  state.creator=false;assert.equal((await reader.scopedConsent(grant)).authorized,false);state.creator=true;
  state.consent=false;assert.equal((await reader.scopedConsent(grant)).authorized,false);state.consent=true;
  state.distribution=false;assert.equal((await reader.recordingDistribution({...actor,recordingId:"18"})).authorized,false);
  await assert.rejects(reader.scopedConsent({...grant,purpose:"AI_TRAINING"}),/CREATIVE_AUTHORITY_UNVERIFIED/);
  for(const [key,value] of Object.entries({descriptor:hex(64,"6"),manifest:hex(64,"6"),wrongModule:true,wrongCode:true,chain:"0x1a5"})){
   const prev=state[key];state[key]=value;state.height++;await assert.rejects(reader.verifyDeployment(),/AUTHORITY_UNVERIFIED/,key);state[key]=prev;state.height++;
  }
  assert.equal((await reader.verifyDeployment()).sourceCheckpoint,checkpoint());
 }finally{server.closeAllConnections();await new Promise(r=>server.close(r))}
});
