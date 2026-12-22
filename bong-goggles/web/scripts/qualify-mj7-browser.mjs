import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {mkdir,writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
const {MJ7_URL:base,MJ7_COOKIE_NAME:name,MJ7_HOST:host,MJ7_PEER:peer,MJ7_OUTSIDER:outsider}=process.env;
const output=resolve(import.meta.dirname,'../../../qualification/mj7-browser');await mkdir(output,{recursive:true});
const route=base+'/games/mahjong/play?mode=online',report={status:'FAIL',scenarios:[],errors:[],externalRequests:0};
const b=await chromium.launch({headless:true});
const pages=[];
const roomState=(p,status,count)=>p.getByText('Room '+status+' · '+count+'/4 ready',{exact:true});
const seat=(p,n)=>p.locator('p').filter({has:p.locator('strong').filter({hasText:new RegExp('^Seat '+n+' ·')})});
async function change(p,n,label,expected){const response=p.waitForResponse(r=>r.url().includes('/v1/classic-rooms/')&&r.url().endsWith('/change')&&r.request().method()==='POST');await seat(p,n).getByRole('button',{name:label,exact:true}).click();const r=await response;assert.equal(r.status(),200,'seat '+n+' '+label+' HTTP '+r.status());const {room}=await r.json();assert.equal(room.seats[n-1].controller,expected);return room;}
async function page(cookie){const c=await b.newContext({ignoreHTTPSErrors:true,viewport:{width:1440,height:900}});await c.addCookies([{name,value:cookie,url:base,secure:true,httpOnly:true,sameSite:'Lax'}]);const p=await c.newPage();pages.push(p);p.on('pageerror',e=>report.errors.push(e.message));await p.route('**/*',r=>{if(!r.request().url().startsWith(base+'/')){report.externalRequests++;return r.abort();}return r.continue();});return p;}
try{
 const a=await page(host),p=await page(peer),x=await page(outsider);
 await a.goto(route);await a.getByRole('button',{name:'Create four-seat Mahjong room'}).click();await a.waitForURL(/room=/);
 const room=new URL(a.url()).searchParams.get('room');assert.ok(room);
 await p.goto(a.url());await change(p,2,'Join','human');
 await p.getByRole('button',{name:'Leave room',exact:true}).waitFor();
 await a.reload();await roomState(a,'open',2).waitFor();
 await change(a,3,'Set computer','bot');await seat(a,3).getByRole('button',{name:'Clear computer'}).waitFor();await roomState(a,'open',3).waitFor();
 const ready=await change(a,4,'Set computer','bot');assert.equal(ready.status,'ready');await roomState(a,'ready',4).waitFor();await a.getByRole('button',{name:'Start Mahjong',exact:true}).waitFor();
 report.scenarios.push('public discovery, admission, computer seats and readiness');
 await roomState(p,'ready',4).waitFor();await p.getByRole('button',{name:'Save avatar'}).waitFor();await p.locator('select').filter({has:p.locator('option', {hasText:'Avatar 12'})}).selectOption('12');await p.getByRole('button',{name:'Save avatar'}).click();await p.getByRole('img',{name:'Avatar 12',exact:true}).waitFor({state:'visible'});await p.reload();await p.getByRole('img',{name:'Avatar 12',exact:true}).waitFor({state:'visible'});await a.getByRole('img',{name:'Avatar 12',exact:true}).waitFor({state:'visible'});
 await p.getByRole('textbox',{name:'Room message'}).fill('MJ7 browser room message');await p.getByRole('button',{name:'Send',exact:true}).click();
 await a.getByText('MJ7 browser room message',{exact:false}).waitFor();await a.reload();await a.getByText('MJ7 browser room message',{exact:false}).waitFor();
 report.scenarios.push('avatar selection and persistent room chat');
 await x.goto(a.url());await x.getByRole('heading',{name:'public Mahjong room'}).waitFor();assert.equal(await x.getByRole('textbox',{name:'Room message'}).count(),0);
 await a.getByRole('button',{name:'Start Mahjong',exact:true}).click();await a.waitForURL(/match=/);await a.locator('[data-mj-tabletop][data-bound=true]').waitFor();
 await p.reload();await p.getByRole('link',{name:'Resume / view match'}).click();await p.locator('[data-mj-tabletop][data-bound=true]').waitFor();
 await a.locator('.mj-chat-log').getByText('MJ7 browser room message',{exact:false}).waitFor();
 await p.locator('#mj-chat-input:not([disabled])').waitFor();await p.locator('#mj-chat-input').fill('MJ7 table chat');await p.locator('[data-mj-chat-form] button').click();await a.locator('.mj-chat-log').getByText('MJ7 table chat',{exact:false}).waitFor();
 await a.reload();await a.locator('.mj-chat-log').getByText('MJ7 table chat',{exact:false}).waitFor();await a.screenshot({path:resolve(output,'table-chat.png'),fullPage:true});
 report.scenarios.push('authenticated match navigation, chat and refresh');
 await x.goto(a.url());await x.locator('[data-mj-network-status]').filter({hasText:/not authorized/}).waitFor();assert.equal(await x.locator('[data-mj-tile]').count(),0);
 report.scenarios.push('outsider denied private match');
 a.on('dialog',d=>d.accept());p.on('dialog',d=>d.accept());await a.getByRole('button',{name:'Vote to abandon match'}).click();await p.getByRole('button',{name:'Vote to abandon match'}).click();
 await a.getByRole('button',{name:'Invite original players to rematch'}).click();await a.waitForURL(/room=/);
 const rematch=a.url();await p.goto(rematch);const accepted=await change(p,2,'Accept','human');assert.equal(accepted.status,'ready');await roomState(a,'ready',4).waitFor();await a.getByRole('button',{name:'Start Mahjong',exact:true}).waitFor();await a.screenshot({path:resolve(output,'rematch.png'),fullPage:true});
 await a.getByRole('button',{name:'Start Mahjong',exact:true}).click();await a.waitForURL(/match=/);assert.notEqual(new URL(a.url()).searchParams.get('room'),room);await a.locator('[data-mj-tabletop][data-bound=true]').waitFor();
 report.scenarios.push('unanimous abandonment and consented fresh rematch');
 assert.deepEqual(report.errors,[]);assert.equal(report.externalRequests,0);report.status='PASS';console.log('MJ7 BROWSER PASS scenarios='+report.scenarios.length);
}catch(e){report.failure=String(e);for(let i=0;i<pages.length;i++){const p=pages[i];if(p.isClosed())continue;try{await p.screenshot({path:resolve(output,'failure-'+i+'.png'),fullPage:true,timeout:5000});report['page'+i]={path:new URL(p.url()).pathname,body:(await p.locator('body').innerText()).slice(0,2000)};}catch{}}throw e;}finally{await writeFile(resolve(output,'BROWSER.json'),JSON.stringify(report,null,2)+'\n');await b.close();}
