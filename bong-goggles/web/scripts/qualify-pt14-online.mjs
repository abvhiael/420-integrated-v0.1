import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {resolve} from 'node:path';
import {chromium} from 'playwright';
const {origin,users,spki}=JSON.parse(readFileSync(0,'utf8')),base=origin+'/social-api/v1/potopoly-rooms';
const browser=await chromium.launch({args:['--ignore-certificate-errors-spki-list='+spki]}),errors=[],missing=[],outside=[],results=[];
async function client(i,w,h){const ctx=await browser.newContext({viewport:{width:w,height:h}});await ctx.addCookies([{name:users[i].name,value:users[i].value,url:origin,secure:true,httpOnly:true,sameSite:'Lax'}]);const page=await ctx.newPage();page.on('pageerror',e=>errors.push(e.message));page.on('request',r=>{if(!r.url().startsWith(origin+'/'))outside.push(r.url());});page.on('response',r=>{if(r.status()>=400)missing.push(r.url());});return {ctx,page,i,w,h};}
async function post(c,url,data,status=200){const res=await c.ctx.request.post(url,{headers:{Origin:origin,'Content-Type':'application/json'},data});assert.equal(res.status(),status,await res.text());return res.json();}
async function change(c,r,action,extra={}){return (await post(c,base+'/'+r.id+'/change',{action,requestId:crypto.randomUUID(),expectedRevision:r.revision,expectedSubject:users[c.i].id,...extra})).room;}
try{
 const a=await client(0,1440,900),b=await client(1,768,1024),c=await client(1,390,844);
 let r=(await post(a,base,{visibility:'public',mode:'Classic',count:2},201)).room;
 r=await change(b,r,'join',{seat:1});r=await change(a,r,'ready',{seat:0});r=await change(b,r,'ready',{seat:1});r=await change(a,r,'start');
 for(const x of [a,b,c]){const p=x.page;await p.goto(origin+'/games/potopoly/online/?room='+r.id);await p.locator('#pt-online-table').waitFor({state:'visible',timeout:20000});await p.locator('#pt-render-quality').selectOption(x.w===390?'low':'full');assert.equal(await p.locator('#pt-online-canvas').getAttribute('width'),x.w===390?'627':'1254');
  const initial=await p.evaluate(()=>{const v=document.querySelector('.pt-board-viewport'),b=v.querySelector('.pt-board');return {w:b.clientWidth,h:b.clientHeight,view:v.clientWidth,page:document.documentElement.scrollWidth,window:innerWidth};});assert.ok(Math.abs(initial.w-initial.h)<2&&initial.w<=initial.view+2&&initial.page<=initial.window+2,JSON.stringify(initial));
  await p.locator('#pt-board-zoom').selectOption('2');assert.ok(await p.locator('.pt-board-viewport').evaluate(v=>v.scrollWidth>v.clientWidth*1.8));await p.locator('#pt-board-zoom').selectOption('1');
  results.push({width:x.w,height:x.h,initial,revision:r.revision});
 }
 // Actual authenticated keyboard action, server-authoritative revision advance.
 const roll=a.page.getByRole('button',{name:/^Roll/});await roll.focus();await roll.press('Space');await a.page.waitForFunction(n=>Number(document.querySelector('#pt-room-content > p')?.textContent.split('revision ').at(-1))>n,r.revision);
 assert.deepEqual(errors,[]);assert.deepEqual(missing,[]);assert.deepEqual(outside,[]);
 writeFileSync(resolve(process.env.PT14_EVIDENCE,'ONLINE.json'),JSON.stringify({status:'PASS',results,authenticatedKeyboardAction:true,errors,missing,outside},null,2)+'\n');console.log('PT14 AUTHENTICATED DISPLAY PASS');
}finally{await browser.close();}
