import test from "node:test";
import assert from "node:assert/strict";
import {createServer} from "node:http";
import {readFile} from "node:fs/promises";
import {createHash} from "node:crypto";
import {chromium} from "playwright";
import {canonicalChartView420} from "../../generate/src/charts.js";
const hash=x=>createHash("sha256").update(JSON.stringify(x)).digest("hex");
test("R13 desktop/mobile chart and discovery UI, checkpoint display and stale clearing",{timeout:90000},async()=>{
 const checkpoint="0x"+hash("finalized"),asOf=30*86400000,record={id:"101",creatorId:"201",status:"PUBLISHED",visibility:"PUBLIC",publishedAt:asOf-10000,genre:"rock",mood:"dark"},batch={policyVersion:"2",checkpoint,asOf,records:[record],artists:[{id:"201",status:"ACTIVE",visibility:"PUBLIC"}],events:[{id:"session",recordingId:"101",signal:"QUALIFIED_PLAY",at:asOf-1000,checkpoint,listenerToken:"test-listener",public:true,fixture:false}]};
 batch.inputCommitment=hash([batch.policyVersion,batch.checkpoint,batch.asOf,batch.records,batch.artists,batch.events]);
 const view=canonicalChartView420(batch),headers=(await readFile(new URL("../../web/_headers",import.meta.url),"utf8")).split("\n").find(x=>x.trim().startsWith("Content-Security-Policy:")).trim().slice("Content-Security-Policy:".length).trim();
 let stale=false,browser,origin;const calls=[],files=new Set(["index.html","styles.css","app.js","420hz-logo.svg","favicon.svg","private-studio.mjs","community-studio.mjs","workspace-client.mjs","charts-studio.mjs","presentation-studio.mjs"]);
 const server=createServer(async(req,res)=>{try{
  if(req.url.startsWith("/v1/charts/")){const chunks=[];for await(const c of req)chunks.push(c);const i=JSON.parse(Buffer.concat(chunks));assert.equal(req.headers.authorization,undefined);calls.push(i);res.writeHead(stale?503:200,{"content-type":"application/json","cache-control":"no-store"});const data=stale?null:i.operation==="snapshot"?view.snapshot(i.payload):view.discover(i.payload);res.end(JSON.stringify({schemaVersion:1,requestId:i.requestId,status:stale?"FAILED":"OK",source:"420hz:charts",sourceVersion:"1",sourceCheckpoint:checkpoint,data}));return}
  const file=req.url==="/"?"index.html":req.url.slice(1);if(file==="runtime-config.js"){res.writeHead(200,{"content-type":"text/javascript"});res.end("window.HZ420_CONFIG="+JSON.stringify({qualification:true,serviceOrigin:origin,chainId:31337,networkId:"qualification",serviceId:"0x"+hash("service")})+";");return}
  if(!files.has(file)){res.writeHead(404);res.end();return}
  res.writeHead(200,{"content-type":file.endsWith(".html")?"text/html":file.endsWith(".css")?"text/css":file.endsWith(".svg")?"image/svg+xml":"text/javascript","content-security-policy":headers});res.end(await readFile(new URL("../../web/"+file,import.meta.url)));
 }catch{if(!res.headersSent)res.writeHead(503);res.end()}});
 await new Promise(resolve=>server.listen(0,"127.0.0.1",resolve));origin="http://127.0.0.1:"+server.address().port;
 try{browser=await chromium.launch({headless:true});
  for(const viewport of [{width:1440,height:900},{width:390,height:844}]){
   const context=await browser.newContext({viewport}),p=await context.newPage();stale=false;await p.goto(origin);
   await p.locator("#chartPeriod").selectOption("ALL_TIME");await p.locator("#chartRefresh").click();await p.waitForFunction(()=>document.querySelector("#chartStatus").textContent==="Finalized chart loaded.");
   assert.ok((await p.locator("#chartRows").textContent()).includes("Recording 101 — score 2"));assert.ok((await p.locator("#chartContext").textContent()).includes(checkpoint));assert.ok((await p.locator("#chartContext").textContent()).includes("Policy V2"));
   await p.locator("#chartFamily").selectOption("TOP_ARTISTS");assert.equal(await p.locator("#chartRows").textContent(),"");await p.locator("#chartRefresh").click();await p.waitForFunction(()=>document.querySelector("#chartRows").textContent.includes("Artist 201"));
   await p.locator("#chartFamily").selectOption("COMMUNITY_FAVORITES");await p.locator("#chartRefresh").click();await p.waitForFunction(()=>document.querySelector("#chartStatus").textContent==="Community favorite scoring is not enabled.");
   await p.locator("#chartGenre").fill("rock");await p.locator("#chartDiscover").click();await p.waitForFunction(()=>document.querySelector("#chartDiscoveryRows").textContent.includes("Recording 101"));
   stale=true;await p.locator("#chartDiscover").click();await p.waitForFunction(()=>document.querySelector("#chartDiscoveryStatus").textContent.startsWith("Discovery unavailable"));assert.equal(await p.locator("#chartDiscoveryRows").textContent(),"");
   await p.locator("#chartFamily").selectOption("TOP_RECORDINGS");await p.locator("#chartRefresh").click();await p.waitForFunction(()=>document.querySelector("#chartStatus").textContent.startsWith("Chart unavailable"));assert.equal(await p.locator("#chartRows").textContent(),"");assert.equal(await p.locator("#chartContext").textContent(),"");
   assert.equal(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true);await context.close();
  }
  assert.ok(calls.every(i=>i.actorRef===undefined&&i.idempotencyKey===undefined));console.log("R13 desktop/mobile finalized chart presentation and stale discovery fail-close verified");
 }finally{if(browser)await browser.close();await new Promise(resolve=>server.close(resolve))}
});
