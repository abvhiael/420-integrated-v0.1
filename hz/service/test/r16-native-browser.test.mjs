import test from "node:test";
import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import {createHash,createHmac,randomBytes,randomUUID,generateKeyPairSync,sign,verify} from "node:crypto";
import pg from "pg";
import {JsonRpcProvider,ContractFactory,Wallet,NonceManager,keccak256,getBytes,verifyMessage,ZeroHash} from "ethers";
import {createCanonicalChartSource420} from "../src/chart-source.mjs";
import {canonicalChartView420} from "../../generate/src/charts.js";
import {digest420,canonicalJson420} from "../../generate/src/schema.js";
import {createAwardAuthority420,awardRoles420,awardMethods420} from "../src/award-authority.mjs";
import {authorizationDigest} from "../src/domains.mjs";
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
import {chromium,firefox,webkit} from "playwright";
import {createHost420} from "../src/host.mjs";
import {createPresentationReader420,createWebPresentation420} from "../src/presentation-reader.mjs";
import {createIndexerProjectionReader420} from "../src/indexer-projection-reader.mjs";
import {signCrossServiceView420} from "../src/cross-service-runtime.mjs";
test("R16 native Creative browser catalogue, license, royalty and player", {timeout:300000},async()=>{
 assert.equal(process.env.HZ_NATIVE_QUALIFICATION,"isolated-anvil-only");
 const provider=new JsonRpcProvider("http://127.0.0.1:8545",31337,{staticNetwork:true,cacheTimeout:-1});assert.equal(Number((await provider.getNetwork()).chainId),31337);
 const admin=await provider.getSigner(0),gov=(await admin.getAddress()).toLowerCase(),artist=Wallet.createRandom().connect(provider),artistSigner=new NonceManager(artist),listener=Wallet.createRandom(),listener2=Wallet.createRandom(),colluder=Wallet.createRandom();
 const addr=w=>w.address.toLowerCase();await provider.send("anvil_setBalance",[artist.address,"0x56bc75e2d63100000"]);
 const send=async tx=>(await tx).wait(),A=async c=>(await c.getAddress()).toLowerCase();
 async function deploy(name,args=[]){const a=JSON.parse(await readFile(new URL("../../../contracts/out/"+name+".sol/"+name+".json",import.meta.url),"utf8")),c=await new ContractFactory(a.abi,a.bytecode.object,admin).deploy(...args);await c.waitForDeployment();return c}
 const profiles=await deploy("CreatorProfileRegistry420",[gov]),works=await deploy("WorkRegistry420",[gov,await A(profiles)]),recordings=await deploy("RecordingRegistry420",[gov,await A(profiles),await A(works)]),rights=await deploy("RightsRegistry420",[gov,await A(profiles),await A(works),await A(recordings)]),authorization=await deploy("AuthorizationRegistry420",[gov,await A(profiles),await A(works),await A(recordings)]),catalog=await deploy("CatalogRegistry420",[await A(profiles),await A(recordings)]),manifests=await deploy("MediaManifestRegistry420",[await A(recordings),await A(profiles)]),sources=await deploy("StorageSourceRegistry420",[await A(recordings),await A(profiles)]),resolver=await deploy("PlaybackResolver420",[await A(manifests),await A(sources),await A(catalog)]),playback=await deploy("PlaybackAccounting420",[gov,await A(recordings),await A(resolver)]);
 await send(works.setRightsRegistry(await A(rights)));await send(recordings.configureDependencies(await A(rights),await A(authorization)));await send(playback.setAttestor(gov,true));
 await send(profiles.connect(artistSigner).createProfile(0,H("artist")));
 const metadata={title:"Verified recording",genre:"rock",mood:"dark",category:"single",disclosure:"HUMAN"},bytes=Buffer.alloc(16044);bytes.write("RIFF",0);bytes.writeUInt32LE(bytes.length-8,4);bytes.write("WAVEfmt ",8);bytes.writeUInt32LE(16,16);bytes.writeUInt16LE(1,20);bytes.writeUInt16LE(1,22);bytes.writeUInt32LE(8000,24);bytes.writeUInt32LE(16000,28);bytes.writeUInt16LE(2,32);bytes.writeUInt16LE(16,34);bytes.write("data",36);bytes.writeUInt32LE(bytes.length-44,40);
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
 const licenses=await deploy("LicenseRegistry420",[gov,await A(profiles),await A(recordings)]),vault=await deploy("RoyaltyVault420",[gov,await A(rights),await A(profiles),gov]),schedules=await deploy("RoyaltyScheduleRegistry420",[gov]),router=await deploy("RoyaltyRouter420",[gov,await A(recordings),await A(schedules),await A(vault)]);
 await send(vault.setRoyaltyRouter(await A(router)));await send(router.setSettlementSource(gov,true));await send(schedules.registerSchedule(0,1,[2000,0,7500,500,1,0,H("direct sale terms")]));
 await send(router.route(1,1,H("real direct sale"),{value:10000n}));
 await send(licenses.connect(artistSigner).createRecordingOffer(1,2,100,0,0,0,H("remix license terms")));
 const contracts={profiles,works,recordings,rights,authorization,catalog,manifests,sources,resolver,playback,licenses,vault,schedules,router},modules={};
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
 let awardNow=Date.now();const awardStart=awardNow+1000,awardEnd=awardStart+1000,voteStart=awardEnd+1000,voteEnd=voteStart+1000;
 const awardKeys=Object.fromEntries(awardRoles420.map(role=>[role,generateKeyPairSync("ed25519")]));
 const awardPublicKeys=Object.fromEntries(awardRoles420.map(role=>[role,awardKeys[role].publicKey.export({type:"spki",format:"pem"})]));
 deps.awardAuthority=createAwardAuthority420(config,Object.fromEntries(awardMethods420.map(method=>[method,async req=>{
  const c=req.claim;
  const decision=method==="authorize"?{allowed:["nominate","vote"].includes(c.action)||c.actor==="admin",curatorAuthorized:c.actor==="admin"}:method==="source"?{item:{id:c.targetId,owner:addr(artist),beneficiaryRef:addr(artist),status:"PUBLISHED",visibility:"PUBLIC",rightsBlocked:false,publishedAt:100,disclosure:"HUMAN",hasEligiblePublishedRecording:true}}:method==="abuse"?{allowed:true}:method==="funding"?{funding:{authorized:true,currency:"420",availableMinor:0}}:denied();
  const payload={schemaVersion:1,method,role:req.role,chainId:config.chainId,networkId:config.networkId,serviceId:config.serviceId,claimCommitment:digest420(c),finality:"FINALIZED",sourceCheckpoint:(await snapshot()).sourceCheckpoint,issuedAt:c.at,expiresAt:c.at+60000,decision};
  return {payload,signature:sign(null,Buffer.from(canonicalJson420(payload)),awardKeys[req.role].privateKey).toString("base64url")};
 }])),awardPublicKeys,{clock:()=>awardNow});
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
 await migrateRuntime420({pool,config,key});const r1=createPostgresDomainRuntime420({pool,config,key,dependencies:deps,awardClock:()=>awardNow}),r2=createPostgresDomainRuntime420({pool:pool2,config,key,dependencies:deps,awardClock:()=>awardNow});
 const route=(runtime,op,payload={},cp)=>composeProductionDomains420({config,runtime,surfaces}).charts[op]({actor:null,input:{domain:"charts",operation:op,resourceRef:"catalog",payload,...(cp?{sourceCheckpoint:cp}:{})}});
 const chart=(runtime,family="TOP_RECORDINGS",window="ALL_TIME",cp)=>route(runtime,"snapshot",{family,window},cp);
 const wallets=new Map([artist,listener,listener2,colluder].map(w=>[addr(w),w]));
 const auth=createAuthorization420(config,{wallet:{verifyOwnerAuthorization:async(p,m)=>{const msg=walletMessage420(config,p,m);return wallets.has(p.account)&&verifyMessage(getBytes(msg),p.signature).toLowerCase()===p.account?{actorRef:p.account,authorized:true,audience:config.serviceId,materialDigest:m,expiresAt:p.expiresAt,authorizationRef:"test-owner-proof",sourceCheckpoint:(await snapshot()).sourceCheckpoint}:null}},identity:{credentialPredicate:denied}},{listenerKey:key});
 let host,web,browser;
 try{
  sourceRuntime=r1;
  sourceServer=createServer(async(req,res)=>{try{const role=req.url.split("/").at(-1),body=await sourceRuntime.readCrossService(role,req.headers.authorization);res.writeHead(200,{"Content-Type":"application/json"});res.end(JSON.stringify(body))}catch{res.writeHead(503);res.end()}});
  await new Promise(resolve=>sourceServer.listen(0,"127.0.0.1",resolve));
  child=spawn(process.env.HZ_R15_INDEXER_BINARY,[],{env:{...process.env,HZ_PROJECTION_PUBLIC_KEY_PEM:projectionKeys.publicKey.export({type:"spki",format:"pem"}),HZ_PROJECTION_NETWORK_ID:config.networkId,HZ_PROJECTION_SERVICE_ID:config.serviceId,HZ_PROJECTION_INGEST_CREDENTIAL:credential,HZ_PROJECTION_READ_CREDENTIAL:readCredential,HZ_PROJECTION_STORAGE_KEY:randomBytes(32).toString("hex"),HZ_R15_SOURCE_ORIGIN:"http://127.0.0.1:"+sourceServer.address().port},stdio:["ignore","pipe","inherit"]});
  indexerOrigin=await new Promise((resolve,reject)=>{const timer=setTimeout(()=>reject(Error("indexer startup timeout")),90000);child.stdout.once("data",b=>{clearTimeout(timer);resolve(b.toString().trim())});child.once("exit",code=>{clearTimeout(timer);reject(Error("indexer exited "+code))})});
  reader=createIndexerProjectionReader420({origin:indexerOrigin,chainId:31337,genesisHash:(await rpc("eth_getBlockByNumber",["0x0",false])).hash,allowLoopback:true});
  // The source/sink journal is the real R15 implementation. The only fixture
  // is its isolated operator authority and test signing Wallet.
  await r1.reconcileCrossService({surfaces});
  const webPresentation=createWebPresentation420(r1,createPresentationReader420({modules,rpc,snapshot}));
  const csp=(await readFile(new URL("../../web/_headers",import.meta.url),"utf8")).split("\n").find(x=>x.trim().startsWith("Content-Security-Policy:")).trim().slice("Content-Security-Policy: ".length);
  let webOrigin;
  const cfg={...config,mode:"production",host:"127.0.0.1",port:0,dependencies:{},commitment:H("web interface")};
  // The host uses its actual route table and operation-bound authorization.
  web=createServer(async(req,res)=>{try{
   const file=req.url==="/"?"index.html":req.url.slice(1);
   if(file==="runtime-config.js"){res.writeHead(200,{"Content-Type":"text/javascript"});return res.end("window.HZ420_CONFIG="+JSON.stringify({...config,qualification:true,serviceOrigin:apiOrigin})+";")}
   if(!/^[A-Za-z0-9._-]+$/.test(file)||!["index.html","styles.css","app.js","420hz-logo.svg","favicon.svg","private-studio.mjs","workspace-client.mjs","community-studio.mjs","charts-studio.mjs","presentation-studio.mjs"].includes(file)){res.writeHead(404);return res.end()}
   const content=await readFile(new URL("../../web/"+file,import.meta.url));
   res.writeHead(200,{"Content-Type":file.endsWith(".html")?"text/html":file.endsWith(".css")?"text/css":file.endsWith(".svg")?"image/svg+xml":"text/javascript","Cache-Control":"no-store","Content-Security-Policy":csp.replace("connect-src 'self' https:","connect-src 'self' https: "+apiOrigin)});res.end(content);
  }catch{res.writeHead(503);res.end()}});
  await new Promise(resolve=>web.listen(0,"127.0.0.1",resolve));webOrigin="http://127.0.0.1:"+web.address().port;
  const authorities={wallet:{verifySession:auth.verifySession,verifyCommunitySession:auth.verifyCommunitySession},creative:{verifyAuthorization:yes},provider:{verifyResult:()=>false},identity:{verifyEligibility:()=>({eligible:false})},replayStore:{consumeOnce:yes},rateStore:{consumeQuota:yes},communitySource:{creator:()=>null,recording:()=>null},chartRecording:()=>null,chartCreator:()=>null,awardDomain:new AwardsDomain420({authority:yes}),awardSource:()=>null,awardAuthorize:yes,abuse:{verifyAction:yes},playback:{verifyQualifiedPlay:yes},checkpoint:{verifyFinalized:yes},crossService:{verifySource:yes,authorizePrivate:yes},moderation:{allowCommunityEvent:yes}};
  host=await createHost420({...cfg,webOrigin},{mode:"production",authorities,authenticate:auth.authenticate,assertActor:auth.assertActor,registry:{resolve:async x=>({...x,ref:x.ref??"hz",active:true})},checkDependencies:async()=>true,composeDomains:async()=>composeProductionDomains420({config,runtime:r1,surfaces,assertActor:auth.assertActor}),webPresentation,playback:{authenticate:auth.authenticatePlayback,async resolvePublished(req){const x=await resolver.resolvePublished(req.release,req.recording);return {entitled:true,state:Number(x.sourceState)===1?"ACTIVE":"DEGRADED",revision:x.mediaRevision.toString(),durationMs:Number(x.durationMs),sha256:x.masterContentHash.slice(2),sourceRef:x.locatorHash}},loadSource:async ref=>{assert.equal(ref,loc);return bytes},openAttestation:async req=>send(playback.openSession("0x"+req.id,"0x"+req.listener,req.release,req.recording)),closeAttestation:async req=>{await rpc("evm_increaseTime",[2]);await send(playback.closeSession("0x"+req.id,req.observedMs))},terminateAttestation:async id=>send(playback.terminateSession("0x"+id)),recordQualifiedDelivery:r=>r1.recordQualifiedDelivery(r)},workers:Object.fromEntries(["generationReconcile","playbackReconcile","projectionReconcile","retentionSweep"].map(k=>[k,async()=>{}])),close:async()=>{}},{workerIntervalMs:300000});
  const apiOrigin="http://127.0.0.1:"+(await host.start()).port;
  // Actual browser preflight, including range and response header exposure.
  const preflight=origin=>fetch(apiOrigin+"/session/"+"a".repeat(64)+"/media",{method:"OPTIONS",headers:{Origin:origin,"Access-Control-Request-Method":"GET","Access-Control-Request-Headers":"authorization,range"}});
  assert.equal((await preflight(webOrigin)).status,204);assert.equal((await preflight("https://unapproved.example")).status,403);
  const engine="chromium";browser=await chromium.launch({headless:true,args:["--autoplay-policy=no-user-gesture-required"]});
  const context=await browser.newContext({viewport:{width:Number(process.env.HZ_VIEWPORT_WIDTH??1440),height:Number(process.env.HZ_VIEWPORT_HEIGHT??900)}});
  const page=await context.newPage(),errors=[];page.on("pageerror",e=>errors.push(e.message));
  const identity=w=>({account:addr(w),initialOwner:addr(w),owner:addr(w),recoveryAuthority:gov,salt:H("salt"+addr(w)),epoch:1});let active=artist;
  await page.exposeFunction("nativeWalletSign",({message,owner})=>{assert.equal(owner,addr(active));return active.signMessage(getBytes(message))});
  await page.exposeFunction("nativeWalletConnect",()=>identity(active));await page.addInitScript(()=>{window.HZ420_WALLET={connect:()=>window.nativeWalletConnect(),signMessage:x=>window.nativeWalletSign(x)}});
  await page.goto(webOrigin);await page.locator("#catalogQuery").fill("Verified recording");await page.locator("#catalogLoad").click();
  await page.waitForFunction(()=>document.querySelectorAll("#catalogRows article").length===2);
  assert.equal(await page.locator("#catalogRows h3").first().textContent(),"Verified recording");
  assert.equal(await page.locator("#royaltyRead").isDisabled(),true);assert.equal(await page.locator("#awardVote").isDisabled(),true);
  if(Number(process.env.HZ_VIEWPORT_WIDTH??1440)<=900){await page.locator("#navToggle").click();assert.equal(await page.locator("#primaryNav").isVisible(),true);await page.keyboard.press("Escape");assert.equal(await page.locator("#primaryNav").isVisible(),false)}
  assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true);
  // Release detail and license are native, not browser fixtures.
  const rows=page.locator("#catalogRows article");const first=rows.filter({hasText:"Release 1"});await first.getByRole("button",{name:"Open release / recording"}).click();
  await page.locator("#recordingDetail").waitFor({state:"visible"});assert.match(await page.locator("#recordingRights").textContent(),/100\.00%/);
  await page.locator("#licenseOffer").fill("1");await page.locator("#licenseRead").click();await page.waitForFunction(()=>document.querySelector("#licenseInfo").textContent.includes("Available at finalized checkpoint"));
  assert.match(await page.locator("#licenseInfo").textContent(),/100/);
  await page.locator("#accountConnect").click();await page.waitForFunction(()=>document.querySelector("#accountStatus").textContent.startsWith("Verified Wallet connected"));
  await page.locator("#royaltyCreator").fill("1");await page.locator("#royaltyAsset").fill("1");await page.locator("#royaltyRead").click();await page.waitForFunction(()=>document.querySelector("#royaltyInfo").textContent.includes("7500"));
  assert.match(await page.locator("#royaltyInfo").textContent(),/10000/);
  await page.locator("#accountDisconnect").click();assert.equal(await page.locator("#royaltyInfo").textContent(),"");assert.equal(await page.locator("#royaltyRead").isDisabled(),true);
  active=listener;await page.locator("#accountConnect").click();await page.waitForFunction(()=>document.querySelector("#accountStatus").textContent.startsWith("Verified Wallet connected"));
  await page.locator("#royaltyCreator").fill("1");await page.locator("#royaltyAsset").fill("1");await page.locator("#royaltyRead").click();await page.waitForFunction(()=>document.querySelector("#royaltyInfo").textContent.includes("FORBIDDEN"));
  await page.locator("#playerPrepare").click();await page.locator("#recordingPlayer").waitFor({state:"visible"});await page.waitForFunction(()=>document.querySelector("#recordingPlayer").readyState>=1);
  assert.ok((await page.locator("#recordingPlayer").getAttribute("src")).startsWith("blob:"));
  // Browser plays the actual received WAV. No native completion is recorded by
  // loading a blob, and server wall time and exact range delivery remain gates.
  await page.locator("#recordingPlayer").evaluate(a=>a.play());await page.waitForFunction(()=>document.querySelector("#playerStatus").textContent.includes("completion accepted"),{},{timeout:15000});
  await page.locator("#accountDisconnect").click();assert.equal(await page.locator("#recordingPlayer").isHidden(),true);console.log("R16 desktop native catalogue, rights, license, owner royalty and authorized playback assertions passed");
  assert.equal(await page.evaluate(()=>localStorage.length+sessionStorage.length),0);
  // Governance setup uses the real lifecycle and signed isolated authority; the
  // user nomination and vote below go through actual HTTP Wallet authorization.
  const manage=async(command,resourceRef,args={})=>{
   const input={domain:"awards",operation:"manage",resourceRef,payload:{command,arguments:args},actorRef:"admin",idempotencyKey:randomUUID()};
   const actor={actorRef:"admin",authorized:true,audience:config.serviceId,expiresAt:Date.now()+60000,authorizationRef:"fixture-governance",materialDigest:authorizationDigest(input,config),awardContext:{account:"admin"}};
   return (await composeProductionDomains420({config,runtime:r1,surfaces}).awards.manage({input,actor})).data;
  };
  const change=(type,id,to)=>manage("change",id,{type,to});
  await manage("program","program",{name:"Native awards"});await change("program","program","ACTIVE");
  await manage("policy","policy",{version:1,rules:{nominationMode:"OPEN_SUBMISSION",selfNomination:"DISALLOWED",maxNominationsPerNominator:4,voterEligibility:"WALLET_ONE_ACCOUNT_ONE_VOTE",quorumMode:"MIN_VALID_VOTES",quorumValue:1,winnerMode:"PLURALITY",winnerValue:0,tieMode:"CO_WINNERS",allowAbstain:true}});
  await manage("season","season",{programId:"program",policyId:"policy",nominationStart:awardStart,nominationEnd:awardEnd,votingStart:voteStart,votingEnd:voteEnd});
  await manage("category","category",{seasonId:"season",policyId:"policy",key:"recording",targetType:"RECORDING",definitionCommitment:H("recording award"),version:1});await change("category","category","ACTIVE");await change("season","season","SCHEDULED");
  awardNow=awardStart;await change("season","season","NOMINATIONS_OPEN");
  await page.locator("#accountConnect").click();await page.waitForFunction(()=>document.querySelector("#accountStatus").textContent.startsWith("Verified Wallet connected"));
  await page.locator("#awardRefresh").click();await page.locator("#awardOpen").click();await page.waitForFunction(()=>document.querySelector("#awardCategory").value==="category");
  await page.locator("#awardTarget").fill("1");const nomination=page.waitForResponse(r=>r.url().endsWith("/v1/awards/nominate"));await page.locator("#awardNominate").click();const nominated=await (await nomination).json();assert.equal(nominated.status,"OK");await page.waitForFunction(()=>document.querySelector("#awardsSeasonState").textContent.includes("Nomination recorded"));
  await manage("curate",nominated.data.id);awardNow=awardEnd+1;await change("season","season","NOMINATIONS_CLOSED");await manage("freeze","ballot",{categoryId:"category"});await change("season","season","BALLOT_FROZEN");
  awardNow=voteStart;await change("ballot","ballot","OPEN");await change("season","season","VOTING_OPEN");
  await page.locator("#awardOpen").click();await page.waitForFunction(()=>document.querySelector("#awardChoice").value==="1");assert.equal(await page.locator("#awardChoice option").count(),2);
  page.on("dialog",d=>d.accept());await page.locator("#awardVote").click();await page.waitForFunction(()=>document.querySelector("#awardsSeasonState").textContent.includes("Vote receipt accepted"));
  const duplicate=page.waitForResponse(r=>r.url().endsWith("/v1/awards/vote"));await page.locator("#awardVote").click();const rejected=await duplicate;assert.equal(rejected.status(),409);assert.equal((await rejected.json()).error,"VOTE_REPLAY");await page.waitForFunction(()=>document.querySelector("#awardsSeasonState").textContent.includes("VOTE_REPLAY"));
  awardNow=voteEnd+1;await change("ballot","ballot","CLOSED");await change("season","season","VOTING_CLOSED");await manage("finalize","ballot",{resultId:"result"});await change("season","season","FINALIZED");await change("season","season","ARCHIVED");
  await page.locator("#awardArchive").click();await page.waitForFunction(()=>document.querySelector("#awardHistory").textContent.includes("Result result"));console.log("R16 browser nomination, vote, duplicate denial and immutable award archive assertions passed");
  await page.locator("#accountDisconnect").click();
  await page.locator("#startGenerateButton").click();await page.locator("#workspacePanel").waitFor({state:"visible"});
  await page.locator("#workspaceDisconnect").click();assert.equal(await page.locator("#workspacePanel").isHidden(),true);
  console.log("R16 retained Studio entry, verified owner connection and shared disconnection passed");
  assert.deepEqual(errors,[]);await context.close();await browser.close();browser=null;
  await finalize();assert.equal((await fetch(indexerOrigin+"/test/catchup",{method:"POST"})).status,204);await r1.reconcileCrossService({surfaces});
  for(const [name,engine,width,height] of [["firefox",firefox,820,1180],["webkit",webkit,390,844]]){
   browser=await engine.launch({headless:true});const ctx=await browser.newContext({viewport:{width,height}});const pg=await ctx.newPage(),errs=[];pg.on("pageerror",e=>errs.push(e.message));
   await pg.goto(webOrigin);await pg.locator("#navToggle").click();assert.equal(await pg.locator("#primaryNav").isVisible(),true);await pg.keyboard.press("Escape");assert.equal(await pg.locator("#primaryNav").isVisible(),false);
   assert.equal(await pg.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true,name+" horizontal overflow");
   await pg.locator("#catalogQuery").fill("Verified recording");await pg.locator("#catalogLoad").click();await pg.waitForFunction(()=>document.querySelectorAll("#catalogRows article").length===2);
   await pg.locator("#catalogQuery").fill("no matching title");await pg.locator("#catalogLoad").click();await pg.waitForFunction(()=>document.querySelector("#catalogStatus").textContent.includes("No eligible recordings"));
   await pg.route("**/v1/presentation/catalog",route=>route.abort());await pg.locator("#catalogLoad").click();await pg.waitForFunction(()=>document.querySelector("#catalogStatus").textContent.includes("Catalogue unavailable"));
   assert.equal(await pg.locator("#catalogRows article").count(),0);assert.equal(await pg.locator("#royaltyRead").isDisabled(),true);assert.deepEqual(errs,[]);
   await ctx.close();await browser.close();browser=null;console.log("R16 responsive "+name+" "+width+"x"+height+" verified");
  }
  console.log("R16 actual native catalogue, commitment-verified title, rights and license, nonzero royalty, forbidden owner, exact CORS and browser playback qualified in "+engine);
 }finally{if(browser)await browser.close();if(host)await host.stop();if(web)await new Promise(resolve=>web.close(resolve));if(child)child.kill();if(sourceServer)await new Promise(resolve=>sourceServer.close(resolve));await pool2.end();await pool.end();provider.destroy()}
});
