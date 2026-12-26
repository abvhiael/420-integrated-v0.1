import assert from 'node:assert/strict';
import {chromium} from 'playwright';
const {CA06_URL:origin,CA06_MATCH:id,CA06_COOKIE_NAME:name,CA06_HOST:host,CA06_PEER:peer,CA06_OUTSIDER:outsider}=process.env;
const browser=await chromium.launch(),contexts=[];
async function open(value,viewport){
 const ctx=await browser.newContext({ignoreHTTPSErrors:true,viewport});contexts.push(ctx);
 await ctx.addCookies([{name,value,url:origin,secure:true,httpOnly:true}]);const p=await ctx.newPage(),errors=[],outside=[];
 p.on('pageerror',e=>errors.push(e.message));p.on('request',r=>{if(!r.url().startsWith(origin))outside.push(r.url())});
 await p.goto(origin+'/core/canasta-online.html?match='+id);
 return {p,errors,outside};
}
try{
 const a=await open(host,{width:1280,height:800}),b=await open(peer,{width:390,height:844});
 for(const x of [a,b]){
  await x.p.locator('#online-match:not([hidden])').waitFor();assert.equal(await x.p.locator('#online-chat').evaluate(e=>e.open),false);
  await x.p.locator('#online-chat summary').click();await x.p.waitForFunction(()=>document.querySelector('#online-chat-status').textContent==='Connected');
 }
 const message='<img src=x onerror=alert(1)> room hello';
 await a.p.locator('#online-chat-input').fill(message);await a.p.locator('#online-chat-send').click();
 await b.p.locator('#online-chat-messages li').filter({hasText:message}).waitFor({timeout:20000});
 assert.equal(await b.p.locator('#online-chat-messages img').count(),0);
 await b.p.reload();await b.p.locator('#online-match:not([hidden])').waitFor();await b.p.locator('#online-chat summary').click();
 await b.p.locator('#online-chat-messages li').filter({hasText:message}).waitFor();
 await b.p.locator('#online-chat summary').click();assert.equal(await b.p.locator('#online-chat').evaluate(e=>e.open),false);
 assert.ok(await b.p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2));
 await a.p.locator('#online-history').click();await a.p.getByRole('heading',{name:'Completed Canasta matches'}).waitFor();
 assert.ok((await a.p.locator('#online-content').textContent()).includes('0 authenticated completed matches'));await a.p.locator('#online-close').click();
 const c=await open(outsider,{width:1280,height:800});await c.p.waitForFunction(()=>document.querySelector('#online-status').textContent.includes('not authorized'));
 assert.equal(await c.p.locator('#online-chat-messages li').count(),0);assert.equal(await c.p.locator('#online-chat').isVisible(),false);
 for(const x of [a,b,c]){assert.deepEqual(x.errors,[]);assert.deepEqual(x.outside,[])}
 console.log('CA06 BROWSER CHAT DURABLE LITERAL RENDER COLLAPSE HISTORY ISOLATION PASS');
}finally{for(const ctx of contexts)await ctx.close();await browser.close()}
