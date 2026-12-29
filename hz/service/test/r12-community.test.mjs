import test from "node:test";
import assert from "node:assert/strict";
import {createServer} from "node:http";
import {readFile} from "node:fs/promises";
import {randomBytes,randomUUID,generateKeyPairSync,sign,verify,createHash} from "node:crypto";
import pg from "pg";
import {createAuthorization420,encodeOwnerSession420,sessionDigest420} from "../src/authorization.mjs";
import {walletMessage420} from "../src/canonical-readers.mjs";
import {authorizationDigest,composeProductionDomains420} from "../src/domains.mjs";
import {createPostgresDomainRuntime420,migrateRuntime420} from "../src/postgres-runtime.mjs";
import {createHost420,routeTable} from "../src/host.mjs";
import {createProductionSurfaces420} from "../../generate/src/production-surfaces.js";
import {AwardsDomain420} from "../../generate/src/awards.js";
const H=x=>"0x"+createHash("sha256").update(String(x)).digest("hex"),A=x=>"0x"+H(x).slice(-40),yes=()=>true,denied=()=>{throw Error("outside R12 scope")};
const alice=A("alice"),bob=A("bob"),carol=A("carol"),mod=A("moderator"),reviewer=A("reviewer");
const start=s=>new Promise(resolve=>s.listen(0,"127.0.0.1",()=>resolve("http://127.0.0.1:"+s.address().port)));
const stop=s=>new Promise(resolve=>s.close(resolve));
async function fixture(){
 const config={production:true,mode:"production",chainId:420,networkId:"qualification",serviceId:H(randomUUID()),registry:A("registry"),commitment:H("interface"),dependencies:{},host:"127.0.0.1",port:0};
 const pool=new pg.Pool({connectionString:process.env.HZ_TEST_DATABASE_URL,max:5}),otherPool=new pg.Pool({connectionString:process.env.HZ_TEST_DATABASE_URL,max:3}),key=randomBytes(32);
 const accounts=new Map([alice,bob,carol,mod,reviewer].map(account=>[account,{keys:generateKeyPairSync("ec",{namedCurve:"secp256k1"}),identity:{account,initialOwner:A("owner"+account),recoveryAuthority:A("recovery"+account),salt:H("salt"+account),epoch:1,owner:A("owner"+account)}}]));
 const creator={id:"101",status:"ACTIVE",visibility:"PUBLIC",accountRef:bob},recs=new Map([["201","PUBLIC"],["202","UNLISTED"],["203","PRIVATE"],["204","PUBLIC"]].map(([id,visibility])=>[id,{id,creatorId:"101",accountRef:bob,status:"ACTIVE",visibility,rightsBlocked:false}]));
 const source={account:id=>accounts.has(id)?{id}:null,creator:id=>id==="101"?creator:null,recording:id=>recs.get(id)??null};
 const policyKeys=generateKeyPairSync("ed25519");let modActive=true,externalAllowed=true;
 const seal=body=>({body,signature:sign(null,Buffer.from(JSON.stringify(body)),policyKeys.privateKey)});
 const open=receipt=>verify(null,Buffer.from(JSON.stringify(receipt.body)),policyKeys.publicKey,receipt.signature)?receipt.body:null;
 const grant=req=>{
  const review=req.scope==="appeal:review",read=req.scope==="moderation:read";
  if(!modActive&&req.actor===mod||!(read?[mod,reviewer].includes(req.actor):review?req.actor===reviewer:req.actor===mod))return null;
  return open(seal({authorized:true,actorRef:req.actor,reportId:req.reportId,targetType:req.targetType,targetId:req.targetId,action:req.action,reasonCommitment:createHash("sha256").update(JSON.stringify(req.reason??"")).digest("hex"),version:req.version,appealId:req.appealId,audience:req.audience,scope:req.scope,policyRef:"qualification-policy",appealWindowMs:86400000,expiresAt:Date.now()+60000}));
 };
 const auth=createAuthorization420(config,{wallet:{async verifyOwnerAuthorization(p,m){
  const a=accounts.get(p.account);if(!a||p.expiresAt<=Date.now()||Object.entries(a.identity).some(([k,v])=>k!=="owner"&&p[k]!==v))return null;
  const msg=walletMessage420(config,p,m),sig=Buffer.from(p.signature.slice(2,130),"hex");
  if(!verify("sha256",Buffer.from(msg.slice(2),"hex"),{key:a.keys.publicKey,dsaEncoding:"ieee-p1363"},sig))return null;
  return {actorRef:p.account,authorized:true,audience:config.serviceId,materialDigest:m,authorizationRef:"wallet:"+msg.slice(2),expiresAt:p.expiresAt,sourceCheckpoint:H("finalized")};
 }},identity:{credentialPredicate:denied}},{listenerKey:key});
 const authorities={wallet:{verifySession:auth.verifySession,verifyCommunitySession:auth.verifyCommunitySession},creative:{verifyAuthorization:yes},provider:{verifyResult:()=>false},identity:{verifyEligibility:()=>({eligible:false})},replayStore:{consumeOnce:yes},rateStore:{consumeQuota:yes},communitySource:source,chartRecording:()=>null,chartCreator:()=>null,awardDomain:new AwardsDomain420({authority:yes}),awardSource:()=>null,awardAuthorize:yes,abuse:{verifyAction:yes},playback:{verifyQualifiedPlay:yes},checkpoint:{verifyFinalized:yes},crossService:{verifySource:yes,authorizePrivate:yes},moderation:{strictSources:true,allowCommunityEvent:()=>externalAllowed,authorizeCommunityDecision:grant,authorizeCommunityReview:grant}};
 const surfaces=createProductionSurfaces420(authorities);
 const creativeKernel=Object.fromEntries(["selectOrCreateProfile","registerWork","proposeCredits","finalizeSplit","activateWork","registerRecording","activateRecording","publishMedia","createRelease","addTrack","publishRelease"].map(k=>[k,denied]));
 const dependencies={privateStorage:{get:denied,put:denied,delete:denied,has:()=>false},creativeKernel,checkReady:async()=>true,resolveGenerationProvider:denied,preparePublication:denied,resolveChartCheckpoint:denied,observeExternalEffect:async()=>null,verifyExternalEffect:async()=>false};
 await migrateRuntime420({pool,config,key});const r1=createPostgresDomainRuntime420({pool,config,key,dependencies}),r2=createPostgresDomainRuntime420({pool:otherPool,config,key,dependencies});
 let selected=r1;
 const bindings={mode:"production",authorities,authenticate:auth.authenticate,assertActor:auth.assertActor,registry:{resolve:async x=>({...x,ref:"hz",active:true})},checkDependencies:async c=>selected.checkReady(c),composeDomains:async()=>{const result={};for(const [d,o] of routeTable){result[d]??={};result[d][o]=x=>composeProductionDomains420({config,runtime:selected,surfaces,assertActor:auth.assertActor})[d][o](x)}return result},playback:{authenticate:async()=>null,resolvePublished:yes,loadSource:yes,openAttestation:yes,closeAttestation:yes,terminateAttestation:yes},workers:Object.fromEntries(["generationReconcile","playbackReconcile","projectionReconcile","retentionSweep"].map(k=>[k,async()=>{}])),close:async()=>{}};
 const host=await createHost420(config,bindings,{workerIntervalMs:300000}),origin="http://127.0.0.1:"+(await host.start()).port;
 function signedProof(actor,message){return "0x"+sign("sha256",Buffer.from(message.slice(2),"hex"),{key:accounts.get(actor).keys.privateKey,dsaEncoding:"ieee-p1363"}).toString("hex")+"1b"}
 async function send(actor,op,resourceRef,payload={},opts={}){
  const mutation=routeTable.find(([d,o])=>d==="community"&&o===op)[3],body={schemaVersion:1,requestId:randomUUID(),domain:"community",operation:op,resourceRef,payload,chainId:config.chainId,networkId:config.networkId,...(actor?{actorRef:actor}:{}),...(mutation?{idempotencyKey:opts.key??randomUUID()}:{}),...(opts.rev?{expectedRevision:String(opts.rev)}:{})};
  const headers={"Content-Type":"application/json"};
  if(actor){const id=accounts.get(actor).identity,{owner,...context}=id,proof={...context,expiresAt:Date.now()+60000},msg=walletMessage420(config,proof,sessionDigest420(config,authorizationDigest(body,config),"community:"+op));headers.Authorization="Bearer "+encodeOwnerSession420({...proof,signature:signedProof(actor,msg)});}
  if(opts.tamper)body.payload=opts.tamper;
  const response=await fetch(origin+"/v1/community/"+op,{method:"POST",headers,body:JSON.stringify(body)}),out=await response.json();assert.equal(response.status,opts.status??200,JSON.stringify(out));return out.data;
 }
 return {config,origin,pool,r1,r2,surfaces,source,recs,accounts,send,signedProof,restart:()=>{selected=r2},revokeModerator:()=>{modActive=false},external:v=>{externalAllowed=v},async close(){await host.stop();await otherPool.end();await pool.end()}};
}
test("R12 real PostgreSQL and authenticated HTTP community, privacy, moderation, appeals and projections", {timeout:120000},async()=>{
 const f=await fixture(),s=f.send;
 try{
  await s(alice,"follow","101",{enabled:true},{key:"follow"});
  await s(alice,"follow","101",{enabled:true},{key:"follow"});
  await s(alice,"follow","101",{enabled:false},{key:"follow",status:409});
  await s(alice,"favorite","201",{enabled:true});
  await s(alice,"favorite","203",{enabled:true},{status:404});
  await s(alice,"follow","101",{enabled:true},{tamper:{enabled:false},status:403});
  const p=await s(alice,"createPlaylist",alice,{id:"playlist",title:"private-title",visibility:"PRIVATE"},{key:"create"});
  await s(bob,"createPlaylist",alice,{id:"forged",title:"forged",visibility:"PUBLIC"},{status:403});
  await s(null,"readPlaylist",p.id,{viaDirectLink:true},{status:404});
  await s(bob,"readPlaylist",p.id,{viaDirectLink:true},{status:404});
  await s(bob,"addItem",p.id,{recordingId:"201",itemId:"forged"},{rev:1,status:403});
  let a=await s(alice,"addItem",p.id,{recordingId:"201",itemId:"one"},{rev:1});
  await s(alice,"addItem",p.id,{recordingId:"204",itemId:"stale"},{rev:1,status:409});
  a=await s(alice,"addItem",p.id,{recordingId:"202",itemId:"two"},{rev:a.revision});
  a=await s(alice,"addItem",p.id,{recordingId:"204",itemId:"three"},{rev:a.revision});
  a=await s(alice,"reorderPlaylist",p.id,{itemIds:["three","two","one"]},{rev:a.revision});
  assert.deepEqual(a.items.map(x=>x.id),["three","two","one"]);
  a=await s(alice,"updatePlaylist",p.id,{visibility:"UNLISTED"},{rev:a.revision});
  assert.equal((await s(null,"discover","catalog")).length,0);
  await s(null,"readPlaylist",p.id,{},{status:404});
  assert.equal((await s(null,"readPlaylist",p.id,{viaDirectLink:true})).items.length,3);
  a=await s(alice,"updatePlaylist",p.id,{visibility:"PUBLIC",title:"public-title"},{rev:a.revision});
  assert.deepEqual((await s(null,"readPlaylist",p.id,{viaDirectLink:true})).items.map(x=>x.id),["three","one"]);
  assert.equal((await s(null,"discover","catalog")).length,1);
  await s(alice,"share","202",{shareId:"unlisted-share"});
  assert.equal((await s(null,"readShare","unlisted-share")).recordingId,"202");
  assert.ok(!(await s(null,"activity","catalog")).some(x=>x.id==="unlisted-share"||x.type==="FAVORITE"));
  await s(alice,"share","203",{shareId:"private-share"},{status:404});
  await s(alice,"setPreferences",alice,{follows:true,favorites:true,playlists:true});
  assert.ok((await s(alice,"notifications",alice)).some(x=>x.type==="FAVORITE"));
  assert.deepEqual(await s(carol,"notifications",carol),[]);
  await s(carol,"accountState",alice,{},{status:403});
  f.restart();
  assert.equal((await s(alice,"accountState",alice)).follows.length,1);
  assert.equal((await s(alice,"accountState",alice)).favorites.length,1);
  assert.deepEqual((await s(alice,"readPlaylist",p.id)).items.map(x=>x.id),["three","two","one"]);
  await s(alice,"mute",bob,{enabled:true});
  assert.equal((await s(alice,"notifications",alice)).some(x=>x.type==="FOLLOW"||x.type==="FAVORITE"),false);
  assert.equal((await s(carol,"activity","catalog")).some(x=>x.type==="FOLLOW"),true);
  await s(alice,"mute",bob,{enabled:false});
  await s(bob,"block",alice,{enabled:true});
  await s(bob,"readPlaylist",p.id,{viaDirectLink:true},{status:404});
  await s(alice,"favorite","204",{enabled:true},{status:404});
  assert.equal((await s(null,"activity","catalog")).some(x=>x.type==="FOLLOW"),false);
  await s(bob,"block",alice,{enabled:false});
  const pub=await f.r2.withCommunityProjection(f.surfaces,policy=>policy.read(null));
  const e=pub.activity.find(x=>x.type==="FOLLOW"),event={id:"event",objectId:e.sourceId,type:"FOLLOW_ACTIVITY",creatorId:"101",sourceRevision:e.sourceRevision,sourceCheckpoint:"cp",at:1,visibility:"PUBLIC",finalized:true,sourceReady:true};
  const project=()=>f.r2.withCommunityProjection(f.surfaces,policy=>{const c=f.surfaces.createCrossService({communityProjection:policy.allow});c.ingest(event);return c.rebuild({checkpoint:"cp"})});
  assert.equal((await project()).publicAnalytics.community.activities,1);
  const r=await s(alice,"report","case",{targetType:"RECORDING",targetId:"201",reason:"private report allegation"});
  assert.equal(r.status,"OPEN");assert.equal(r.subjectRef,undefined);
  await s(carol,"readReport","case",{},{status:404});
  await s(alice,"moderate","case",{action:"HIDE",reason:"forged self decision"},{rev:1,status:403});
  await s(carol,"moderate","case",{action:"HIDE",reason:"forged moderator"},{rev:1,status:403});
  assert.equal((await s(mod,"reviewReport","case")).actor,alice);
  const decision=await s(mod,"moderate","case",{action:"HIDE",reason:"qualified case decision"},{rev:1,key:"hide"});
  assert.equal(decision.status,"DECIDED");
  assert.equal((await s(null,"readPlaylist",p.id,{viaDirectLink:true})).items.some(x=>x.recordingId==="201"),false);
  assert.equal((await s(alice,"accountState",alice)).favorites.length,0);
  await s(alice,"favorite","201",{enabled:true},{status:404});
  const subject=await s(bob,"readReport","case");assert.equal(subject.actor,undefined);assert.equal(subject.reason,undefined);
  await s(alice,"appeal","case",{decisionId:decision.decisions[0].id,reason:"not the subject"},{rev:2,status:404});
  const ap=await s(bob,"appeal","case",{decisionId:decision.decisions[0].id,reason:"appeal review request"},{rev:2});
  assert.equal(ap.status,"APPEALED");
  await s(mod,"moderate","case",{action:"RESTORE",reason:"same moderator",appealId:ap.appeals[0].id},{rev:3,status:403});
  const restored=await s(reviewer,"moderate","case",{action:"RESTORE",reason:"independent review",appealId:ap.appeals[0].id},{rev:3});
  assert.equal(restored.status,"RESTORED");assert.equal(restored.decisions.length,2);
  assert.equal((await s(alice,"accountState",alice)).favorites.length,1);
  f.revokeModerator();
  await s(mod,"moderate","case",{action:"HIDE",reason:"qualified case decision"},{rev:1,key:"hide",status:404});
  f.recs.get("201").rightsBlocked=true;
  assert.equal((await s(null,"readPlaylist",p.id)).items.some(x=>x.recordingId==="201"),false);
  f.external(false);assert.equal((await s(null,"discover","catalog")).length,0);assert.equal((await project()).publicAnalytics.community.activities,0);f.external(true);
  await s(alice,"follow","101",{enabled:false});
  assert.equal((await project()).publicAnalytics.community.activities,0);
  a=await s(alice,"readPlaylist",p.id);
  a=await s(alice,"removeItem",p.id,{itemId:"two"},{rev:a.revision});
  await s(alice,"deletePlaylist",p.id,{},{rev:a.revision});
  await s(null,"readPlaylist",p.id,{},{status:404});
  await s(alice,"createPlaylist",alice,{id:"playlist",title:"private-title",visibility:"PRIVATE"},{key:"create",status:404});
  assert.equal((await s(null,"discover","catalog")).length,0);
  const rows=await f.pool.query("SELECT payload FROM hz_runtime_record WHERE collection LIKE 'community.%'");assert.ok(rows.rowCount>0);for(const row of rows.rows)assert.equal(row.payload.includes(Buffer.from("private report allegation")),false);
  console.log("R12 persistent account-scoped writes, visibility, moderation/appeals and current projection policy verified");
 }finally{await f.close()}
});
test("R12 authenticated Chromium community controls and disconnect privacy", {timeout:120000},async()=>{
 const {chromium}=await import("playwright"),f=await fixture();let web,browser;
 try{
  let origin;const files=new Set(["index.html","styles.css","app.js","420hz-logo.svg","favicon.svg","private-studio.mjs","community-studio.mjs","workspace-client.mjs","presentation-studio.mjs","charts-studio.mjs"]);
  const headers=(await readFile(new URL("../../web/_headers",import.meta.url),"utf8")).split("\n").find(x=>x.trim().startsWith("Content-Security-Policy:")).trim().slice("Content-Security-Policy:".length).trim();
  web=createServer(async(req,res)=>{try{
   if(req.url.startsWith("/v1/")){const chunks=[];for await(const c of req)chunks.push(c);const r=await fetch(f.origin+req.url,{method:req.method,headers:{"content-type":"application/json",...(req.headers.authorization?{authorization:req.headers.authorization}:{})},body:Buffer.concat(chunks)});res.writeHead(r.status,{"content-type":"application/json","cache-control":"no-store"});res.end(Buffer.from(await r.arrayBuffer()));return}
   const file=req.url==="/"?"index.html":req.url.slice(1);if(file==="runtime-config.js"){res.writeHead(200,{"content-type":"text/javascript"});res.end("window.HZ420_CONFIG="+JSON.stringify({qualification:true,serviceOrigin:origin,chainId:f.config.chainId,networkId:f.config.networkId,serviceId:f.config.serviceId})+";");return}
   if(!files.has(file)){res.writeHead(404);res.end();return}
   res.writeHead(200,{"content-type":file.endsWith(".html")?"text/html":file.endsWith(".css")?"text/css":file.endsWith(".svg")?"image/svg+xml":"text/javascript","content-security-policy":headers});res.end(await readFile(new URL("../../web/"+file,import.meta.url)));
  }catch{res.writeHead(503);res.end()}});
  origin=await start(web);browser=await chromium.launch({headless:true});
  async function page(actor,size){const context=await browser.newContext({viewport:size}),p=await context.newPage();await p.exposeFunction("ownerSign",({message})=>f.signedProof(actor,message));await p.addInitScript(identity=>{window.HZ420_WALLET={connect:async()=>identity,signMessage:async x=>window.ownerSign(x)}},f.accounts.get(actor).identity);await p.goto(origin);return {context,p}}
  const first=await page(alice,{width:1440,height:900}),p=first.p;
  await p.locator("#communityConnect").click();await p.waitForFunction(()=>document.querySelector("#communityStatus").textContent==="Verified account community refreshed.");
  await p.locator("#communityCreator").fill("101");await p.locator("#communityFollow").click();await p.waitForFunction(()=>JSON.parse(document.querySelector("#communityPrivate").textContent).follows.length===1);
  await p.locator("#communityRecording").fill("201");await p.locator("#communityFavorite").click();await p.waitForFunction(()=>JSON.parse(document.querySelector("#communityPrivate").textContent).favorites.length===1);
  await p.locator("#communityPlaylistTitle").fill("private browser playlist");await p.locator("#communityCreatePlaylist").click();await p.waitForFunction(()=>document.querySelector("#communityRevision").textContent==="Revision 1");const id=await p.locator("#communityPlaylistId").inputValue();
  const addResponse=p.waitForResponse(r=>r.url().endsWith("/v1/community/addItem"));await p.locator("#communityAddItem").click();const added=await (await addResponse).json();assert.equal(added.status,"OK",JSON.stringify(added));assert.equal(added.data.revision,2);await p.waitForFunction(()=>document.querySelector("#communityRevision").textContent==="Revision 2");
  assert.ok((await p.locator("#communityItems").textContent()).includes("201"));
  await p.locator("#communityVisibility").selectOption("UNLISTED");await p.locator("#communityUpdatePlaylist").click();await p.waitForFunction(()=>document.querySelector("#communityRevision").textContent==="Revision 3");
  await p.locator("#accountConnect").click();await p.waitForFunction(()=>document.querySelector("#accountStatus").textContent.startsWith("Verified Wallet connected"));await p.locator("#accountDisconnect").click();assert.equal(await p.locator("#communityOwner").isHidden(),true);assert.equal(await p.locator("#communityPrivate").textContent(),"");assert.equal(await p.locator("#communityPlaylistTitle").inputValue(),"");
  await first.context.close();
  f.restart();const mobile=await page(alice,{width:390,height:844}),m=mobile.p;await m.locator("#communityConnect").click();await m.waitForFunction(()=>document.querySelector("#communityStatus").textContent==="Verified account community refreshed.");
  assert.ok((await m.locator("#communityPrivate").textContent()).includes(id));await m.locator("#communityPlaylistId").fill(id);await m.locator("#communityOpenPlaylist").click();await m.waitForFunction(()=>document.querySelector("#communityRevision").textContent==="Revision 3");
  await m.locator("#communityDisconnect").click();await m.locator("#communityDirectId").fill(id);await m.locator("#communityDirectPlaylist").click();await m.waitForFunction(()=>document.querySelector("#communityDirectResult").textContent.includes("private browser playlist"));assert.equal(await m.locator("#communityOwner").isHidden(),true);assert.equal(await m.evaluate(()=>Object.keys(localStorage).length+Object.keys(sessionStorage).length),0);
  assert.equal(await m.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true);
  await mobile.context.close();console.log("R12 desktop/mobile authenticated community and anonymous unlisted reference privacy verified");
 }finally{if(browser)await browser.close();if(web)await stop(web);await f.close()}
});
