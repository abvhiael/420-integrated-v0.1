import assert from 'node:assert/strict';
import {readFile,writeFile,mkdir} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createRequire} from 'node:module';
import {isCloudflareBeacon,verifyLockedRummyPage,normalizeLockedHtml} from './rum11-lock-check.mjs';
const req=createRequire(new URL('../../../bong-goggles/web/package.json',import.meta.url));
const {chromium}=req('playwright');
const web=resolve(import.meta.dirname,'../../../bong-goggles/web'),evidence=resolve(process.env.RUM11_EVIDENCE);
const source=await readFile(resolve(web,'scripts/rummy-online-locked.html')),origin='https://bonggoggles.420integrated.org';
await mkdir(evidence,{recursive:true});
assert(isCloudflareBeacon('https://static.cloudflareinsights.com/beacon.min.js',origin));
assert(isCloudflareBeacon('https://static.cloudflareinsights.com/beacon.min.js/v8c78df7c01234',origin));
for(const u of ['https://evil.example/beacon.min.js','https://static.cloudflareinsights.com.evil.example/beacon.min.js','https://static.cloudflareinsights.com/other.js','/games/rummy/play/entry.mjs'])assert(!isCloudflareBeacon(u,origin),u);
const sample=source.toString().replace('</body>','<script defer src="https://static.cloudflareinsights.com/beacon.min.js/v8c78df7c01234"></script></body>');
assert.equal(normalizeLockedHtml(sample,origin).clean,source.toString());
assert.notEqual(normalizeLockedHtml(sample.replace('></script>','>alert(1)</script>'),origin).clean,source.toString());
const browser=await chromium.launch(),reports=[],failures=[];
try{for(const [device,width,height] of [['desktop',1280,800],['tablet',820,1100],['mobile',390,844]]){
 const ctx=await browser.newContext({viewport:{width,height},hasTouch:device!=='desktop'}),requests=[],blocked=[],errors=[];
 try{await ctx.route('**/*',r=>{
  const q=r.request(),u=new URL(q.url()),type=q.resourceType();
  if(type==='script'||type==='xhr'||type==='fetch'||type==='websocket')requests.push({url:u.href,type});
  if(u.origin!==origin){blocked.push({url:u.href,allowedAnalytics:isCloudflareBeacon(u.href,origin)});return r.abort()}
  return r.continue()
 });
 const p=await ctx.newPage();p.on('pageerror',e=>errors.push(e.message));
 let receipt;try{receipt=await verifyLockedRummyPage(p,{origin,sourceHtml:source,report:x=>{receipt=x;console.log('RUM11_LOCK_DIAGNOSTIC',JSON.stringify({device,...x}))}});
 assert(requests.every(x=>x.type==='script'&&isCloudflareBeacon(x.url,origin)),'Lock requested application code or API');
 assert(blocked.every(x=>x.allowedAnalytics),'Unexpected external request');
 assert.deepEqual(errors,[]);
 reports.push({device,status:'PASS',receipt,requests,blocked,errors})
 }catch(e){reports.push({device,status:'FAIL',receipt,requests,blocked,errors,error:String(e.message)});failures.push({device,error:String(e.message)})}
 }finally{await ctx.close()}
}}finally{await browser.close();await writeFile(resolve(evidence,'LIVE-LOCK-BROWSER.json'),JSON.stringify({status:failures.length?'FAIL':'PASS',reports,failures},null,2)+'\n')}
assert.deepEqual(failures,[]);
console.log('RUM11 live static multiplayer lock PASS; prior completed matches not repeated');
