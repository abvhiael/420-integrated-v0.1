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
function batch(events,records,artists,checkpoint=H("block"),asOf=30*day){
 const x={policyVersion:"2",checkpoint,asOf,records,artists,events:events.map(e=>({...e,checkpoint,signal:"QUALIFIED_PLAY",public:true,fixture:false}))};
 x.inputCommitment=hash([x.policyVersion,x.checkpoint,x.asOf,x.records,x.artists,x.events]);return x;
}
test("R13 all chart families, periods, boundaries, artist uniqueness, velocity and immutable replay",()=>{
 const end=30*day,artists=[{id:"artist",visibility:"PUBLIC",status:"ACTIVE"}],records=["1","2","3"].map(id=>({id,creatorId:"artist",status:"PUBLISHED",visibility:"PUBLIC",publishedAt:end-day/2,genre:"rock"})),e=(id,recordingId,listenerToken,at)=>({id,recordingId,listenerToken,at});
 const events=[e("a","1","l1",end-day/4),e("b","1","l1",end-day/8),e("c","2","l1",end-day/8),e("d","1","l2",end-day/8),e("e","3","old",end-6*day),e("f","2","older",end-20*day),e("g","1","boundary",end-day),e("h","1","future",end)];
 const b=batch(events,records,artists),history=new Map(),v=canonicalChartView420(b,{history}),snap=(family,window="DAILY")=>v.snapshot({family,window,windowEnd:end});
 assert.deepEqual(snap("TOP_RECORDINGS").rows.map(x=>[x.id,x.score]),[["1",6],["2",2]]);
 assert.equal(snap("TOP_ARTISTS").rows[0].score,7); // four recording/listener plays, three unique artist listeners
 assert.deepEqual(snap("TRENDING_RECORDINGS").rows.map(x=>[x.id,x.score]),[["1",2],["2",2]]);
 assert.deepEqual(snap("NEW_RECORDINGS").rows.map(x=>x.id),["1","2","3"]);
 assert.deepEqual(snap("COMMUNITY_FAVORITES").rows,[]);
 assert.ok(snap("TOP_RECORDINGS","WEEKLY").rows.some(x=>x.id==="3"));
 assert.ok(snap("TOP_RECORDINGS","MONTHLY").rows.find(x=>x.id==="2").score>2);
 assert.equal(v.snapshot({family:"TOP_RECORDINGS",window:"ALL_TIME"}).windowStart,0);
 assert.equal(v.discover({genre:"rock",newOnly:true}).length,3);
 assert.throws(()=>v.snapshot({family:"TOP_RECORDINGS",window:"DAILY",windowEnd:end+day}),/INVALID_SNAPSHOT/);
 assert.throws(()=>v.snapshot({family:"TOP_RECORDINGS",window:"DAILY",windowEnd:end-1}),/INVALID_SNAPSHOT/);
 assert.throws(()=>canonicalChartView420({...b,asOf:end+day}),/INTEGRITY/);
 assert.throws(()=>canonicalChartView420({...b,events:[...b.events,b.events[0]]}),/INTEGRITY/);
 const old=snap("TOP_RECORDINGS");assert.deepEqual(snap("TOP_RECORDINGS"),old);
 const changed=canonicalChartView420(batch(events.filter(x=>x.recordingId!=="1"),records.filter(x=>x.id!=="1"),artists,H("new block"),end),{history}).snapshot({family:"TOP_RECORDINGS",window:"DAILY",windowEnd:end});
 assert.equal(changed.supersedes,old.resultCommitment);assert.equal(old.rows[0].id,"1");assert.ok(!JSON.stringify(changed).includes("listenerToken"));
 console.log("R13 exact ranking periods, all five families, deterministic supersession and privacy verified");
});
test("R13 actual Creative contracts, authenticated HTTP delivery, finalized PostgreSQL charts and reorganization", {timeout:180000},async()=>{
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
 let corruptReceipt=false,duplicateLog=false;
 const rpc=async(method,params)=>{
  const value=await provider.send(method,params);
  if(corruptReceipt&&method==="eth_getTransactionReceipt"&&value)return {...value,transactionHash:"0x"+"0".repeat(64)};
  if(duplicateLog&&method==="eth_getLogs"&&value.length)return [...value,value[0]];
  return value;
 };
 async function finalize(){await rpc("anvil_mine",["0x80","0x1"])}
 await finalize();
 const snapshot=async()=>{const b=await rpc("eth_getBlockByNumber",["finalized",false]),block={blockHash:b.hash,requireCanonical:true};for(const m of Object.values(modules))assert.equal(keccak256(await rpc("eth_getCode",[m.address,block])),m.codeHash);return {block,sourceCheckpoint:b.hash}};
 const key=randomBytes(32),listenerFor=account=>"0x"+createHmac("sha256",key).update(JSON.stringify(["420hz-listener-v1",config.chainId,config.networkId,config.serviceId,account])).digest("hex");
 const keys=generateKeyPairSync("ed25519");let privateTrack=null,blockedTrack=null,unavailableTrack=null,invalidPolicy=false;
 const signed=x=>{const b=Buffer.from(JSON.stringify(x)),sig=sign(null,b,keys.privateKey);assert.equal(verify(null,b,keys.publicKey,sig),true);return JSON.parse(b)};
 const authority={
  publicRecording:async req=>signed({...req,visibility:req.recordingId===privateTrack?"UNLISTED":req.recordingId===unavailableTrack?"UNAVAILABLE":"PUBLIC",rightsBlocked:req.recordingId===blockedTrack,creatorPublic:true,metadata}),
  qualifySession:async req=>signed({claimCommitment:invalidPolicy?"forged":hash(req),checkpoint:req.checkpoint,policyRef:"isolated-verified-anti-abuse-v2",decision:req.listenerCommitment===listenerFor(addr(colluder))?"DENY":"ALLOW",publicAtEvent:true,authenticatedListener:true,abuseExcluded:req.listenerCommitment!==listenerFor(addr(colluder))})
 };
 const chartSourceOptions={config,modules,rpc,snapshot,listenerKey:key,attestorRef:gov,authority};
 assert.throws(()=>createCanonicalChartSource420({...chartSourceOptions,authority:null}),/CHART_SOURCE_UNAVAILABLE/);
 assert.throws(()=>createCanonicalChartSource420({...chartSourceOptions,listenerKey:Buffer.alloc(32)}),/CHART_SOURCE_UNAVAILABLE/);
 const source=createCanonicalChartSource420(chartSourceOptions);
 const pool=new pg.Pool({connectionString:process.env.HZ_TEST_DATABASE_URL,max:4}),pool2=new pg.Pool({connectionString:process.env.HZ_TEST_DATABASE_URL,max:3});
 const deps={canonicalChartSource:source,privateStorage:{get:denied,put:denied,delete:denied,has:()=>false},creativeKernel:Object.fromEntries(["selectOrCreateProfile","registerWork","proposeCredits","finalizeSplit","activateWork","registerRecording","activateRecording","publishMedia","createRelease","addTrack","publishRelease"].map(k=>[k,denied])),checkReady:async()=>true,resolveGenerationProvider:denied,preparePublication:denied,resolveChartCheckpoint:denied,observeExternalEffect:async()=>null,verifyExternalEffect:async()=>false};
 const surfaces=createProductionSurfaces420({wallet:{verifySession:yes,verifyCommunitySession:yes},creative:{verifyAuthorization:yes},provider:{verifyResult:()=>false},identity:{verifyEligibility:()=>({eligible:false})},replayStore:{consumeOnce:yes},rateStore:{consumeQuota:yes},communitySource:{creator:()=>null,recording:()=>null},chartRecording:()=>null,chartCreator:()=>null,awardDomain:new AwardsDomain420({authority:yes}),awardSource:()=>null,awardAuthorize:yes,abuse:{verifyAction:yes},playback:{verifyQualifiedPlay:()=>false},checkpoint:{verifyFinalized:()=>false},crossService:{verifySource:yes,authorizePrivate:yes},moderation:{allowCommunityEvent:yes}});
 await migrateRuntime420({pool,config,key});const r1=createPostgresDomainRuntime420({pool,config,key,dependencies:deps}),r2=createPostgresDomainRuntime420({pool:pool2,config,key,dependencies:deps});
 const route=(runtime,op,payload={},cp)=>composeProductionDomains420({config,runtime,surfaces}).charts[op]({actor:null,input:{domain:"charts",operation:op,resourceRef:"catalog",payload,...(cp?{sourceCheckpoint:cp}:{})}});
 const chart=(runtime,family="TOP_RECORDINGS",window="ALL_TIME",cp)=>route(runtime,"snapshot",{family,window},cp);
 const wallets=new Map([artist,listener,listener2,colluder].map(w=>[addr(w),w]));
 const auth=createAuthorization420(config,{wallet:{verifyOwnerAuthorization:async(p,m)=>{const msg=walletMessage420(config,p,m);return wallets.has(p.account)&&verifyMessage(getBytes(msg),p.signature).toLowerCase()===p.account?{actorRef:p.account,authorized:true,audience:config.serviceId,materialDigest:m,expiresAt:p.expiresAt,authorizationRef:"test-owner-proof",sourceCheckpoint:(await snapshot()).sourceCheckpoint}:null}},identity:{credentialPredicate:denied}},{listenerKey:key});
 let clock=Date.now(),server;
 try{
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
  const first=await play(listener,1);await play(listener,1);await play(listener,2);await play(listener2,1);await play(artist,1);await play(colluder,1);await play(listener2,2,{incomplete:true});
  // Authorized native attestor alone is insufficient: no verified HTTP
  // delivery record means the valid-looking direct native close is excluded.
  const direct=H("no-delivery");await send(playback.openSession(direct,listenerFor(addr(listener2)),2,2));await rpc("evm_increaseTime",[2]);await send(playback.closeSession(direct,duration));
  await assert.rejects(playback.openSession(first,listenerFor(addr(listener)),1,1));
  await assert.rejects(playback.connect(artistSigner).openSession(H("unauthorized-attestor"),listenerFor(addr(listener)),1,1));
  await assert.rejects(playback.connect(artistSigner).closeSession(first,duration));
  await finalize();
  const initial=(await chart(r1)).data;assert.deepEqual(initial.rows.map(x=>[x.id,x.score]),[["1",4],["2",2]]);assert.equal((await chart(r2,"TOP_ARTISTS")).data.rows[0].score,5);
  assert.equal((await chart(r1,"COMMUNITY_FAVORITES")).data.rows.length,0);
  assert.deepEqual((await route(r2,"discover",{genre:"rock"})).data.map(x=>x.id).sort(),["1","2"]);
  assert.deepEqual((await chart(r2)).data,initial);
  assert.ok(!JSON.stringify(initial).includes(listenerFor(addr(listener)))&&!JSON.stringify(initial).includes(addr(listener)));
  await assert.rejects(route(r1,"snapshot",{family:"TOP_RECORDINGS",window:"ALL_TIME",score:10000}),/INVALID_ARGUMENT/);
  // Exact replay from the normalized encrypted journal and reconstruction.
  await r2.resetChartProjections();assert.ok(await r2.rebuildChartProjections()>0);assert.deepEqual((await chart(r2)).data,initial);
  // Fresh runtime and connection pool: no in-memory projection or session state can establish the result.
  const restartedPool=new pg.Pool({connectionString:process.env.HZ_TEST_DATABASE_URL,max:2});
  try{
   const restarted=createPostgresDomainRuntime420({pool:restartedPool,config,key,dependencies:deps});
   assert.deepEqual((await chart(restarted)).data,initial);
  }finally{await restartedPool.end()}
  corruptReceipt=true;
  try{await assert.rejects(chart(r1),/CHART_SOURCE_UNAVAILABLE/)}finally{corruptReceipt=false}
  duplicateLog=true;
  try{await assert.rejects(chart(r1),/CHART_DUPLICATE_SOURCE_LOG/)}finally{duplicateLog=false}
  assert.deepEqual((await chart(r1)).data,initial);
  console.log("R13 unauthorized attestor, forged receipt, duplicate source log, and fresh runtime recovery verified");
  const evm=await rpc("evm_snapshot",[]);await play(listener2,2);await finalize();
  const more=(await chart(r1)).data;assert.equal(more.rows.find(x=>x.id==="2").score,4);
  assert.equal(await rpc("evm_revert",[evm]),true);await rpc("evm_increaseTime",[10]);await finalize();
  await assert.rejects(chart(r2,"TOP_RECORDINGS","ALL_TIME",more.checkpoint),/STALE_CHART_CHECKPOINT/);
  const after=(await chart(r2)).data;assert.deepEqual(after.rows.map(x=>[x.id,x.score]),[["1",4],["2",2]]);
  privateTrack="2";assert.deepEqual((await chart(r1)).data.rows.map(x=>x.id),["1"]);privateTrack=null;
  blockedTrack="2";assert.deepEqual((await chart(r1)).data.rows.map(x=>x.id),["1"]);assert.deepEqual((await route(r2,"discover",{})).data.map(x=>x.id),["1"]);blockedTrack=null;
  unavailableTrack="2";assert.deepEqual((await chart(r1)).data.rows.map(x=>x.id),["1"]);assert.deepEqual((await route(r2,"discover",{})).data.map(x=>x.id),["1"]);unavailableTrack=null;
  console.log("R13 rights-blocked and unavailable recordings excluded from ranking and discovery");
  invalidPolicy=true;await assert.rejects(chart(r1),/CHART_ABUSE_UNVERIFIED/);invalidPolicy=false;
  await send(catalog.connect(artistSigner).withdrawRelease(1));await finalize();
  const withdrawn=(await chart(r2)).data;assert.deepEqual(withdrawn.rows.map(x=>x.id),["2"]);assert.equal((await route(r1,"discover",{})).data.length,1);
  assert.equal(initial.rows[0].id,"1");
  console.log("R13 actual finalized Creative sessions, signed HTTP full delivery, duplicate/self/collusion/raw rejection, PostgreSQL reconstruction, privacy, reorg and withdrawal verified");
 }finally{if(server)await new Promise(resolve=>server.close(resolve));await pool2.end();await pool.end();provider.destroy()}
});
