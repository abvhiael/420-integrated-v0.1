import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {resolve} from 'node:path';
import {chromium} from 'playwright';
const {origin,users,spki}=JSON.parse(readFileSync(0,'utf8')),base=origin+'/social-api/v1/potopoly-rooms',route=origin+'/games/potopoly/online/';
const browser=await chromium.launch({args:['--ignore-certificate-errors-spki-list='+spki]}),errors=[],outside=[];
const cs=[];
async function client(i,width){const ctx=await browser.newContext({ignoreHTTPSErrors:false,viewport:{width,height:844}});await ctx.addCookies([{name:users[i].name,value:users[i].value,url:origin,secure:true,httpOnly:true,sameSite:'Lax'}]);const page=await ctx.newPage();page.on('pageerror',e=>errors.push(e.message));page.on('request',r=>{if(!r.url().startsWith(origin+'/'))outside.push(r.url());});const c={ctx,page,i};cs.push(c);return c;}
async function post(c,url,payload,code=200){const res=await c.ctx.request.post(url,{headers:{Origin:origin,'Content-Type':'application/json'},data:payload});assert.equal(res.status(),code,await res.text());return res.json();}
async function get(c,url,code=200){const res=await c.ctx.request.get(url);assert.equal(res.status(),code);return res.json();}
async function change(c,r,action,extra={}){return (await post(c,base+'/'+r.id+'/change',{action,requestId:crypto.randomUUID(),expectedRevision:r.revision,...extra})).room;}
async function open(c,id){await c.page.goto(route+'?room='+id);await c.page.locator('#pt-social-chat').waitFor({state:'visible'});}
async function send(c,text,target=''){await c.page.locator('#pt-social-target').selectOption(target);await c.page.locator('#pt-social-body').fill(text);for(let i=0;i<6;i++){const sent=c.page.waitForRequest(r=>r.method()==='POST'&&r.url().endsWith('/chat'),{timeout:1800}).catch(()=>null);await c.page.locator('#pt-social-send').click();const req=await sent;if(req){assert.equal((await req.response()).status(),200);return;}}throw Error('send not emitted');}
const message=(c,text)=>c.page.locator('#pt-social-messages li').filter({hasText:text});
try{
 const a=await client(0,1440),b=await client(1,390),c=await client(2,320),outsider=await client(3,768);
 let r=(await post(a,base,{visibility:'public',mode:'Classic',count:3},201)).room;
 r=await change(b,r,'join',{seat:1});r=await change(c,r,'join',{seat:2});r=await change(a,r,'ready',{seat:0});r=await change(b,r,'ready',{seat:1});r=await change(c,r,'ready',{seat:2});r=await change(a,r,'start');
 await Promise.all([a,b,c].map(x=>open(x,r.id)));
 await send(a,'Room hello <img src=x onerror=alert(1)>');
 await Promise.all([a,b,c].map(x=>message(x,'Room hello').waitFor()));assert.equal(await b.page.locator('#pt-social-messages img').count(),0);
 await send(a,'Private negotiation 50',users[1].id);await message(b,'Private negotiation 50').waitFor();const invisible=await get(c,base+'/'+r.id+'/chat');assert.ok(!invisible.messages.some(m=>m.body.includes('Private negotiation')));assert.equal(await message(c,'Private negotiation 50').count(),0);
 assert.equal((await outsider.ctx.request.get(base+'/'+r.id+'/chat')).status(),404);
 const report=message(b,'Private negotiation 50');await report.getByRole('button',{name:'Report message',exact:true}).click();await b.page.waitForFunction(()=>document.querySelector('#pt-social-status').textContent==='Report recorded.');
 await report.getByRole('button',{name:'Hide message',exact:true}).click();await report.waitFor({state:'detached'});assert.ok((await get(a,base+'/'+r.id+'/chat')).messages.some(m=>m.body==='Private negotiation 50'));
 await b.page.locator('#pt-social-dashboard').click();await b.page.waitForFunction(()=>document.querySelector('#pt-social-achievement-count').textContent==='0/15 cosmetic achievements');assert.ok((await b.page.locator('#pt-social-stats').innerText()).includes('Completed matches: 0'));
 await b.page.locator('#pt-social-consent').check();await b.page.waitForFunction(()=>document.querySelector('#pt-social-status').textContent==='Leaderboard preference saved.');assert.equal((await get(b,base+'/social/statistics')).statistics.leaderboardOptIn,true);
 for(const x of [a,b,c])assert.equal(await x.page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2),true);
 assert.deepEqual(errors,[]);assert.deepEqual(outside,[]);const evidence={status:'PASS',clients:3,outsiderExcluded:true,roomChat:true,privateChat:true,storedXSSRejected:true,report:true,personalHide:true,statistics:true,consent:true,viewports:[1440,390,320],browserErrors:0,externalRequests:0};console.log(JSON.stringify(evidence));writeFileSync(resolve(process.env.PT12_EVIDENCE,'BROWSER.json'),JSON.stringify(evidence,null,2)+'\n');
}finally{await browser.close();}
