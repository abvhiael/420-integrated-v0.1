import test from "node:test";
import assert from "node:assert/strict";
import {createHash} from "node:crypto";
import {dependencyIds} from "../src/config.mjs";
import {keccak256,canonicalRegistryAnchor,registryOptions} from "../src/registry.mjs";
import {createResourceReader420,createComputeReader420,createCanonicalReaders420,createCanonicalReadAdapters420,walletMessage420} from "../src/canonical-readers.mjs";
import {bindCanonicalPlayback420} from "../src/playback-adapter.mjs";
const hex=(n,c)=>"0x"+c.repeat(n),word=n=>BigInt(n).toString(16).padStart(64,"0"),addr=a=>a.slice(2).padStart(64,"0"),hash=s=>keccak256(Buffer.from(s)),selector=s=>hash(s).slice(0,10);
const response=(v,status=200)=>new Response(JSON.stringify(v),{status,headers:{"Content-Type":"application/json"}});
test("existing Resource Protocol HTTP retrieval enforces privacy headers and complete SHA-256 integrity",async()=>{
 const audio=Buffer.from("RIFF verified source"),root=createHash("sha256").update(audio).digest("hex");let requests=0,bad=false;
 const object={object_id:"object",manifest_id:"manifest",commitment_id:"commitment",shard_index:0,shard_root:root,size_bytes:audio.length};
 const client=createResourceReader420("https://storage.example.test",{fetcher:async(url,init)=>{
  requests++;const u=new URL(url);assert.equal(u.pathname,"/v1/resources/retrieve");assert.equal(u.searchParams.get("shard_root"),root);assert.equal(init.redirect,"error");assert.equal(init.headers["X-420-Access-Mode"],"private");assert.equal(init.headers["X-420-Subject"],"alice");assert.equal(init.headers["X-420-Capability"],"grant");return new Response(bad?Buffer.alloc(audio.length):audio);
 }});
 const req={object,access:{mode:"private",subject:"alice",session_id:"session",capability:"grant"}};
 assert.deepEqual(await client.retrieve(req),audio);bad=true;await assert.rejects(client.retrieve(req),/INTEGRITY_MISMATCH/);
 await assert.rejects(client.retrieve({...req,access:{mode:"private"}}),/FORBIDDEN/);assert.equal(requests,2);
 assert.throws(()=>createResourceReader420("http://storage.example.test"),/INVALID_CONFIG/);
});
test("Compute exact v1 projection and Wallet handoff never become canonical execution",async()=>{
 const job=hex(64,"1");let wrong=false;
 const client=createComputeReader420("https://compute.example.test",420,{fetcher:async(url,init)=>{
  const u=new URL(url);if(init.method==="GET"){assert.equal(u.pathname,"/v1/compute/jobs/"+job);return response({apiVersion:"v1",data:{schemaVersion:"420-compute-api-v1",chainId:"420",jobId:job,finality:"finalized",authoritative:wrong,status:"RUNNING"}})}
  assert.equal(u.pathname,"/v1/compute/jobs");const b=JSON.parse(init.body);return response({apiVersion:"v1",data:{schemaVersion:"420-compute-api-v1",apiVersion:"v1",status:"READY_FOR_WALLET_AUTHORIZATION",chainId:"420",operationId:b.operationId,requestId:b.requestId,canonicalState:wrong,secretMaterialManaged:false,intent:{kind:"wallet-handoff"}}},202);
 }});
 assert.equal((await client.job(job)).authoritative,false);
 const req={chainId:"420",operationId:"prepare",requestId:job,request:{workload:"music"}};
 assert.equal((await client.prepareSubmission(req)).canonicalState,false);
 wrong=true;await assert.rejects(client.job(job),/DEPENDENCY_MISMATCH/);await assert.rejects(client.prepareSubmission(req),/DEPENDENCY_MISMATCH/);
});
test("finalized Wallet owner proof and Identity predicate are bound to actual Registry ABI and narrow authority",async()=>{
 const registry=canonicalRegistryAnchor.address,commitment=hex(64,"e"),genesis=hex(64,"a"),checkpoint=hex(64,"b"),code="0x6001",codeHash=hash(Buffer.from(code.slice(2),"hex")),account=hex(40,"4"),factory=hex(40,"5"),identity=hex(40,"6"),profile=hex(64,"7"),credential=hex(64,"8"),ctype=hex(64,"9"),clock=()=>100000;
 const cfg={production:true,chainId:420,networkId:"qualification",serviceId:hex(64,"d"),registry,commitment,dependencies:Object.fromEntries(Object.entries(dependencyIds).map(([role,id])=>[role,{id,ref:role==="protocolRegistry"?registry:role==="smartAccounts"?factory:role==="identity"?identity:hex(40,"1"),version:1,commitment}]))};
 const env={HZ_RPC_URL:"https://rpc.example.test",HZ_GENESIS_HASH:genesis,HZ_REGISTRY_CODE_HASH:canonicalRegistryAnchor.codeHash,HZ_SERVICE_REF:hex(40,"2"),HZ_SERVICE_DESCRIPTOR_HASH:hex(64,"3"),HZ_RESOURCE_API_ORIGIN:"https://storage.example.test",HZ_COMPUTE_API_ORIGIN:"https://compute.example.test"};
 const proof={account,initialOwner:hex(40,"c"),recoveryAuthority:hex(40,"d"),salt:hex(64,"1"),epoch:1,expiresAt:120000,signature:hex(130,"a")},material="f".repeat(64);
 let epoch=1,valid=true,signature=true,latestEpoch=1,latestValid=true,latestActive=true,latestTime="0x64";const latestCheckpoint=hex(64,"c");
 // Registry code commitment remains pinned to the repository anchor in production.
 // Qualification RPC substitutes the same bytecode commitment only in this fixture.
 const fetcher=async(url,init)=>{
  const q=JSON.parse(init.body),p=q.params;let result;
  if(q.method==="eth_chainId")result="0x1a4";
  else if(q.method==="eth_getBlockByNumber")result=p[0]==="0x0"?{number:"0x0",hash:genesis}:p[0]==="latest"?{number:"0x2",hash:latestCheckpoint,timestamp:latestTime}:{number:"0x1",hash:checkpoint,timestamp:"0x64"};
  else if(q.method==="eth_getBlockByHash")result={number:"0x1",hash:checkpoint,timestamp:"0x64"};
  else if(q.method==="eth_getCode"){assert.ok([checkpoint,latestCheckpoint].includes(p[1].blockHash));assert.equal(p[1].requireCanonical,true);result=code}
  else if(q.method==="eth_call"){
   assert.ok([checkpoint,latestCheckpoint].includes(p[1].blockHash));assert.equal(p[1].requireCanonical,true);const {to,data}=p[0],sig=data.slice(0,10),args=data.slice(10);
   if(to===registry){
    const d=Object.values(cfg.dependencies).find(x=>hash(x.id).slice(2)===args.slice(0,64));assert.ok(d);
    if(sig===selector("getService(bytes32)"))result="0x"+addr(d.ref)+codeHash.slice(2)+word(0)+word(1)+word(1)+word(p[1].blockHash===latestCheckpoint&&!latestActive?0:1);
    else if(sig===selector("getRegistrationProfile(bytes32,uint32)"))result="0x"+word(3)+word(1)+word(0)+commitment.slice(2);
    else if(sig===selector("isGenesisCanonicalServiceId(bytes32)"))result="0x"+word(1);
   }else if(to===factory){assert.equal(sig,selector("getAddress(address,address,bytes32)"));result="0x"+addr(account)}
   else if(to===account&&sig===selector("authorizationEpoch()"))result="0x"+word(p[1].blockHash===latestCheckpoint?latestEpoch:epoch);
   else if(to===account&&sig===selector("isValidSignature(bytes32,bytes)")){assert.equal(args.slice(0,64),walletMessage420(cfg,proof,material).slice(2));result="0x"+(signature?"1626ba7e":"ffffffff")+"0".repeat(56)}
   else if(to===identity&&sig===selector("profiles(bytes32)"))result="0x"+addr(account)+word(0)+word(1)+word(0)+word(1)+word(1)+word(1);
   else if(to===identity&&sig===selector("credentials(bytes32)"))result="0x"+word(1)+profile.slice(2)+ctype.slice(2)+word(1)+word(1)+word(2)+word(0)+word(0);
   else if(to===identity&&[selector("credentialValid(bytes32)"),selector("credentialMeetsTrust(bytes32,uint8)")].includes(sig))result="0x"+word(valid&&(p[1].blockHash!==latestCheckpoint||latestValid)?1:0);
  }
  return response({jsonrpc:"2.0",id:q.id,result});
 };
 const strict=createCanonicalReaders420(cfg,env,{fetcher,clock});
 await assert.rejects(strict.wallet.verifyOwnerAuthorization(proof,material),/REGISTRY_AUTHORITY_UNVERIFIED/);
 const readers=createCanonicalReadAdapters420(cfg,{...registryOptions(cfg,env),registryCodeHash:codeHash},{storage:env.HZ_RESOURCE_API_ORIGIN,compute:env.HZ_COMPUTE_API_ORIGIN},{fetcher,clock});
 const authorized=await readers.wallet.verifyOwnerAuthorization(proof,material);
 assert.equal(authorized.actorRef,account);assert.equal(authorized.materialDigest,material);assert.equal(authorized.audience,cfg.serviceId);
 epoch=2;assert.equal(await readers.wallet.verifyOwnerAuthorization(proof,material),null);epoch=1;
 latestEpoch=2;assert.equal(await readers.wallet.verifyOwnerAuthorization(proof,material),null);latestEpoch=1;
 latestActive=false;await assert.rejects(readers.wallet.verifyOwnerAuthorization(proof,material),/DEPENDENCY_MISMATCH/);latestActive=true;
 latestTime="0x1000";await assert.rejects(readers.wallet.verifyOwnerAuthorization(proof,material),/STALE_AUTHORITY/);latestTime="0x64";
 signature=false;assert.equal(await readers.wallet.verifyOwnerAuthorization(proof,material),null);signature=true;
 assert.equal(await readers.wallet.verifyOwnerAuthorization({...proof,expiresAt:clock()},material),null);
 assert.notEqual(walletMessage420(cfg,proof,material),walletMessage420({...cfg,networkId:"other"},proof,material));
 const predicate={account,profileId:profile,credentialId:credential,credentialType:ctype,minimumTrust:2};
 const decision=await readers.identity.credentialPredicate(predicate);assert.equal(decision.predicateSatisfied,true);assert.equal(decision.nullifier,undefined);
 latestValid=false;assert.equal((await readers.identity.credentialPredicate(predicate)).predicateSatisfied,false);latestValid=true;
 valid=false;assert.equal((await readers.identity.credentialPredicate(predicate)).predicateSatisfied,false);
});
test("canonical playback resolver requires entitlement and the exact storage locator",async()=>{
 const audio=Buffer.from("RIFF"),sha=createHash("sha256").update(audio).digest("hex"),locator=hex(64,"3");
 let entitled=true;const playback={authenticate:async()=>null,resolvePublished:async()=>({entitled,state:"ACTIVE",revision:"1",durationMs:30000,sha256:sha,locatorHash:locator,sourceRef:locator}),resolveStorageObject:async ref=>({locatorHash:ref,object:{},access:{mode:"public"}}),attestorRef:hex(40,"1"),submitAttestation:async intent=>{assert.equal(intent.operation,"open");return hex(64,"2")}};
 const b=bindCanonicalPlayback420({production:true},{playback},{storage:{retrieve:async()=>audio}},{publishedPlayback:async()=>({state:"ACTIVE",revision:"1",durationMs:30000,masterContentHash:"0x"+sha,locatorHash:locator}),preparePlaybackAttestation:async request=>request,confirmPlaybackAttestation:async(intent,hash)=>({intent,hash})});
 assert.equal((await b.playback.resolvePublished({release:"1",recording:"2",listener:"alice"})).sourceRef,locator);
 assert.deepEqual(await b.playback.loadSource(locator,100),audio);
 assert.equal((await b.playback.openAttestation({id:"3".repeat(64),listener:"4".repeat(64),release:"1",recording:"2"})).hash,hex(64,"2"));
 entitled=false;await assert.rejects(b.playback.resolvePublished({release:"1",recording:"2"}),/PLAYBACK_AUTHORITY_UNVERIFIED/);
});
