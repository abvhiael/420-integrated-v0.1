import assert from 'node:assert/strict';
import {chromium} from 'playwright';
const env=process.env,origin=env.CA05_URL,base='/social-api/v1/canasta-matches',pagePath='/core/canasta-online.html?match=';
const browser=await chromium.launch(),contexts=[];
async function page(cookie,id){const context=await browser.newContext({ignoreHTTPSErrors:true,viewport:{width:1280,height:800}});contexts.push(context);await context.addCookies([{name:env.CA05_COOKIE_NAME,value:cookie,url:origin,secure:true,httpOnly:true}]);const p=await context.newPage();const errors=[],outside=[];p.on('pageerror',e=>errors.push(e.message));p.on('request',r=>{if(!r.url().startsWith(origin))outside.push(r.url())});await p.goto(origin+pagePath+id);return {p,context,errors,outside}}
async function state(p,id){const r=await p.evaluate(async url=>{const res=await fetch(url,{credentials:'same-origin',cache:'no-store'});return {status:res.status,body:await res.json()}},base+'/'+id);assert.equal(r.status,200);return r.body.match}
async function rendered(p,hand){await p.locator('#online-match:not([hidden])').waitFor();await p.waitForFunction(ids=>{const own=[...document.querySelectorAll('#online-hand [data-card]')].map(x=>x.dataset.card).sort();return JSON.stringify(own)===JSON.stringify([...ids].sort())},hand);assert.ok(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2))}
const check=x=>{assert.deepEqual(x.errors,[]);assert.deepEqual(x.outside,[])};
try{
 // Qualify the live permission response before its actual 30-second deadline.
 const pid=env.CA05_PERMISSION,prev=Number(env.CA05_PERMISSION_REV),b=await page(env.CA05_PARTNER_COOKIE,pid),c=await page(env.CA05_REQUESTER_COOKIE,pid);await rendered(b.p,JSON.parse(env.CA05_PARTNER_HAND));assert.equal((await state(b.p,pid)).state.phase,'permission');await c.p.locator('#online-match:not([hidden])').waitFor();assert.equal(await c.p.locator('[data-action="respond"]').count(),0);
 await b.p.reload();await rendered(b.p,JSON.parse(env.CA05_PARTNER_HAND));await b.p.getByRole('button',{name:'Accept',exact:true}).click();await b.p.waitForFunction(v=>document.querySelector('#online-status').textContent.includes('accepted')||document.querySelector('#online-status').textContent.includes('revision '+v),prev+1);
 const pstate=await state(b.p,pid);assert.equal(pstate.revision,prev+1);assert.equal(pstate.state.permission,'yes');await c.p.waitForFunction(()=>document.querySelector('#online-note').textContent.includes('meld'));assert.equal((await state(c.p,pid)).revision,prev+1);check(b);check(c);console.log('CA05 BROWSER PERMISSION RECONNECT PASS revision='+pstate.revision);
 const id=env.CA05_CAPTURE,rev=Number(env.CA05_CAPTURE_REV),a=await page(env.CA05_CAPTURE_COOKIE,id);await rendered(a.p,JSON.parse(env.CA05_CAPTURE_HAND));assert.equal((await state(a.p,id)).revision,rev);
 let accepted=false,firstRequest=null,retried=false,release;const lost=new Promise(r=>{release=r});
 await a.p.route('**'+base+'/'+id+'/action',async route=>{if(!accepted){firstRequest=route.request().postDataJSON();const result=await route.fetch();assert.equal(result.status(),200);accepted=true;await route.abort('failed');release()}else{assert.deepEqual(route.request().postDataJSON(),firstRequest);retried=true;await route.continue()}});
 await a.p.locator('[data-action="capture"]').click();await lost;
 // Simulate an interrupted client and refresh while the exact request remains
 // in session storage. The server has already committed the capture.
 await a.p.reload();await a.p.locator('#online-match:not([hidden])').waitFor();await a.p.waitForFunction(()=>document.querySelector('#online-status').textContent.includes('Connected')&&!document.querySelector('#online-status').textContent.includes('recovering'));
 const after=await state(a.p,id);assert.equal(after.revision,rev+1);await rendered(a.p,after.state.handCards);assert.ok(accepted);assert.ok(retried||await a.p.evaluate(()=>!Object.keys(sessionStorage).some(k=>k.startsWith('bonggoggles.canasta.online.pending.'))));
 check(a);console.log('CA05 BROWSER CAPTURE LOST RESPONSE RETRY PASS revision='+after.revision);
 const outsider=await page(env.CA05_OUTSIDER,pid);await outsider.p.waitForFunction(()=>document.querySelector('#online-status').textContent.includes('not authorized'));assert.equal(await outsider.p.locator('#online-hand [data-card]').count(),0);assert.equal(await outsider.p.locator('#online-match').isVisible(),false);console.log('CA05 BROWSER OUTSIDER ISOLATION PASS');
}finally{for(const context of contexts)await context.close();await browser.close()}
