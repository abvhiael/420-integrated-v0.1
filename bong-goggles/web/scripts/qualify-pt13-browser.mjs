import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {resolve} from 'node:path';
import {chromium} from 'playwright';
const {origin,users,spki}=JSON.parse(readFileSync(0,'utf8')),base=origin+'/social-api/v1/potopoly-rooms',route=origin+'/games/potopoly/online/';
const browser=await chromium.launch({args:['--ignore-certificate-errors-spki-list='+spki]}),errors=[],external=[];
async function client(i,width){const ctx=await browser.newContext({viewport:{width,height:844}});await ctx.addCookies([{name:users[i].name,value:users[i].value,url:origin,secure:true,httpOnly:true,sameSite:'Lax'}]);const page=await ctx.newPage();page.on('pageerror',e=>errors.push(e.message));page.on('request',r=>{if(!r.url().startsWith(origin+'/'))external.push(r.url());});return {ctx,page,i};}
async function post(c,url,payload,code=200){const res=await c.ctx.request.post(url,{headers:{Origin:origin,'Content-Type':'application/json'},data:payload});assert.equal(res.status(),code,await res.text());return res.json();}
async function view(c,id){const res=await c.ctx.request.get(base+'/'+id);assert.equal(res.status(),200);return (await res.json()).room;}
async function change(c,r,action,extra={}){return (await post(c,base+'/'+r.id+'/change',{action,requestId:crypto.randomUUID(),expectedRevision:r.revision,expectedSubject:users[c.i].id,...extra})).room;}
async function ready(c,id,rev){await c.page.waitForFunction(n=>document.querySelector('#pt-room-content > p')?.textContent.endsWith('revision '+n),rev,{timeout:20000});return view(c,id);}
try{
 const a=await client(0,1440),b=await client(1,390);
 let r=(await post(a,base,{visibility:'public',mode:'Classic',count:2},201)).room;
 r=await change(b,r,'join',{seat:1});r=await change(a,r,'ready',{seat:0});r=await change(b,r,'ready',{seat:1});r=await change(a,r,'start');const id=r.id;
 for(const c of [a,b]){await c.page.goto(route+'?room='+id);await ready(c,id,r.revision);}
 r=await change(a,r,'act',{intent:{kind:'offer-trade',other:1,giveCash:50}});await ready(b,id,r.revision);
 // Lose the settlement response after actual database commit.
 let sent=null,committed=null,intercept=true;const url=base+'/'+id+'/change',key='potopoly:pending:v1:'+users[1].id+':'+id;
 await b.page.route(url,async rt=>{if(rt.request().method()!=='POST'){await rt.continue();return;}const body=rt.request().postDataJSON();if(!sent){sent=body;const res=await rt.fetch();assert.equal(res.status(),200);committed=(await res.json()).room;}if(intercept)await rt.abort('failed');else await rt.continue();});
 for(let i=0;i<6&&!sent;i++){await b.page.getByRole('button',{name:'Accept trade',exact:true}).click({timeout:2000}).catch(()=>{});await new Promise(r=>setTimeout(r,500));}
 for(let i=0;i<50&&!committed;i++)await new Promise(r=>setTimeout(r,100));
 assert.ok(sent&&committed,'settlement not emitted');assert.equal(sent.expectedSubject,users[1].id);assert.equal(committed.state.players[0].cash,1450);assert.equal(committed.state.players[1].cash,1550);
 assert.equal(await b.page.evaluate(k=>JSON.parse(sessionStorage.getItem(k)).requestId,key),sent.requestId);
 // Reopen the page while the response is lost and replay the same command.
 await b.page.reload();intercept=false;await ready(b,id,committed.revision);await b.page.waitForFunction(k=>sessionStorage.getItem(k)===null,key);
 assert.deepEqual((await view(b,id)).state,committed.state);
 await a.ctx.setOffline(true);await new Promise(r=>setTimeout(r,1800));await a.ctx.setOffline(false);await ready(a,id,committed.revision);
 const device=await client(1,320);await device.page.goto(route+'?room='+id);const fresh=await ready(device,id,committed.revision);assert.deepEqual(fresh.state,committed.state);assert.equal(fresh.actor,committed.actor);assert.deepEqual(fresh.releaseCards,committed.releaseCards);
 assert.deepEqual(errors,[]);assert.deepEqual(external,[]);
 const evidence={status:'PASS',browserRefresh:true,lostResponseReplay:true,networkDisconnect:true,deviceSwitch:true,revision:committed.revision,balances:[1450,1550],browserErrors:0,externalRequests:0};console.log(JSON.stringify(evidence));writeFileSync(resolve(process.env.PT13_EVIDENCE,'BROWSER.json'),JSON.stringify(evidence,null,2)+'\n');
}finally{await browser.close();}
