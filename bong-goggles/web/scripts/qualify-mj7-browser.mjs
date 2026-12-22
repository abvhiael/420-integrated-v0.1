import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {mkdir,writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
const {MJ7_URL:base,MJ7_COOKIE_NAME:name,MJ7_HOST:host,MJ7_PEER:peer,MJ7_OUTSIDER:outsider}=process.env;
const output=resolve(import.meta.dirname,'../../../qualification/mj7-browser');await mkdir(output,{recursive:true});
const route=base+'/games/mahjong/play?mode=online',report={status:'FAIL',scenarios:[],errors:[],externalRequests:0};
const b=await chromium.launch({headless:true});
async function page(cookie){const c=await b.newContext({ignoreHTTPSErrors:true,viewport:{width:1440,height:900}});await c.addCookies([{name,value:cookie,url:base,secure:true,httpOnly:true,sameSite:'Lax'}]);const p=await c.newPage();p.on('pageerror',e=>report.errors.push(e.message));await p.route('**/*',r=>{if(!r.request().url().startsWith(base+'/')){report.externalRequests++;return r.abort();}return r.continue();});return p;}
try{
 const a=await page(host),p=await page(peer),x=await page(outsider);
 await a.goto(route);await a.getByRole('button',{name:'Create four-seat Mahjong room'}).click();await a.waitForURL(/room=/);
 const room=new URL(a.url()).searchParams.get('room');assert.ok(room);
 await p.goto(a.url());await p.getByRole('button',{name:'Join',exact:true}).first().click();
 await p.getByRole('button',{name:'Leave room',exact:true}).waitFor();
 await a.reload();await a.getByRole('button',{name:'Set computer'}).first().click();await a.getByRole('button',{name:'Clear computer'}).first().waitFor();
 await a.getByRole('button',{name:'Set computer'}).last().click();await a.getByRole('button',{name:'Start Mahjong',exact:true}).waitFor();
 report.scenarios.push('public discovery, admission, computer seats and readiness');
 await p.getByRole('button',{name:'Save avatar'}).waitFor();await p.locator('select').filter({has:p.locator('option', {hasText:'Avatar 12'})}).selectOption('12');await p.getByRole('button',{name:'Save avatar'}).click();await p.getByRole('img',{name:'Avatar 12',exact:true}).waitFor({state:'visible'});await p.reload();await p.getByRole('img',{name:'Avatar 12',exact:true}).waitFor({state:'visible'});await a.getByRole('img',{name:'Avatar 12',exact:true}).waitFor({state:'visible'});
 await p.getByRole('textbox',{name:'Room message'}).fill('MJ7 browser room message');await p.getByRole('button',{name:'Send',exact:true}).click();
 await a.getByText('MJ7 browser room message',{exact:false}).waitFor();await a.reload();await a.getByText('MJ7 browser room message',{exact:false}).waitFor();
 report.scenarios.push('avatar selection and persistent room chat');
 await x.goto(a.url());await x.getByRole('heading',{name:'public Mahjong room'}).waitFor();assert.equal(await x.getByRole('textbox',{name:'Room message'}).count(),0);
 await a.getByRole('button',{name:'Start Mahjong',exact:true}).click();await a.waitForURL(/match=/);await a.locator('[data-mj-tabletop][data-bound=true]').waitFor();
 await p.reload();await p.getByRole('link',{name:'Resume / view match'}).click();await p.locator('[data-mj-tabletop][data-bound=true]').waitFor();
 await a.locator('.mj-chat-log').getByText('MJ7 browser room message',{exact:false}).waitFor();
 await p.locator('#mj-chat-input').fill('MJ7 table chat');await p.locator('[data-mj-chat-form] button').click();await a.locator('.mj-chat-log').getByText('MJ7 table chat',{exact:false}).waitFor();
 await a.reload();await a.locator('.mj-chat-log').getByText('MJ7 table chat',{exact:false}).waitFor();await a.screenshot({path:resolve(output,'table-chat.png'),fullPage:true});
 report.scenarios.push('authenticated match navigation, chat and refresh');
 await x.goto(a.url());await x.locator('[data-mj-network-status]').filter({hasText:/not authorized/}).waitFor();assert.equal(await x.locator('[data-mj-tile]').count(),0);
 report.scenarios.push('outsider denied private match');
 a.on('dialog',d=>d.accept());p.on('dialog',d=>d.accept());await a.getByRole('button',{name:'Vote to abandon match'}).click();await p.getByRole('button',{name:'Vote to abandon match'}).click();
 await a.getByRole('button',{name:'Invite original players to rematch'}).click();await a.waitForURL(/room=/);
 const rematch=a.url();await p.goto(rematch);await p.getByRole('button',{name:'Accept',exact:true}).click();await a.getByRole('button',{name:'Start Mahjong',exact:true}).waitFor();await a.screenshot({path:resolve(output,'rematch.png'),fullPage:true});
 await a.getByRole('button',{name:'Start Mahjong',exact:true}).click();await a.waitForURL(/match=/);assert.notEqual(new URL(a.url()).searchParams.get('room'),room);await a.locator('[data-mj-tabletop][data-bound=true]').waitFor();
 report.scenarios.push('unanimous abandonment and consented fresh rematch');
 assert.deepEqual(report.errors,[]);assert.equal(report.externalRequests,0);report.status='PASS';console.log('MJ7 BROWSER PASS scenarios='+report.scenarios.length);
}finally{await writeFile(resolve(output,'BROWSER.json'),JSON.stringify(report,null,2)+'\n');await b.close();}
