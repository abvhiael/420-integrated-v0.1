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
let withdrawn=false,offline=false,malformed=false;
const items=Array.from({length:55},(_,i)=>({id:"place-"+String(i).padStart(3,"0"),name:i===0?"<img src=x onerror=alert(1)>":"Public farm "+i,category:i===0?"BUSINESS":"FARM",source:"canonical",registryRecordId:"ref-"+i,kind:i===0?"pin":"area",region:"SK",...(i===0?{latitude:52,longitude:-108}:{})}));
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
  res.end('window.GROW420_PRIVATE_CONFIG={enabled:false};window.GROW420_CONFIG={enabled:true,locationBaseUrl:"https://localhost:'+port+'/"};');return;
 }
 if(url.pathname==="/v1/places/page"){
  assert.equal(req.headers.cookie,undefined);assert.equal(req.headers.authorization,undefined);
  if(offline){res.writeHead(503);res.end();return;}
  const rev=(withdrawn?"b":"a").repeat(64);
  if(url.searchParams.get("revision")&&url.searchParams.get("revision")!==rev){res.writeHead(409);res.end();return;}
  const category=url.searchParams.get("category"),query=url.searchParams.get("query"),offset=Number(url.searchParams.get("offset")),limit=Number(url.searchParams.get("limit"));
  const rows=items.filter((x,i)=>(!withdrawn||i!==0)&&(category==="FARM,BUSINESS"||category===x.category)&&x.name.toLowerCase().includes(query.toLowerCase()));
  const data={items:rows.slice(offset,offset+limit),empty:offset>=rows.length,total:rows.length,revision:rev};
  if(offset+limit<rows.length)data.nextOffset=offset+limit;
  if(malformed&&data.items.length)data.items[0]={...data.items[0],privateFacility:"secret"};
  res.setHeader("Content-Type","application/json");res.end(JSON.stringify({version:"v1",data}));return;
 }
 const assets={"/index.html":"text/html","/app.js":"application/javascript","/styles.css":"text/css","/420id-client.mjs":"application/javascript","/favicon.svg":"image/svg+xml","/brand-logo.svg":"image/svg+xml"};
 if(assets[url.pathname]){res.setHeader("Content-Type",assets[url.pathname]);res.end(readFileSync(join(root,url.pathname.slice(1))));return;}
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
 await command("Page.navigate",{url:"https://localhost:"+port+"/index.html"});
 const evaluate=async expression=>{
  const answer=await command("Runtime.evaluate",{expression,returnByValue:true,awaitPromise:true});
  if(answer.exceptionDetails)throw Error(JSON.stringify(answer.exceptionDetails));
  return answer.result.value;
 };
 const ready=()=>awaitValue(async()=>await evaluate('document.querySelector("#status")?.textContent.includes("Showing")'));
 await ready();
 assert.equal(await evaluate('document.querySelectorAll("#results .place").length'),50);
 assert.equal(await evaluate('document.querySelectorAll("#results img").length'),0);
 await evaluate('document.querySelector("#results .place").click()');
 assert.ok(await evaluate('document.querySelector("#detail").textContent.includes("ref-0")'));
 assert.equal(await evaluate('document.querySelectorAll("#detail a").length'),1);
 await evaluate('document.querySelector("#next").click()');await ready();
 assert.equal(await evaluate('document.querySelectorAll("#results .place").length'),5);
 assert.equal(await evaluate('document.querySelector("#detail").childNodes.length'),0);
 withdrawn=true;
 await evaluate('document.querySelector("#previous").click()');await ready();
 assert.equal(await evaluate('document.querySelector("#status").textContent.includes("of 54")'),true);
 assert.equal(await evaluate('document.querySelector("#results").textContent.includes("onerror")'),false);
 await evaluate('document.querySelector("#results .place").click()');
 assert.equal(await evaluate('document.querySelectorAll("#detail a").length'),0);
 offline=true;await evaluate('document.querySelector("#refresh").click()');
 await awaitValue(async()=>await evaluate('document.querySelector("#connection").textContent==="Source unavailable"'));
 assert.equal(await evaluate('document.querySelector("#results").childNodes.length+document.querySelector("#detail").childNodes.length'),0);
 offline=false;await evaluate('document.querySelector("#refresh").click()');await ready();
 malformed=true;await evaluate('document.querySelector("#refresh").click()');
 await awaitValue(async()=>await evaluate('document.querySelector("#connection").textContent==="Source unavailable"'));
 assert.equal(await evaluate('document.querySelector("#results").childNodes.length'),0);
 malformed=false;await evaluate('document.querySelector("#refresh").click()');await ready();
 for(const [width,height,mobile] of [[390,844,true],[1280,800,false]]){
  await command("Emulation.setDeviceMetricsOverride",{width,height,deviceScaleFactor:1,mobile});await pause(200);
  assert.ok(await evaluate("document.documentElement.scrollWidth<=innerWidth+2"));
 }
 console.log("PASS GROW-R10 Chromium pagination, provenance, withdrawal, malformed source, outage recovery and desktop/mobile layout");
}finally{
 if(ws&&ws.readyState===WebSocket.OPEN)ws.close();
 proc.kill("SIGKILL");server.close();rmSync(temp,{recursive:true,force:true});
}
