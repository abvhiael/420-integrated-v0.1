import test from "node:test";
import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import {createHash,createHmac,randomBytes,randomUUID,generateKeyPairSync,sign,verify} from "node:crypto";
import pg from "pg";
import {JsonRpcProvider,ContractFactory,Wallet,NonceManager,keccak256,getBytes,verifyMessage,ZeroHash} from "ethers";
import {createCanonicalChartSource420} from "../src/chart-source.mjs";
import {canonicalChartView420} from "../../generate/src/charts.js";
import {digest420} from "../../generate/src/schema.js";
import {createPostgresDomainRuntime420,migrateRuntime420} from "../src/postgres-runtime.mjs";
import {composeProductionDomains420} from "../src/domains.mjs";
import {createProductionSurfaces420} from "../../generate/src/production-surfaces.js";
import {AwardsDomain420} from "../../generate/src/awards.js";
import {createPlaybackServer420} from "../../playback/src/server.mjs";
import {createAuthorization420,encodeOwnerSession420,sessionDigest420,playbackMaterial420} from "../src/authorization.mjs";
import {walletMessage420} from "../src/canonical-readers.mjs";
const H=x=>"0x"+digest420(x),sha=x=>createHash("sha256").update(x).digest("hex"),hash=x=>sha(JSON.stringify(x)),yes=()=>true,denied=()=>{throw Error("outside HZ-R13 qualification scope")},day=86400000;
const config={production:true,chainId:31337,networkId:"qualification",serviceId:H(randomUUID())};
import {spawn} from "node:child_process";
import {createServer} from "node:http";
import {createIndexerProjectionReader420} from "../src/indexer-projection-reader.mjs";
import {signCrossServiceView420} from "../src/cross-service-runtime.mjs";
test("R15 actual Creative contracts and 420Indexer ingestion with durable cross-service delivery", {timeout:240000},async()=>{
 assert.equal(process.env.HZ_NATIVE_QUALIFICATION,"isolated-anvil-only");
 const provider=new JsonRpcProvider("http://127.0.0.1:8545",31337,{staticNetwork:true,cacheTimeout:-1});assert.equal(Number((await provider.getNetwork()).chainId),31337);
 const admin=await provider.getSigner(0),gov=(await admin.getAddress()).toLowerCase(),artist=Wallet.createRandom().connect(provider),artistSigner=new NonceManager(artist),listener=Wallet.createRandom(),listener2=Wallet.createRandom(),colluder=Wallet.createRandom();
 const addr=w=>w.address.toLowerCase();await provider.send("anvil_setBalance",[artist.address,"0x56bc75e2d63100000"]);
 const send=async tx=>(await tx).wait(),A=async c=>(await c.getAddress()).toLowerCase();
 async function deploy(name,args=[]){const a=JSON.parse(await readFile(new URL("../../../contracts/out/"+name+".sol/"+name+".json",import.meta.url),"utf8")),c=await new ContractFactory(a.abi,a.bytecode.object,admin).deploy(...args);await c.waitForDeployment();return c}
 const profiles=await deploy("CreatorProfileRegistry420",[gov]),works=await deploy("WorkRegistry420",[gov,await A(profiles)]),recordings=await deploy("RecordingRegistry420",[gov,await A(profiles),await A(works)]),rights=await deploy("RightsRegistry420",[gov,await A(profiles),await A(works),await A(recordings)]),authorization=await deploy("AuthorizationRegistry420",[gov,await A(profiles),await A(works),await A(recordings)]),catalog=await deploy("CatalogRegistry420",[await A(profiles),await A(recordings)]),manifests=await deploy("MediaManifestRegistry420",[await A(recordings),await A(profiles)]),sources=await deploy("StorageSourceRegistry420",[await A(recordings),await A(profiles)]),resolver=await deploy("PlaybackResolver420",[await A(manifests),await A(sources),await A(catalog)]),playback=await deploy("PlaybackAccounting420",[gov,await A(recordings),await A(resolver)]);
 await send(works.setRightsRegistry(await A(rights)));await send(recordings.configureDependencies(await A(rights),await A(authorization)));await send(playback.setAttestor(gov,true));
 await send(profiles.connect(artistSigner).createProfile(0,H("artist")));
 const metadata={genre:"rock",mood:"dark",category:"single",disclosure:"HUMAN"},bytes=Buffer.alloc(16044);bytes.write("RIFF",0);bytes.writeUInt32LE(bytes.length-8,4);bytes.write("WAVEfmt ",8);bytes.writeUInt32LE(16,16);bytes.writeUInt16LE(1,20);bytes.writeUInt16LE(1,22);bytes.writeUInt32LE(8000,24);bytes.writeUInt32LE(16000,28);bytes.writeUInt16LE(2,32);bytes.writeUInt16LE(16,34);bytes.write("data",36);bytes.writeUInt32LE(bytes.length-44,40);
 const master="0x"+sha(bytes),loc=H("locator"),duration=1000;
 async function publish(id){
  const w=works.connect(artistSigner),rs=rights.connect(artistSigner),rec=recordings.connect(artistSigner),cat=catalog.connect(artistSigner);
  await send(w.registerWork(1,0,H("composition"+id),H("work"+id),H("provenance"+id),0,0));
  await send(rs.proposeInitialSplit(1,id,[1],[10000]));await send(rs.acceptInitialShare(1,id));await send(rs.finalizeInitialSplit(1,id));await send(w.activateWork(id));
  await send(rec.registerRecording([1,id,0,0,0,master,H(metadata),H("provenance"+id),H("manifest"+id),ZeroHash,0,0,1,0]));
  await send(rs.proposeInitialSplit(2,id,[1],[10000]));await send(rs.acceptInitialShare(2,id));await send(rs.finalizeInitialSplit(2,id));await send(rec.activateRecording(id,0));
  await send(manifests.connect(artistSigner).publishMediaManifest(id,H("manifest"+id),master,H("tech"),loc,H("provenance"+id),duration));
  await send(sources.connect(artistSigner).addSource(id,H("provider"),loc,master,master,0));
  await send(cat.createRelease(1,0,H("release"+id),H("art"+id)));await send(cat.addTrack(id,id));await send(cat.publishRelease(id));
 }
 await publish(1);await publish(2);
 const contracts={profiles,works,recordings,rights,authorization,catalog,manifests,sources,resolver,playback},modules={};
 for(const [k,c] of Object.entries(contracts)){const address=await A(c);modules[k]={address,codeHash:keccak256(await provider.getCode(address))}}
 const rpc=(method,params)=>provider.send(method,params);
 async function finalize(){await rpc("anvil_mine",["0x80","0x1"])}
 await finalize();
 const snapshot=async()=>{const b=await rpc("eth_getBlockByNumber",["finalized",false]),block={blockHash:b.hash,requireCanonical:true};for(const m of Object.values(modules))assert.equal(keccak256(await rpc("eth_getCode",[m.address,block])),m.codeHash);return {block,sourceCheckpoint:b.hash}};
 const key=randomBytes(32),listenerFor=account=>"0x"+createHmac("sha256",key).update(JSON.stringify(["420hz-listener-v1",config.chainId,config.networkId,config.serviceId,account])).digest("hex");
 const keys=generateKeyPairSync("ed25519");let privateTrack=null,invalidPolicy=false;
 const signed=x=>{const b=Buffer.from(JSON.stringify(x)),sig=sign(null,b,keys.privateKey);assert.equal(verify(null,b,keys.publicKey,sig),true);return JSON.parse(b)};
 const authority={
  publicRecording:async req=>signed({...req,visibility:req.recordingId===privateTrack?"UNLISTED":"PUBLIC",rightsBlocked:false,creatorPublic:true,metadata}),
  qualifySession:async req=>signed({claimCommitment:invalidPolicy?"forged":hash(req),checkpoint:req.checkpoint,policyRef:"isolated-verified-anti-abuse-v2",decision:req.listenerCommitment===listenerFor(addr(colluder))?"DENY":"ALLOW",publicAtEvent:true,authenticatedListener:true,abuseExcluded:req.listenerCommitment!==listenerFor(addr(colluder))})
 };
 const source=createCanonicalChartSource420({config,modules,rpc,snapshot,listenerKey:key,attestorRef:gov,authority});
 const pool=new pg.Pool({connectionString:process.env.HZ_TEST_DATABASE_URL,max:4}),pool2=new pg.Pool({connectionString:process.env.HZ_TEST_DATABASE_URL,max:3});
 const deps={canonicalChartSource:source,privateStorage:{get:denied,put:denied,delete:denied,has:()=>false},creativeKernel:Object.fromEntries(["selectOrCreateProfile","registerWork","proposeCredits","finalizeSplit","activateWork","registerRecording","activateRecording","publishMedia","createRelease","addTrack","publishRelease"].map(k=>[k,denied])),checkReady:async()=>true,resolveGenerationProvider:denied,preparePublication:denied,resolveChartCheckpoint:denied,observeExternalEffect:async()=>null,verifyExternalEffect:async()=>false};
 const surfaces=createProductionSurfaces420({wallet:{verifySession:yes,verifyCommunitySession:yes},creative:{verifyAuthorization:yes},provider:{verifyResult:()=>false},identity:{verifyEligibility:()=>({eligible:false})},replayStore:{consumeOnce:yes},rateStore:{consumeQuota:yes},communitySource:{creator:()=>null,recording:()=>null},chartRecording:()=>null,chartCreator:()=>null,awardDomain:new AwardsDomain420({authority:yes}),awardSource:()=>null,awardAuthorize:yes,abuse:{verifyAction:yes},playback:{verifyQualifiedPlay:()=>false},checkpoint:{verifyFinalized:()=>false},crossService:{verifySource:yes,authorizePrivate:yes},moderation:{allowCommunityEvent:yes}});
 const projectionKeys=generateKeyPairSync("ed25519"),credential="a".repeat(43),readCredential="b".repeat(43);
 let indexerOrigin,child,sourceServer,sourceRuntime;
 deps.crossServiceProjection={
  indexer:{batch:()=>reader.batch(),checkpoint:cp=>reader.checkpoint(cp)},privateKey:projectionKeys.privateKey,authorized:(role,header)=>["public","notifications"].includes(role)&&header==="Bearer "+readCredential,
  async deliver(snapshot,role){const body=signCrossServiceView420(snapshot,role,projectionKeys.privateKey);const res=await fetch(indexerOrigin+"/test/"+role+"/internal/420hz/projection",{method:"POST",headers:{"Content-Type":"application/json",Authorization:"Bearer "+credential},body:JSON.stringify(body)});assert.equal(res.status,200,await res.clone().text());const ack=await res.json();assert.equal(ack.sequence,snapshot.roleVersions[role].sequence);assert.equal(ack.snapshotCommitment,snapshot.roleVersions[role].commitment);return ack},
  verifyPrizeReceipt:async()=>false,
  async readInbox(account){const res=await fetch(indexerOrigin+"/test/notifications/internal/420hz/projection/inbox?account="+encodeURIComponent(account),{headers:{Authorization:"Bearer "+readCredential}});assert.equal(res.status,200,await res.clone().text());return res.json()}
 };
 let reader;
 await migrateRuntime420({pool,config,key});const r1=createPostgresDomainRuntime420({pool,config,key,dependencies:deps}),r2=createPostgresDomainRuntime420({pool:pool2,config,key,dependencies:deps});
 const route=(runtime,op,payload={},cp)=>composeProductionDomains420({config,runtime,surfaces}).charts[op]({actor:null,input:{domain:"charts",operation:op,resourceRef:"catalog",payload,...(cp?{sourceCheckpoint:cp}:{})}});
 const chart=(runtime,family="TOP_RECORDINGS",window="ALL_TIME",cp)=>route(runtime,"snapshot",{family,window},cp);
 const wallets=new Map([artist,listener,listener2,colluder].map(w=>[addr(w),w]));
 const auth=createAuthorization420(config,{wallet:{verifyOwnerAuthorization:async(p,m)=>{const msg=walletMessage420(config,p,m);return wallets.has(p.account)&&verifyMessage(getBytes(msg),p.signature).toLowerCase()===p.account?{actorRef:p.account,authorized:true,audience:config.serviceId,materialDigest:m,expiresAt:p.expiresAt,authorizationRef:"test-owner-proof",sourceCheckpoint:(await snapshot()).sourceCheckpoint}:null}},identity:{credentialPredicate:denied}},{listenerKey:key});
 let clock=Date.now(),server;
 try{
  sourceRuntime=r1;
  sourceServer=createServer(async(req,res)=>{try{const role=req.url.split("/").at(-1),body=await sourceRuntime.readCrossService(role,req.headers.authorization);res.writeHead(200,{"Content-Type":"application/json"});res.end(JSON.stringify(body))}catch{res.writeHead(503);res.end()}});
  await new Promise(resolve=>sourceServer.listen(0,"127.0.0.1",resolve));
  child=spawn(process.env.HZ_R15_INDEXER_BINARY,[],{env:{...process.env,HZ_PROJECTION_PUBLIC_KEY_PEM:projectionKeys.publicKey.export({type:"spki",format:"pem"}),HZ_PROJECTION_NETWORK_ID:config.networkId,HZ_PROJECTION_SERVICE_ID:config.serviceId,HZ_PROJECTION_INGEST_CREDENTIAL:credential,HZ_PROJECTION_READ_CREDENTIAL:readCredential,HZ_PROJECTION_STORAGE_KEY:randomBytes(32).toString("hex"),HZ_R15_SOURCE_ORIGIN:"http://127.0.0.1:"+sourceServer.address().port},stdio:["ignore","pipe","inherit"]});
  indexerOrigin=await new Promise((resolve,reject)=>{const timer=setTimeout(()=>reject(Error("indexer startup timeout")),90000);child.stdout.once("data",b=>{clearTimeout(timer);resolve(b.toString().trim())});child.once("exit",code=>{clearTimeout(timer);reject(Error("indexer exited "+code))})});
  reader=createIndexerProjectionReader420({origin:indexerOrigin,chainId:31337,genesisHash:(await rpc("eth_getBlockByNumber",["0x0",false])).hash,allowLoopback:true});
  // Real HTTP media delivery, authenticated exact method/path/range, native
  // attestation transactions. The disposable clock advances with Anvil time.
  server=createPlaybackServer420({authenticate:auth.authenticatePlayback,async resolvePublished(req){const x=await resolver.resolvePublished(req.release,req.recording);return {entitled:true,state:Number(x.sourceState)===1?"ACTIVE":"DEGRADED",revision:x.mediaRevision.toString(),durationMs:Number(x.durationMs),sha256:x.masterContentHash.slice(2),sourceRef:x.locatorHash}},loadSource:async ref=>{assert.equal(ref,loc);return bytes},openAttestation:async req=>send(playback.openSession("0x"+req.id,"0x"+req.listener,req.release,req.recording)),closeAttestation:async req=>send(playback.closeSession("0x"+req.id,req.observedMs)),terminateAttestation:async id=>send(playback.terminateSession("0x"+id)),recordQualifiedDelivery:record=>r1.recordQualifiedDelivery(record),clock:()=>clock});
  await new Promise(resolve=>server.listen(0,"127.0.0.1",resolve));const origin="http://127.0.0.1:"+server.address().port;
  async function request(wallet,method,path,range=null){
   const m=playbackMaterial420(config,{method,path,range}),p={account:addr(wallet),initialOwner:addr(wallet),recoveryAuthority:gov,salt:H("salt"+addr(wallet)),epoch:1,expiresAt:Date.now()+60000};p.signature=await wallet.signMessage(getBytes(walletMessage420(config,p,sessionDigest420(config,m.materialDigest,m.action,null))));
   return fetch(origin+path,{method,headers:{Authorization:"Bearer "+encodeOwnerSession420(p),...(range?{Range:range}:{})}});
  }
  async function play(wallet,track,{incomplete=false}={}){
   const open=await request(wallet,"POST","/playback/"+track+"/"+track);assert.equal(open.status,201,await open.clone().text());const {id,media}=await open.json();
   if(incomplete){const early=await request(wallet,"POST","/session/"+id+"/finish");assert.equal(early.status,409);await request(wallet,"POST","/session/"+id+"/terminate");return "0x"+id}
   const res=await request(wallet,"GET",media,"bytes=0-"+(bytes.length-1));assert.equal(res.status,206);assert.equal(sha(Buffer.from(await res.arrayBuffer())),master.slice(2));
   await rpc("evm_increaseTime",[2]);clock+=2000;const finish=await request(wallet,"POST","/session/"+id+"/finish");assert.equal(finish.status,204,await finish.text());return "0x"+id;
  }
  await play(listener,1);await finalize();
  const catchup=async()=>{const res=await fetch(indexerOrigin+"/test/catchup",{method:"POST"});assert.equal(res.status,204,await res.text())};
  await catchup();await r1.reconcileCrossService({surfaces});
  const view=async kind=>{const res=await fetch(indexerOrigin+"/v1/420hz/"+kind);assert.equal(res.status,200,await res.clone().text());return res.json()};
  const cat=await view("catalog");assert.deepEqual(cat.data.map(x=>[x.releaseId,x.recordingId]).sort(),[["1","1"],["2","2"]]);assert.equal((await view("analytics")).data.playback.qualifiedPlays,1);
  assert.deepEqual((await view("search")).data.map(x=>x.recordingId).sort(),["1","2"]);
  assert.deepEqual((await view("explorer")).data.filter(x=>x.kind==="RELEASE_TRACK").map(x=>x.recordingId).sort(),["1","2"]);
  sourceRuntime=r2;await r2.reconcileCrossService({surfaces});assert.equal((await view("catalog")).sequence,cat.sequence);
  assert.deepEqual(await r2.notificationInbox(addr(listener)),[]);
  // Visibility revocation and canonical withdrawal produce replacement
  // tombstones, never an indexer-side canonical write.
  privateTrack="2";await r2.reconcileCrossService({surfaces});assert.deepEqual((await view("catalog")).data.map(x=>x.recordingId),["1"]);privateTrack=null;
  await send(catalog.connect(artistSigner).withdrawRelease(1));await finalize();await catchup();await r2.reconcileCrossService({surfaces});
  assert.deepEqual((await view("catalog")).data.map(x=>x.recordingId),["2"]);assert.equal((await view("analytics")).data.playback.qualifiedPlays,0);
  // A signed source checkpoint cannot be substituted by an indexer.
  await assert.rejects(reader.checkpoint({height:cat.checkpoint.height,hash:H("wrong")}));
  console.log("R15 actual Creative publication/playback, real Indexer journal and API, PostgreSQL source/sink, restart and public tombstones verified");
 }finally{if(server)await new Promise(resolve=>server.close(resolve));if(child)child.kill();if(sourceServer)await new Promise(resolve=>sourceServer.close(resolve));await pool2.end();await pool.end();provider.destroy()}
});
