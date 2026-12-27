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
let revoked=false, owner=true, submitted=null, historyQuery=null, failRead=false;
const facility='aaaaaaaa-3333-4333-8333-333333333333',zone='aaaaaaaa-4444-4444-8444-444444444444';
const plantId=i=>'aaaaaaaa-6666-4666-8666-'+String(i).padStart(12,'0');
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
   subjectId:"operator",role:owner?"OWNER":"REVIEWER",facilityId:owner?"":facility,zoneId:owner?"":zone,sections:["plants","plant_history","lineage","environment","inventory","advice","notifications"],actions:owner?["plants.create","plants.transition","plants.link","advice.consent","advice.withdraw","advice.submit","notifications.opt_in","notifications.opt_out","notifications.queue"]:["inventory.export"],
   csrf:"a".repeat(64),expiresAt:new Date(Date.now()+validForMs).toISOString()}));
  return;
 }
 if(url.pathname.startsWith("/v1/private/dashboard/")){
  const section=url.pathname.split("/").at(-1);
  historyQuery=Object.fromEntries(url.searchParams);
  if(revoked){res.writeHead(401);res.end();return;}
  if(failRead){res.writeHead(503);res.end();return;}
  const pageSize=Number(url.searchParams.get("pageSize")||50),after=url.searchParams.get("after"),search=url.searchParams.get("search");
  let items=[],next="",mode="list";
  const item=(i,title,summary,state="FLOWERING",detail="")=>({id:plantId(i),title,summary,state,detail,tenantId:"tenant-a"});
  if(section==="plants"){
   const base=after?51:1;
   const indexes=search?search==="needle"?[123]:[]:Array.from({length:50},(_,i)=>base+i);
   items=indexes.map(i=>item(i,i===1?"<img src=x onerror=alert(1)>":"Commercial plant "+i,"Plant ID: "+plantId(i)+" | Facility: "+facility+" | Zone: "+zone+" | Revision: 3"));
   if(!after&&!search)next="page_2";
  }else if(section==="plant_history"||section==="lineage"){
   items=[item(200,"Historical record","Plant: "+(url.searchParams.get("plantId")||plantId(1)))];
  }else if(section==="environment"&&url.searchParams.get("kind")){
   mode="history";items=[1,2,3].map(i=>({...item(i,"Temperature",i+" C","SIGNED_OBSERVATION"),measurement:{value:20+i,unit:"C",at:"2026-12-26T01:0"+i+":00Z"}}));
  }else if(section==="advice")items=[item(300,"Human review required","Advice only","LOW","Explanation and limitations")];
  else if(section==="notifications")items=[item(400,"My notification preference","Facility: "+facility+" | Zone: "+zone,"OPTED_OUT")];
  res.setHeader("Content-Type","application/json");
  res.end(JSON.stringify({version:"grow-private-v1",tenantId:"tenant-a",section,items,page:{size:pageSize,mode,next}}));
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
 const ready=()=>awaitValue(async()=>await evaluate('document.querySelector("#workspace-status")?.textContent.includes("authorized records")&&!document.querySelector("#workspace").hasAttribute("aria-busy")'));
 const nav=section=>evaluate('[...document.querySelectorAll("#workspace-nav button")].find(x=>x.textContent==='+JSON.stringify(section)+').click()');
 const click=text=>evaluate('[...document.querySelectorAll("#workspace button")].find(x=>x.textContent==='+JSON.stringify(text)+').click()');
 await ready();
 for(const [width,height,mobile] of [[390,844,true],[768,1024,true],[1280,800,false]]){
  await command("Emulation.setDeviceMetricsOverride",{width,height,deviceScaleFactor:1,mobile});
  await pause(200);
  const state=await evaluate(`({width:document.documentElement.scrollWidth,viewport:innerWidth,cards:document.querySelectorAll(".workspace-card").length,
    labeled:[...document.querySelectorAll("#workspace input,#workspace select")].every(x=>x.closest("label")),
    xss:document.querySelectorAll("#workspace img, #workspace script").length,
    current:document.querySelector("#workspace-nav [aria-current=page]").textContent,
    target:[...document.querySelectorAll(".workspace-pagination button,.workspace-search button")].every(x=>x.getBoundingClientRect().height>=44)})`);
  assert.ok(state.width<=state.viewport+2&&state.labeled&&state.target,JSON.stringify(state));
  assert.equal(state.cards,50);assert.equal(state.current,"plants");assert.equal(state.xss,0);
  console.log("PASS viewport "+width+"x"+height);
 }
 await click("Next page");await ready();
 assert.equal(await evaluate('document.querySelector(".workspace-pagination span").textContent'),"Page 2");
 assert.equal(await evaluate('document.activeElement.id'),"workspace");
 await click("Previous page");await ready();
 assert.equal(await evaluate('document.querySelector(".workspace-pagination span").textContent'),"Page 1");
 await evaluate(`(()=>{const f=document.querySelector(".workspace-search");f.elements.search.value="needle";f.requestSubmit();return true})()`);
 await ready();assert.equal(await evaluate('document.querySelectorAll(".workspace-card").length'),1);
 assert.equal(historyQuery.search,"needle");
 await click("Plant history");await ready();assert.equal(historyQuery.plantId,plantId(123));
 assert.equal(await evaluate('document.querySelector("#workspace-nav [aria-current=page]").textContent'),"plant_history");
 await nav("environment");await ready();
 await evaluate(`(()=>{const f=[...document.querySelectorAll("form")].find(x=>x.textContent.includes("Apply filter"));for(const [key,value] of Object.entries({facilityId:"${facility}",zoneId:"${zone}",kind:"temperature",from:"2026-12-25T00:00",to:"2026-12-27T00:00"}))f.elements.namedItem(key).value=value;f.requestSubmit();return true})()`);
 await ready();assert.equal(await evaluate('document.querySelector(".workspace-chart svg").getAttribute("role")'),"img");
 assert.equal(await evaluate('document.querySelectorAll(".workspace-card").length'),3);
 await nav("advice");await ready();assert.ok(await evaluate('document.getElementById("grow-advice-submit-parentId")!==null'));
 await nav("notifications");await ready();assert.ok(await evaluate('document.getElementById("grow-notifications-queue-sourceId")!==null'));
 failRead=true;await evaluate('document.getElementById("workspace-refresh").click()');
 await awaitValue(async()=>await evaluate('document.querySelector("#workspace [role=alert]")!==null'));
 assert.equal(await evaluate('document.querySelectorAll(".workspace-card").length'),0);
 assert.ok(await evaluate('document.querySelector("#workspace-nav button")!==null'));
 failRead=false;await click("Retry this page");await ready();
 owner=false;
 await command("Page.navigate",{url:"https://localhost:"+port+"/workspace.html?reviewer=1"});await ready();
 assert.equal(await evaluate('document.getElementById("grow-plants-create-label")===null'),true);
 await nav("advice");await ready();assert.equal(await evaluate('document.getElementById("grow-advice-submit-parentId")===null'),true);
 await nav("inventory");await ready();
 assert.equal(await evaluate('document.getElementById("grow-inventory-export-facilityId").readOnly'),true);
 assert.equal(await evaluate('document.getElementById("grow-inventory-export-facilityId").value'),facility);
 revoked=true;await evaluate('document.getElementById("workspace-refresh").click()');
 // The mocked dashboard must return an unauthorized response on revoked reads.
 await awaitValue(async()=>await evaluate('document.querySelector("#workspace-nav button")===null'));
 console.log("PASS GROW-R09 paging, search, keyboard focus, history, chart, permission controls, recovery and session lock");
}finally{
 if(ws&&ws.readyState===WebSocket.OPEN)ws.close();
 proc.kill("SIGKILL");server.close();rmSync(temp,{recursive:true,force:true});
}
