import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {writeFile,mkdir} from 'node:fs/promises';
import {resolve} from 'node:path';
const {MJ6_URL:base,MJ6_MATCH:id,MJ6_COOKIE_NAME:name,MJ6_COOKIE:cookie,MJ6_OUTSIDER:outsider,MJ6_HAND:hand}=process.env;
const out=resolve(import.meta.dirname,'../../../qualification/mj6');await mkdir(out,{recursive:true});
const url=base+'/games/mahjong/play?mode=online&match='+id,api=base+'/social-api/v1/mahjong-matches/'+id;
const report={status:'FAIL',scenarios:[],externalRequests:0,errors:[],requests:[],revision:null};
let b;try{
 b=await chromium.launch({headless:true});const ctx=await b.newContext({ignoreHTTPSErrors:true,viewport:{width:1440,height:900}});
 await ctx.addCookies([{name,value:cookie,url:base,secure:true,httpOnly:true,sameSite:'Lax'}]);const p=await ctx.newPage();
 p.on('pageerror',e=>report.errors.push(e.message));
 let first=true;
 await p.route('**/*',async route=>{
  const r=route.request();if(!r.url().startsWith(base+'/')){report.externalRequests++;return route.abort();}
  if(r.url()===api+'/action'&&r.method()==='POST'){
   const body=r.postDataJSON();report.requests.push(body);if(first){first=false;const response=await route.fetch();assert.equal(response.status(),200);await route.abort('failed');return;}
  }return route.continue();
 });
 await p.goto(url);await p.locator('[data-mj-tabletop][data-bound="true"]').waitFor();
 assert.equal(await p.locator('[data-mj-seat]').count(),4);
 assert.deepEqual(await p.locator('[data-mj-tile]').evaluateAll(a=>a.map(x=>x.dataset.mjTile)),JSON.parse(hand));
 await p.locator('[data-mj-tile]').first().click();await p.locator('[data-mj-action="discard"]').click();
 await p.waitForFunction(()=>document.querySelector('[data-mj-status]')?.textContent.includes('claim responses'),null,{timeout:20000});
 assert.ok(report.requests.length>=2);assert.deepEqual(report.requests[0],report.requests[1]);assert.equal(report.requests[0].expectedRevision,1);
 report.scenarios.push('lost accepted response retried with identical request ID');
 const rack=await p.locator('[data-mj-tile]').evaluateAll(a=>a.map(x=>x.dataset.mjTile));assert.equal(rack.length,JSON.parse(hand).length-1);
 await p.reload();await p.locator('[data-mj-tabletop][data-bound="true"]').waitFor();
 assert.deepEqual(await p.locator('[data-mj-tile]').evaluateAll(a=>a.map(x=>x.dataset.mjTile)),rack);report.scenarios.push('browser refresh restores private rack');
 await ctx.setOffline(true);await p.locator('[data-mj-status]').filter({hasText:/unavailable|Failed to fetch/i}).waitFor({timeout:10000});
 await ctx.setOffline(false);await p.locator('[data-mj-status]').filter({hasText:/Waiting for claim responses/}).waitFor({timeout:10000});
 report.scenarios.push('temporary connection loss and reconnect');
 const read=await ctx.request.get(api);assert.equal(read.status(),200);const m=(await read.json()).match;assert.equal(m.revision,2);report.revision=m.revision;
 await p.screenshot({path:resolve(out,'online-recovery.png'),fullPage:true});
 const guest=await b.newContext({ignoreHTTPSErrors:true});await guest.addCookies([{name,value:outsider,url:base,secure:true,httpOnly:true,sameSite:'Lax'}]);const gp=await guest.newPage();
 await gp.goto(url);await gp.locator('[data-mj-network-status]').filter({hasText:/not authorized/}).waitFor();assert.equal(await gp.locator('[data-mj-tile]').count(),0);report.scenarios.push('authenticated outsider denied');
 await guest.close();await ctx.close();assert.deepEqual(report.errors,[]);assert.equal(report.externalRequests,0);report.status='PASS';console.log('MJ6 BROWSER PASS scenarios='+report.scenarios.length);
}finally{await writeFile(resolve(out,'BROWSER.json'),JSON.stringify(report,null,2)+'\n');await b?.close();}
