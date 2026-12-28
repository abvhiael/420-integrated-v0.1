import assert from "node:assert/strict";
import {readFile,mkdir,writeFile} from "node:fs/promises";
import {createServer} from "node:http";
import {resolve,extname,sep} from "node:path";
import {pathToFileURL} from "node:url";
const {chromium}=await import(pathToFileURL(process.env.TB05_PLAYWRIGHT).href);
const [stage,output]=process.argv.slice(2),root=resolve(stage),dest=resolve(output);
await mkdir(dest,{recursive:true});
const fixture=JSON.parse(await readFile(new URL("tb02-vectors.json",import.meta.url),"utf8"));
const server=createServer(async(req,res)=>{try{const path=resolve(root,"."+decodeURIComponent(new URL(req.url,"http://localhost").pathname));if(!path.startsWith(root+sep))throw Error("bad path");const data=await readFile(path);res.writeHead(200,{"Content-Type":({".html":"text/html",".mjs":"text/javascript",".css":"text/css",".png":"image/png"})[extname(path)]??"application/octet-stream"});res.end(data)}catch{res.writeHead(404);res.end("Not found")}});
await new Promise(r=>server.listen(0,"127.0.0.1",r));
const browser=await chromium.launch({headless:true}),report={checks:0,layouts:[],errors:[]};
const ok=(v,msg)=>{assert(v,msg);report.checks++};
try{
 for(const [width,height] of [[390,844],[768,1024],[1440,960]]){
  const p=await browser.newPage({viewport:{width,height}});p.on("pageerror",e=>report.errors.push(e.message));
  await p.route("**/tabletop/entry.mjs",r=>r.fulfill({contentType:"text/javascript",body:'import {mountTable,createPreviewHost} from "./table.mjs";const host=createPreviewHost({deal:()=>({dealer:3,deck:'+JSON.stringify(fixture.deck)+'})});mountTable(document.querySelector("#tb-shell"),{host});'}));
  await p.goto("http://127.0.0.1:"+server.address().port+"/tabletop/index.html");await p.locator("#avatar option").first().waitFor({state:"attached"});await p.locator("#start").click();
  await p.locator("#hand img").evaluateAll(xs=>Promise.all(xs.map(x=>x.decode())));
  const metrics=await p.evaluate(()=>{const box=s=>{const b=document.querySelector(s).getBoundingClientRect();return{top:b.top,bottom:b.bottom,left:b.left,right:b.right,height:b.height}};return {pageWidth:document.documentElement.scrollWidth,viewport:innerWidth,board:box(".board"),hand:box(".hand-panel"),score:box(".scoreboard"),call:box("#call"),cards:document.querySelectorAll("#hand .card-btn").length,handPosition:getComputedStyle(document.querySelector(".hand-panel")).position,layoutDisplay:getComputedStyle(document.querySelector(".layout")).display}});
  ok(metrics.pageWidth<=width,"no document horizontal overflow");ok(metrics.cards===6,"actual six-card hand");
  if(width<=850){ok(metrics.layoutDisplay==="contents","responsive board/hand/score grid");ok(metrics.handPosition==="sticky","hand stays accessible");ok(metrics.hand.top<metrics.score.top,"hand before score");ok(metrics.call.top>=0&&metrics.call.bottom<=height+1,"Call Trump in viewport");ok(metrics.board.top<metrics.hand.bottom,"table visible above hand");}
  else{ok(metrics.layoutDisplay==="grid","desktop two-column layout preserved");ok(metrics.score.left>=metrics.board.right,"desktop side scorecard preserved");}
  const screenshot="layout-"+width+"x"+height+".png";await p.screenshot({path:resolve(dest,screenshot),animations:"disabled",fullPage:false});report.layouts.push({width,height,metrics,screenshot});await p.close();
 }
 ok(report.errors.length===0,"no browser errors");report.status="PASS";
}finally{await browser.close();await new Promise(r=>server.close(r));await writeFile(resolve(dest,"LAYOUT.json"),JSON.stringify(report,null,2)+"\n");console.log(JSON.stringify(report,null,2))}
