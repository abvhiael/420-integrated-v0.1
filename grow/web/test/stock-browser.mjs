// Browser-level, dependency-free Chromium acceptance for 420Grow's private mobile UX.
// Requires a real installed Chromium/Chrome binary. Missing browser is a FAILURE.
import assert from "node:assert/strict";
import {createServer} from "node:https";
import {readFileSync,existsSync,mkdtempSync,rmSync} from "node:fs";
import {join,resolve,dirname} from "node:path";
import {tmpdir} from "node:os";
import {spawn,execFileSync} from "node:child_process";
import {fileURLToPath} from "node:url";
import {once} from "node:events";
const root=resolve(dirname(fileURLToPath(import.meta.url)),"..");
const temp=mkdtempSync(join(tmpdir(),"grow-chrome-"));
const validForMs=300000;
let revoked=false, owner=true, submitted=null, historyQuery=null;
const binary=[process.env.CHROME,"/usr/bin/google-chrome","/usr/bin/chromium","/usr/bin/chromium-browser"]
 .filter(Boolean).find(existsSync);
assert.ok(binary,"Chromium/Chrome is required for mobile browser qualification");
execFileSync("openssl",["req","-x509","-newkey","rsa:2048","-nodes","-days","1",
 "-subj","/CN=localhost","-keyout",join(temp,"key.pem"),"-out",join(temp,"cert.pem")],{stdio:"ignore"});
const tls={key:readFileSync(join(temp,"key.pem")),cert:readFileSync(join(temp,"cert.pem"))};
let port;
const server=createServer(tls,(req,res)=>{
 const url=new URL(req.url,"https://localhost:"+port);
 res.setHeader("Cache-Control","no-store");
 res.setHeader("X-Content-Type-Options","nosniff");
 if(url.pathname==="/runtime-config.js"){
  res.setHeader("Content-Type","application/javascript");
  res.end('window.GROW420_PRIVATE_CONFIG={enabled:true,privateApiBaseUrl:"https://localhost:'+port+'/"};window.GROW420_CONFIG={enabled:false};');
  return;
 }
 if(url.pathname==="/v1/private/login"&&req.method==="POST"){
  revoked=false;res.writeHead(204);res.end();return;
 }
 if(url.pathname==="/v1/private/logout"&&req.method==="POST"){
  revoked=true;res.writeHead(204);res.end();return;
 }
 if(url.pathname==="/v1/private/session"){
  if(revoked){res.writeHead(401);res.end();return;}
  res.setHeader("Content-Type","application/json");
  res.end(JSON.stringify({version:"grow-private-v1",authenticated:true,tenantId:"tenant-a",
   subjectId:"operator",sections:["harvests","inventory"],actions:owner?["harvests.record","harvests.plan","harvests.export","inventory.create","inventory.adjust","inventory.transfer","inventory.export"]:[],
   csrf:"a".repeat(64),expiresAt:new Date(Date.now()+validForMs).toISOString()}));
  return;
 }
 if(url.pathname.startsWith("/v1/private/dashboard/")){
  const section=url.pathname.split("/").at(-1);
  if(url.search)historyQuery=Object.fromEntries(url.searchParams);
  res.setHeader("Content-Type","application/json");
  res.end(JSON.stringify({version:"grow-private-v1",tenantId:"tenant-a",section,items:[
   {id:"record",title:"<img src=x onerror=alert(1)>",summary:section==="harvests"?"Observed dry harvest | Plant: p | Lot: l":"Lot: l | Harvest: h | Reconciled balance",detail:"<script>invalid</script>",tenantId:"tenant-a",state:"OBSERVED"}
  ]}));
  return;
 }
 if(url.pathname.startsWith("/v1/private/action/")&&req.method==="POST"){
  if(!owner||req.headers["x-csrf-token"]!=="a".repeat(64)){res.writeHead(403);res.end();return;}
  let body="";req.on("data",chunk=>body+=chunk);req.on("end",()=>{submitted=JSON.parse(body);res.writeHead(204);res.end();});return;
 }
 const assets={"/workspace.html":"text/html","/workspace.js":"application/javascript",
  "/workspace.css":"text/css","/styles.css":"text/css"};
 if(assets[url.pathname]){
  res.setHeader("Content-Type",assets[url.pathname]);
  res.end(readFileSync(join(root,url.pathname.slice(1))));return;
 }
 res.writeHead(404);res.end();
});
server.listen(0,"127.0.0.1");await once(server,"listening");port=server.address().port;
const proc=spawn(binary,["--headless=new","--no-sandbox","--disable-dev-shm-usage",
 "--disable-gpu","--ignore-certificate-errors","--remote-debugging-port=0",
 "--remote-allow-origins=*","--user-data-dir="+join(temp,"chrome"),"about:blank"],{stdio:"ignore"});
const active=join(temp,"chrome","DevToolsActivePort");
const pause=ms=>new Promise(resolve=>setTimeout(resolve,ms));
async function awaitValue(fn,ms=15000){
 const stop=Date.now()+ms;
 while(Date.now()<stop){const v=await fn();if(v)return v;await pause(120)}
 throw Error("Chromium browser condition timed out");
}
let ws;
try{
 await awaitValue(()=>existsSync(active));
 const [debugPort,debugPath]=readFileSync(active,"utf8").trim().split("\n");
 ws=new WebSocket("ws://127.0.0.1:"+debugPort+debugPath);
 await new Promise((resolve,reject)=>{ws.onopen=resolve;ws.onerror=reject;});
 let serial=0;const pending=new Map();
 ws.onmessage=ev=>{
  const msg=JSON.parse(ev.data);
  if(!msg.id)return;
  const p=pending.get(msg.id);
  if(!p)return;
  pending.delete(msg.id);
  if(msg.error)p.reject(Error(JSON.stringify(msg.error)));else p.resolve(msg.result);
 };
 const send=(method,params={},sessionId)=>new Promise((resolve,reject)=>{
  const id=++serial;pending.set(id,{resolve,reject});
  ws.send(JSON.stringify({id,method,params,...(sessionId?{sessionId}:{})}));
 });
 const target=await send("Target.createTarget",{url:"about:blank"});
 const connection=await send("Target.attachToTarget",{targetId:target.targetId,flatten:true});
 const sid=connection.sessionId;
 const command=(method,params={})=>send(method,params,sid);
 await command("Runtime.enable");
 await command("Page.enable");
 await command("Emulation.setDeviceMetricsOverride",{width:390,height:844,deviceScaleFactor:1,mobile:true});
 await command("Page.navigate",{url:"https://localhost:"+port+"/workspace.html"});
 const evaluate=async expression=>{
  const answer=await command("Runtime.evaluate",{expression,returnByValue:true,awaitPromise:true});
  if(answer.exceptionDetails)throw Error(JSON.stringify(answer.exceptionDetails));
  return answer.result.value;
 };
 await awaitValue(async()=>await evaluate('document.querySelector("#workspace-status")?.textContent.includes("authorized records")'));
 let state=await evaluate(`({
  width:document.documentElement.scrollWidth,viewport:innerWidth,
  forms:document.querySelectorAll(".workspace-action").length,
  records:document.querySelectorAll(".workspace-card").length,
  images:document.querySelectorAll("#workspace img").length,
  labeled:[...document.querySelectorAll(".workspace-action input,.workspace-action select")].every(x=>x.closest("label"))
 })`);
 assert.equal(state.forms,4);assert.equal(state.records,1);assert.equal(state.images,0);assert.ok(state.labeled&&state.width<=state.viewport+2);
 const clickNav=section=>evaluate('[...document.querySelectorAll("#workspace-nav button")].find(x=>x.textContent==='+JSON.stringify(section)+').click()');
 await evaluate(`(()=>{for(const [field,value] of Object.entries({facilityId:"f",zoneId:"z",sourceId:"p",amount:"42.125",occurredAt:"2026-12-26T12:00"})){document.getElementById("grow-harvests-record-"+field).value=value;}document.getElementById("grow-harvests-record-amount").form.requestSubmit();return true})()`);
 await awaitValue(()=>submitted);assert.equal(submitted.operation,"record");assert.equal(submitted.amount,42.125);
 await awaitValue(async()=>await evaluate('document.querySelector("#workspace-status")?.textContent.includes("authorized records")&&document.querySelector(".workspace-action")!==null&&![...document.querySelectorAll(".workspace-action button[type=submit]")].some(b=>b.disabled)'));
 submitted=null;
 await evaluate(`(()=>{for(const [field,value] of Object.entries({facilityId:"f",zoneId:"z",sourceId:"p",from:"2026-12-27T12:00",to:"2026-12-28T12:00"})){document.getElementById("grow-harvests-plan-"+field).value=value;}document.getElementById("grow-harvests-plan-from").form.requestSubmit();return true})()`);
 await awaitValue(()=>submitted);assert.equal(submitted.operation,"plan");assert.equal(submitted.from,await evaluate('new Date("2026-12-27T12:00").toISOString()'));
 await awaitValue(async()=>await evaluate('document.querySelector("#workspace-status")?.textContent.includes("authorized records")&&document.querySelector(".workspace-action")!==null&&![...document.querySelectorAll(".workspace-action button[type=submit]")].some(b=>b.disabled)'));
 await evaluate(`(()=>{const form=[...document.querySelectorAll("form")].find(x=>x.textContent.includes("Apply filter"));for(const [field,value] of Object.entries({facilityId:"f",zoneId:"z",kind:"analytics",from:"2026-12-25T00:00",to:"2026-12-27T00:00"})){form.elements.namedItem(field).value=value;}form.requestSubmit();return true})()`);
 await awaitValue(()=>historyQuery);assert.equal(historyQuery.kind,"analytics");
 await awaitValue(async()=>await evaluate('document.querySelector("#workspace-status")?.textContent.includes("authorized records")&&document.querySelector(".workspace-action")!==null&&![...document.querySelectorAll(".workspace-action button[type=submit]")].some(b=>b.disabled)'));
 await clickNav("inventory");
 await awaitValue(async()=>await evaluate('document.getElementById("grow-inventory-transfer-destinationId")!==null'));
 assert.equal(await evaluate('document.querySelectorAll(".workspace-action").length'),5);
 assert.equal(await evaluate('[...document.getElementById("grow-inventory-create-kind").options].some(x=>x.value==="HARVEST")'),false);
 submitted=null;
 await evaluate(`(()=>{for(const [field,value] of Object.entries({facilityId:"f",zoneId:"z",sourceId:"l1",destinationFacilityId:"f",destinationZoneId:"z",destinationId:"l2",amount:"2",reason:"custody"})){document.getElementById("grow-inventory-transfer-"+field).value=value;}document.getElementById("grow-inventory-transfer-amount").form.requestSubmit();return true})()`);
 await awaitValue(()=>submitted);assert.equal(submitted.operation,"transfer");assert.equal(submitted.destinationId,"l2");assert.equal(submitted.amount,2);
 await awaitValue(async()=>await evaluate('document.querySelector("#workspace-status")?.textContent.includes("authorized records")&&document.querySelector(".workspace-action")!==null&&![...document.querySelectorAll(".workspace-action button[type=submit]")].some(b=>b.disabled)'));
 historyQuery=null;
 await evaluate(`(()=>{const form=[...document.querySelectorAll("form")].find(x=>x.textContent.includes("Apply filter"));for(const [field,value] of Object.entries({facilityId:"f",zoneId:"z",lotId:"l"})){form.elements.namedItem(field).value=value;}form.requestSubmit();return true})()`);
 await awaitValue(()=>historyQuery);assert.equal(historyQuery.lotId,"l");
 await command("Emulation.setDeviceMetricsOverride",{width:1280,height:800,deviceScaleFactor:1,mobile:false});
 await pause(200);assert.ok(await evaluate("document.documentElement.scrollWidth<=innerWidth+2"));
 owner=false;
 await command("Page.navigate",{url:"https://localhost:"+port+"/workspace.html?reviewer=1"});
 await awaitValue(async()=>await evaluate('document.querySelector("#workspace-status")?.textContent.includes("authorized records")'));
 assert.equal(await evaluate('document.querySelectorAll(".workspace-action").length'),1);
 assert.equal(await evaluate('document.getElementById("grow-harvests-record-amount")===null'),true);
 console.log("GROW-R08 Chromium harvest record, planning, forecast filters, paired custody, trace, role gate and responsive layout PASS");
}finally{
 if(ws&&ws.readyState===WebSocket.OPEN)ws.close();
 proc.kill("SIGKILL");server.close();rmSync(temp,{recursive:true,force:true});
}
