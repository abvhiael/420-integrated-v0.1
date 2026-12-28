import test from "node:test";
import assert from "node:assert/strict";
import {createServer} from "node:http";
import {readFile} from "node:fs/promises";
import {generateKeyPairSync,sign,verify,randomBytes} from "node:crypto";
import pg from "pg";
import {chromium} from "playwright";
import {localCompute420,H,A} from "./local-compute-fixture.mjs";
import {nativeCreative420} from "./r11-native-creative-fixture.mjs";
import {resourceFixture420} from "./r10-storage-fixture.mjs";
import {createPostgresDomainRuntime420,migrateRuntime420} from "../src/postgres-runtime.mjs";
import {composeProductionDomains420} from "../src/domains.mjs";
import {createHost420} from "../src/host.mjs";
import {createAuthorization420} from "../src/authorization.mjs";
import {walletMessage420} from "../src/canonical-readers.mjs";
import {bindComputeDomain420} from "../src/compute-execution.mjs";
import {createProductionSurfaces420} from "../../generate/src/production-surfaces.js";
import {AwardsDomain420} from "../../generate/src/awards.js";
const yes=()=>true,denied=()=>{throw Error("out of qualification scope")};
const start=s=>new Promise(resolve=>s.listen(0,"127.0.0.1",()=>resolve("http://127.0.0.1:"+s.address().port)));
const stop=s=>new Promise(resolve=>s.close(resolve));
const sleep=ms=>new Promise(resolve=>setTimeout(resolve,ms));
test("R11 authenticated Chromium publication handoff, resume and finalized release across devices", {timeout:240000},async()=>{
 const pool=new pg.Pool({connectionString:process.env.HZ_TEST_DATABASE_URL,max:4});
 const seed={production:true,chainId:31337,networkId:"qualification",serviceId:H(randomBytes(32))},native=await nativeCreative420(seed),owner=native.actorRef;
 const local=await localCompute420(seed,{actor:owner}),config={...local.config,mode:"production",host:"127.0.0.1",port:0};
 const key=randomBytes(32),storage=resourceFixture420(config,local.dir+"/browser-resource");
 const authorityKeys=generateKeyPairSync("ec",{namedCurve:"secp256k1"});
 const identity={account:owner,initialOwner:A("browser qualification ECDSA owner"),recoveryAuthority:A("browser recovery"),salt:H("browser salt"),epoch:1,owner:A("browser qualification ECDSA owner")};
 const authorization=createAuthorization420(config,{wallet:{async verifyOwnerAuthorization(proof,materialDigest){
  if(Object.entries(identity).some(([k,v])=>k!=="owner"&&proof[k]!==v))return null;
  const message=walletMessage420(config,proof,materialDigest),sig=Buffer.from(proof.signature.slice(2,130),"hex");
  if(!verify("sha256",Buffer.from(message.slice(2),"hex"),{key:authorityKeys.publicKey,dsaEncoding:"ieee-p1363"},sig))return null;
  return {authorized:true,actorRef:owner,audience:config.serviceId,authorizationRef:"wallet-proof",materialDigest,expiresAt:proof.expiresAt,sourceCheckpoint:H("browser finalized")};
 }},identity:{credentialPredicate:denied}},{listenerKey:key});
 const authorities={wallet:{verifySession:authorization.verifySession,verifyCommunitySession:authorization.verifyCommunitySession},creative:{verifyAuthorization:yes},provider:{verifyResult:()=>false},identity:{verifyEligibility:()=>({eligible:false})},replayStore:{consumeOnce:yes},rateStore:{consumeQuota:yes},communitySource:{creator:()=>null,recording:()=>null},chartRecording:()=>null,chartCreator:()=>null,awardDomain:new AwardsDomain420({authority:yes}),awardSource:()=>null,awardAuthorize:yes,abuse:{verifyAction:yes},playback:{verifyQualifiedPlay:yes},checkpoint:{verifyFinalized:yes},crossService:{verifySource:yes,authorizePrivate:yes},moderation:{allowCommunityEvent:yes}};
 const surfaces=createProductionSurfaces420(authorities);
 const creativeKernel=Object.fromEntries(["selectOrCreateProfile","registerWork","proposeCredits","finalizeSplit","activateWork","registerRecording","activateRecording","publishMedia","createRelease","addTrack","publishRelease"].map(k=>[k,denied]));
 const bound=bindComputeDomain420(config,{domainDependencies:{creativeKernel,privateStorage:storage.storage(),checkReady:async()=>true,preparePublication:denied,resolveChartCheckpoint:denied,observeExternalEffect:async()=>null,verifyExternalEffect:async()=>false},checkDependencies:async()=>true},local.client,local.computeGraphHash,"500");
 const resolve=bound.domainDependencies.resolveGenerationProvider;
 const dependencies={...bound.domainDependencies,creativeKernel:null,canonicalPublication:native.make(),async resolveGenerationProvider(req,ctx){const p=await resolve(req,ctx);p.authorizeIntent=local.authorize;return p}};
 const runtime=createPostgresDomainRuntime420({pool,config,key,dependencies});
 await migrateRuntime420({pool,config,key});
 const bindings={mode:"production",authorities,authenticate:authorization.authenticate,assertActor:authorization.assertActor,registry:{resolve:async x=>({...x,ref:x.ref??"hz",active:true})},checkDependencies:async c=>runtime.checkReady(c),composeDomains:async()=>composeProductionDomains420({config,runtime,surfaces,assertActor:authorization.assertActor}),playback:{authenticate:async()=>null,resolvePublished:yes,loadSource:yes,openAttestation:yes,closeAttestation:yes,terminateAttestation:yes},workers:Object.fromEntries(["generationReconcile","playbackReconcile","projectionReconcile","retentionSweep"].map(k=>[k,async()=>{}])),close:async()=>{}};
 let host,web,browser;
 try{
  host=await createHost420(config,bindings,{workerIntervalMs:300000});const api="http://127.0.0.1:"+(await host.start()).port;
  const webFiles=new Set(["index.html","styles.css","app.js","420hz-logo.svg","favicon.svg","private-studio.mjs","workspace-client.mjs"]);
  const headers=(await readFile(new URL("../../web/_headers",import.meta.url),"utf8")).split("\n").find(x=>x.trim().startsWith("Content-Security-Policy:")).trim().slice("Content-Security-Policy:".length).trim();
  let origin;
  web=createServer(async(req,res)=>{try{
   if(req.url.startsWith("/v1/")){const chunks=[];for await(const chunk of req)chunks.push(chunk);const r=await fetch(api+req.url,{method:req.method,headers:{"content-type":"application/json",...(req.headers.authorization?{authorization:req.headers.authorization}:{})},body:Buffer.concat(chunks)});res.writeHead(r.status,{"content-type":"application/json","cache-control":"no-store"});res.end(Buffer.from(await r.arrayBuffer()));return}
   const file=req.url==="/"?"index.html":req.url.slice(1);
   const mime=file.endsWith(".html")?"text/html":file.endsWith(".css")?"text/css":file.endsWith(".svg")?"image/svg+xml":"text/javascript";
   if(file==="runtime-config.js"){res.writeHead(200,{"content-type":"text/javascript"});res.end("window.HZ420_CONFIG="+JSON.stringify({qualification:true,serviceOrigin:origin,chainId:config.chainId,networkId:config.networkId,serviceId:config.serviceId})+";");return}
   if(!webFiles.has(file)){res.writeHead(404);res.end();return}
   res.writeHead(200,{"content-type":mime,"content-security-policy":headers,"cache-control":"no-store"});res.end(await readFile(new URL("../../web/"+file,import.meta.url)));
  }catch{res.writeHead(503);res.end()}});
  origin=await start(web);browser=await chromium.launch({headless:true});
  async function page(size){const context=await browser.newContext({viewport:size});const page=await context.newPage();await page.exposeFunction("qualificationOwnerSign",({message})=>"0x"+sign("sha256",Buffer.from(message.slice(2),"hex"),{key:authorityKeys.privateKey,dsaEncoding:"ieee-p1363"}).toString("hex")+"1b");await page.addInitScript(identity=>{window.HZ420_WALLET={connect:async()=>identity,signMessage:async x=>window.qualificationOwnerSign(x)}},identity);await page.goto(origin);return {context,page}}
  const desktop=await page({width:1440,height:900}),p=desktop.page;
  await p.locator("#startGenerateButton").click();await p.locator("#workspaceCreate").waitFor({state:"visible"});
  await p.locator("#workspaceNewTitle").fill("Private browser project");await p.locator("#workspaceCreate").click();await p.locator("#songPrompt").waitFor({state:"visible"});
  await p.locator("#songPrompt").fill("private audio preview");await p.locator("#songLyrics").fill("private browser lyrics");await p.locator("#songDuration").selectOption("15");
  await p.locator("#generateSongButton").click();await p.locator("#workspaceQuote").waitFor({state:"visible"});await p.locator("#workspaceQuote").click();await p.locator("#workspaceSubmit").click();
  for(let i=0;i<80&&local.submissions===0;i++)await sleep(100);
  assert.equal(local.submissions,1);
  const list=await pool.query("SELECT count(*)::int n FROM hz_runtime_record WHERE collection='compute.bindings'");assert.ok(list.rows[0].n>=1);
  // Resolve the actual submitted native id from the canonical job status response.
  await p.waitForFunction(()=>document.querySelector("#generationProgressText").textContent==="SUBMITTED");
  const responsePromise=p.waitForResponse(r=>r.url().endsWith("/v1/generation/getStatus"));
  await p.locator("#workspaceRefresh").click();const job=(await (await responsePromise).json()).data;
  await p.waitForFunction(()=>document.querySelector("#studioStatus").textContent==="Generation: SUBMITTED");
  await local.execute(job.providerJobRef);local.verify(job.providerJobRef);local.settle(job.providerJobRef);await runtime.pollGeneration({surfaces});
  await p.locator("#workspaceRefresh").click();await p.getByRole("heading",{name:/Take 1/}).waitFor();await p.waitForFunction(()=>document.querySelector("#generationProgressText").textContent==="SUCCEEDED");
  assert.equal(await p.locator("#registerPublishPanel").isHidden(),true);
  await p.getByRole("button",{name:"Select",exact:true}).click();await p.locator("#saveTakeButton").click();await p.getByRole("heading",{name:/saved/}).waitFor();
  await p.locator("#publicationMetadata").waitFor({state:"visible"});
  await p.waitForFunction(()=>document.querySelector("#publishHandoffStatus").textContent==="No publication started.");
  assert.equal(await p.locator("#registerPublishButton").isDisabled(),true);
  const metadata=JSON.parse(await p.locator("#publicationMetadata").inputValue());
  Object.assign(metadata,{title:"Native browser release",creatorMetadataHash:H("profile"),compositionHash:H("composition"),workMetadataHash:H("work"),recordingMetadataHash:H("recording"),royaltyScheduleVersion:1,declarationCommitment:H("explicit creator declaration"),workCredits:[{profileRef:"SELF",roleSchemaVersion:1,roleCode:1}],recordingCredits:[{profileRef:"SELF",roleSchemaVersion:1,roleCode:1}]});
  await p.locator("#publicationMetadata").fill(JSON.stringify(metadata));await p.locator("#publicationConsent").check();
  p.once("dialog",d=>d.accept());
  await p.locator("#registerPublishButton").click();
  await p.waitForFunction(()=>document.querySelector("#publicationMetadata").readOnly);
  await p.waitForFunction(()=>document.querySelector("#registerPublishButton").textContent==="Advance publication");
  assert.equal(native.submitted,0);assert.equal(native.signed,0);
  assert.equal(await p.evaluate(()=>Object.keys(localStorage).length+Object.keys(sessionStorage).length),0);
  await desktop.context.close();
  const tablet=await page({width:820,height:1180}),t=tablet.page;
  await t.locator("#startGenerateButton").click();await t.getByRole("button",{name:"Private browser project (active)"}).click();
  await t.waitForFunction(()=>document.querySelector("#publicationMetadata").readOnly);
  assert.equal(JSON.parse(await t.locator("#publicationMetadata").inputValue()).title,metadata.title);
  assert.equal(await t.locator("#registerPublishButton").isDisabled(),true);
  await t.locator("#publicationConsent").check();
  for(let i=0;i<90;i++){
   if((await t.locator("#publishHandoffStatus").textContent()).startsWith("Release published"))break;
   const response=t.waitForResponse(r=>r.url().endsWith("/v1/publication/publish"));
   await t.locator("#registerPublishButton").click();const data=await (await response).json();
   assert.ok(["PENDING","OK"].includes(data.status),JSON.stringify(data));
   if(data.data.status==="PUBLISHED"){await t.waitForFunction(()=>document.querySelector("#publishHandoffStatus").textContent.startsWith("Release published"));break}
  }
  assert.match(await t.locator("#publishHandoffStatus").textContent(),/^Release published/);
  assert.equal(await t.locator("#publicationStages li").count(),11);const refs=JSON.parse(await t.locator("#publicationRefs").textContent());assert.equal(refs.releaseId,"1");
  assert.equal(await t.locator("#registerPublishButton").isDisabled(),true);
  assert.equal((await native.contracts.catalog.release(1)).status,1n);
  assert.equal(native.signed,native.submitted);assert.equal(native.placements,1);assert.equal(native.docs,1);
  await tablet.context.close();
  const mobile=await page({width:390,height:844}),m=mobile.page;
  await m.locator("#startGenerateButton").focus();await m.keyboard.press("Enter");await m.getByRole("button",{name:"Private browser project (active)"}).click();
  await m.waitForFunction(()=>document.querySelector("#publishHandoffStatus").textContent.startsWith("Release published"));
  assert.equal(await m.locator("#registerPublishButton").isDisabled(),true);
  assert.equal(JSON.parse(await m.locator("#publicationRefs").textContent()).releaseId,"1");
  assert.equal(await m.locator("#publicationMetadata").evaluate(n=>Boolean(n.labels?.length)),true);
  assert.equal(await m.locator("#publishHandoffStatus").getAttribute("aria-live"),"polite");
  assert.equal(await m.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true);
  await m.locator("#workspaceDisconnect").click();assert.equal(await m.locator("#registerPublishPanel").isHidden(),true);assert.equal(await m.locator("#publicationMetadata").inputValue(),"");assert.equal(await m.locator("#publicationRefs").textContent(),"");
  await mobile.context.close();
  console.log("R11 browser explicit consent, native publication, cross-device journal resume and disconnect privacy verified");
 }finally{if(browser)await browser.close();if(web)await stop(web);if(host)await host.stop();await pool.end();await local.close();await native.close()}
});
