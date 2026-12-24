import assert from 'node:assert/strict';
import {chromium} from 'playwright';
const {SP6_URL:url,SP6_MATCH:id,SP6_COOKIE_NAME:name,SP6_COOKIE:cookie,SP6_OUTSIDER:outsider,SP6_HAND:hand}=process.env;
assert.ok(url&&id&&name&&cookie&&outsider&&hand);
const browser=await chromium.launch();
const route=url+'/games/spades/online?match='+id,endpoint='/social-api/v1/spades-matches/'+id;
try{
 const context=await browser.newContext({ignoreHTTPSErrors:true,viewport:{width:390,height:844}});
 await context.addCookies([{name,value:cookie,url,secure:true,httpOnly:true}]);
 const page=await context.newPage(),errors=[];page.on('pageerror',e=>errors.push(e.message));
 const board=page.locator('[data-sp-tabletop][data-bound=true]');
 const status=page.locator('[data-sp-network-status]');
 await page.goto(route);await board.waitFor({timeout:30000});
 const cards=await page.locator('[data-sp-card]').evaluateAll(es=>es.map(e=>e.dataset.spCard));
 assert.deepEqual([...cards].sort(),JSON.parse(hand).sort());
 assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true);
 // Commit an actual command but simulate lost HTTP response. Poller retries
 // the identical request ID and must observe only one durable transition.
 let requests=[];let dropped=false;
 await page.route('**'+endpoint+'/action',async r=>{
  requests.push(r.request().postDataJSON());
  if(!dropped){dropped=true;const response=await r.fetch();assert.equal(response.status(),200);await r.abort('failed');}
  else await r.continue();
 });
 await page.locator('[data-sp-action=bid]').click();await page.locator('[data-sp-bid="3"]').click();await page.locator('[data-sp-action=confirm-bid]').click();
 await page.waitForFunction(()=>document.querySelector('[data-sp-network-status]')?.textContent.includes('revision 2'),null,{timeout:30000});
 assert.ok(requests.length>=2);assert.deepEqual(requests[0],requests[1]);
 await context.setOffline(true);await page.waitForFunction(()=>document.querySelector('[data-sp-network-status]')?.textContent.includes('Connection unavailable')||document.querySelector('[data-sp-network-status]')?.textContent.includes('Failed to fetch'),null,{timeout:15000});
 await context.setOffline(false);await page.waitForFunction(()=>document.querySelector('[data-sp-network-status]')?.textContent.includes('revision 2'),null,{timeout:30000});
 await page.reload();await board.waitFor({timeout:30000});await page.waitForFunction(()=>document.querySelector('[data-sp-network-status]')?.textContent.includes('revision 2'),null,{timeout:30000});
 assert.deepEqual((await page.locator('[data-sp-card]').evaluateAll(es=>es.map(e=>e.dataset.spCard))).sort(),JSON.parse(hand).sort());
 assert.deepEqual(errors,[]);await context.close();
 const unauth=await browser.newContext({ignoreHTTPSErrors:true});await unauth.addCookies([{name,value:outsider,url,secure:true,httpOnly:true}]);const p=await unauth.newPage();await p.goto(route);await p.waitForFunction(()=>document.querySelector('[data-sp-network-status]')?.textContent.includes('not authorized'),null,{timeout:30000});assert.equal(await p.locator('[data-sp-card]').count(),0);await unauth.close();
 console.log('SP6 CHROMIUM PASS authenticated mobile, concealed cards, lost response retry, offline reconnect, refresh and outsider rejection');
}finally{await browser.close();}
