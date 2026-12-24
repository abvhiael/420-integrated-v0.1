import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {connect} from 'node:tls';
import {createHash,X509Certificate} from 'node:crypto';
import {mkdir,writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
const {SP6_URL:url,SP6_MATCH:id,SP6_COOKIE_NAME:name,SP6_COOKIE:cookie,SP6_OUTSIDER:outsider,SP6_HAND:hand}=process.env;
assert.ok(url&&id&&name&&cookie&&outsider&&hand);
const target=new URL(url);assert.equal(target.protocol,'https:');assert.equal(target.hostname,'127.0.0.1');assert.ok(target.port);
// Trust only the ephemeral loopback httptest server's public key in this isolated
// Chromium process, including module loads on fresh renderer/network connections.
const pin=await new Promise((ok,fail)=>{
 const socket=connect({host:target.hostname,port:Number(target.port),rejectUnauthorized:false},()=>{
  try{const c=new X509Certificate(socket.getPeerCertificate().raw);ok(createHash('sha256').update(c.publicKey.export({type:'spki',format:'der'})).digest('base64'));}catch(e){fail(e);}finally{socket.end();}
 });socket.once('error',fail);socket.setTimeout(5000,()=>socket.destroy(Error('Loopback fixture certificate probe timed out')));
});
const out=resolve(import.meta.dirname,'../../../qualification/sp6-current');
await mkdir(out,{recursive:true});
const route=url+'/games/spades/online?match='+id,endpoint='/social-api/v1/spades-matches/'+id;
const report={status:'FAIL',scenarios:[],errors:[],failedRequests:[],httpErrors:[],externalRequests:0,revision:null,requestCount:0};
let browser,page,requests=[],dropped=false;
async function createContext(value,viewport,watch=false){
 const context=await browser.newContext({ignoreHTTPSErrors:true,viewport,serviceWorkers:'block'});
 await context.addCookies([{name,value,url,secure:true,httpOnly:true,sameSite:'Lax'}]);
 // Install interception before navigation, so no application module or subresource
 // bypasses the isolated fixture. Only the actual local Go HTTP handler is used.
 await context.route('**/*',async r=>{
  const request=r.request(),u=new URL(request.url());
  if(u.origin!==target.origin){report.externalRequests++;return r.abort();}
  if(watch&&u.pathname===endpoint+'/action'&&request.method()==='POST'){
   requests.push(request.postDataJSON());report.requestCount=requests.length;
   if(!dropped){dropped=true;const response=await r.fetch({timeout:10000});assert.equal(response.status(),200);return r.abort('failed');}
  }
  return r.continue();
 });
 const p=await context.newPage();
 p.on('pageerror',e=>report.errors.push(e.message));
 p.on('requestfailed',r=>{if(report.failedRequests.length<100)report.failedRequests.push({path:new URL(r.url()).pathname,error:r.failure()?.errorText??''});});
 p.on('response',r=>{if(r.status()>=400&&report.httpErrors.length<100)report.httpErrors.push({path:new URL(r.url()).pathname,status:r.status()});});
 return {context,p};
}
try{
 browser=await chromium.launch({headless:true,args:['--ignore-certificate-errors-spki-list='+pin]});
 const {context,p}=await createContext(cookie,{width:390,height:844},true);page=p;
 // Verify the actual authenticated projection before attempting the UI.
 const preflight=await context.request.get(url+endpoint);assert.equal(preflight.status(),200);
 const initial=(await preflight.json()).match;assert.equal(initial.id,id);assert.equal(initial.revision,1);assert.deepEqual([...initial.state.active.hand].sort(),JSON.parse(hand).sort());
 report.scenarios.push('authenticated fixture API preflight');
 const board=p.locator('[data-sp-tabletop][data-bound=true]');
 const status=p.locator('[data-sp-network-status]');
 const response=await p.goto(route,{waitUntil:'domcontentloaded'});assert.equal(response.status(),200);
 await board.waitFor({timeout:30000});
 const cards=await p.locator('[data-sp-card]').evaluateAll(es=>es.map(e=>e.dataset.spCard));
 assert.deepEqual([...cards].sort(),JSON.parse(hand).sort());
 assert.equal(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true);
 report.scenarios.push('published authenticated mobile tabletop and own hand');
 await p.locator('[data-sp-action=bid]').click();await p.locator('[data-sp-bid="3"]').click();await p.locator('[data-sp-action=confirm-bid]').click();
 await status.filter({hasText:'revision 2'}).waitFor({timeout:30000});
 assert.ok(requests.length>=2);assert.deepEqual(requests[0],requests[1]);assert.equal(requests[0].expectedRevision,1);
 report.scenarios.push('accepted lost response retried with identical request ID');
 await context.setOffline(true);await status.filter({hasText:/unavailable|Failed to fetch/i}).waitFor({timeout:15000});
 await context.setOffline(false);await status.filter({hasText:'revision 2'}).waitFor({timeout:30000});
 report.scenarios.push('temporary connection loss and reconnect');
 await p.reload({waitUntil:'domcontentloaded'});await board.waitFor({timeout:30000});await status.filter({hasText:'revision 2'}).waitFor({timeout:30000});
 assert.deepEqual((await p.locator('[data-sp-card]').evaluateAll(es=>es.map(e=>e.dataset.spCard))).sort(),JSON.parse(hand).sort());
 const read=await context.request.get(url+endpoint);assert.equal(read.status(),200);report.revision=(await read.json()).match.revision;assert.equal(report.revision,2);
 report.scenarios.push('refresh restores private hand at exact revision');
 await p.screenshot({path:resolve(out,'online-recovery.png'),fullPage:true});
 await context.close();page=null;
 const guest=await createContext(outsider,{width:1440,height:900});page=guest.p;
 await page.goto(route,{waitUntil:'domcontentloaded'});await page.locator('[data-sp-network-status]').filter({hasText:/not authorized/}).waitFor({timeout:30000});assert.equal(await page.locator('[data-sp-card]').count(),0);
 report.scenarios.push('authenticated outsider denied');await guest.context.close();page=null;
 assert.deepEqual(report.errors,[]);assert.equal(report.externalRequests,0);report.status='PASS';
 console.log('SP6 CHROMIUM PASS scenarios='+report.scenarios.length+' revision='+report.revision+' retries='+report.requestCount);
}catch(e){
 report.error=String(e);report.stack=e.stack;
 if(page&&!page.isClosed()){
  report.diagnostic=await page.evaluate(()=>({path:location.pathname,body:document.querySelector('#app')?.textContent?.slice(0,600),route:document.querySelector('#app')?.dataset.spRoute,networkStatus:document.querySelector('[data-sp-network-status]')?.textContent,tabletop:!!document.querySelector('[data-sp-tabletop]')})).catch(()=>null);
  await page.screenshot({path:resolve(out,'failure.png'),fullPage:true}).catch(()=>{});
 }
 console.error('SP6 browser diagnostic',JSON.stringify(report));throw e;
}finally{await writeFile(resolve(out,'browser-report.json'),JSON.stringify(report,null,2)+'\n');await browser?.close();}
