import test from "node:test";
import assert from "node:assert/strict";
import {createServer} from "node:http";
import {readFile} from "node:fs/promises";
import {chromium} from "playwright";
import {createWebPresentation420} from "../src/presentation-reader.mjs";
test("R16 real catalogue pagination UI binds exact public projection", {timeout:60000},async()=>{
 const cp="0x"+"1".repeat(64),a="a".repeat(64),b="b".repeat(64);let commitment=a;
 const catalog=Array.from({length:43},(_,i)=>({recordingId:String(i+1),releaseId:String(i+1),creatorId:"1",publisherId:"1",recordingTitle:"Recording "+(i+1),disclosure:"HUMAN",recordingMetadataHash:cp,releaseMetadataHash:cp}));
 const service=createWebPresentation420({readPublicPresentation:async()=>({checkpoint:{hash:cp},commitment,catalog})},{});
 let origin,browser;const calls=[];
 const server=createServer(async(req,res)=>{try{
  if(req.url==="/v1/presentation/catalog"){
   const chunks=[];for await(const c of req)chunks.push(c);const i=JSON.parse(Buffer.concat(chunks));calls.push(i.payload);
   try{const data=await service(i);res.writeHead(200,{"Content-Type":"application/json"});res.end(JSON.stringify({...data,schemaVersion:1,requestId:i.requestId,status:"OK",source:"420hz:presentation",sourceVersion:"1"}))}catch(e){res.writeHead(e.status??503,{"Content-Type":"application/json"});res.end(JSON.stringify({error:e.code??"DEPENDENCY_UNAVAILABLE"}))}return;
  }
  const f=req.url==="/"?"index.html":req.url.slice(1);
  if(f==="runtime-config.js"){res.writeHead(200,{"Content-Type":"text/javascript"});res.end("window.HZ420_CONFIG="+JSON.stringify({qualification:true,serviceOrigin:origin,chainId:31337,networkId:"qualification",serviceId:cp})+";");return}
  if(!/^(?:[A-Za-z0-9_-]+\.(?:html|css|js|mjs|svg))$/.test(f)){res.writeHead(404);res.end();return}
  const data=await readFile(new URL("../../web/"+f,import.meta.url));res.writeHead(200,{"Content-Type":f.endsWith(".html")?"text/html":f.endsWith(".css")?"text/css":f.endsWith(".svg")?"image/svg+xml":"text/javascript"});res.end(data);
 }catch{if(!res.headersSent)res.writeHead(503);res.end()}});
 await new Promise(resolve=>server.listen(0,"127.0.0.1",resolve));origin="http://127.0.0.1:"+server.address().port;
 try{browser=await chromium.launch({headless:true});const context=await browser.newContext({viewport:{width:390,height:844}}),page=await context.newPage();await page.goto(origin);
  await page.locator("#catalogLoad").click();await page.waitForFunction(()=>document.querySelectorAll("#catalogRows article").length===20);assert.equal(await page.locator("#catalogPrev").isDisabled(),true);
  await page.locator("#catalogNext").click();await page.waitForFunction(()=>document.querySelector("#catalogPage").textContent.includes("Page 2"));assert.equal(calls.at(-1).commitment,a);assert.equal(calls.at(-1).checkpoint,cp);
  await page.locator("#catalogNext").click();await page.waitForFunction(()=>document.querySelectorAll("#catalogRows article").length===3);assert.equal(await page.locator("#catalogNext").isDisabled(),true);
  commitment=b;await page.locator("#catalogPrev").click();await page.waitForFunction(()=>document.querySelector("#catalogStatus").textContent.includes("STALE_STATE"));assert.equal(await page.locator("#catalogRows article").count(),0);
  await page.locator("#catalogLoad").click();await page.waitForFunction(()=>document.querySelectorAll("#catalogRows article").length===20);assert.equal(await page.locator("#catalogPrev").isDisabled(),true);await context.close();
  console.log("R16 real browser catalogue page navigation and same-checkpoint visibility invalidation passed");
 }finally{if(browser)await browser.close();await new Promise(resolve=>server.close(resolve))}
});
