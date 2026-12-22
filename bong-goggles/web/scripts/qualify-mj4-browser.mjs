import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {gunzipSync} from 'node:zlib';
const root=resolve(import.meta.dirname,'..'),dist=resolve(root,'dist'),repo=resolve(root,'../..'),out=resolve(repo,'qualification/mj4');
await mkdir(out,{recursive:true});
const traces=JSON.parse(gunzipSync(await readFile(resolve(repo,'qualification/mj3-8/match-traces.json.gz'))));
const fixture=traces.find(t=>t.name==='capped-self-draw');
const key='bonggoggles.mahjong.local.v1',journal={schema:1,ruleset:'d93a159a74e08ced2f2595b3838f1f449df022a3',dealer:fixture.dealer,walls:[fixture.walls[0]],ops:[]};
const mime={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json','.webp':'image/webp','.svg':'image/svg+xml','.ico':'image/x-icon'};
const server=createServer(async(req,res)=>{try{
 const path=decodeURIComponent(new URL(req.url,'http://localhost').pathname);
 if(path==='/runtime-config.json'){res.writeHead(503);res.end();return;}
 let p=resolve(dist,'.'+path);if(p!==dist&&!p.startsWith(dist+sep))throw Error('path');
 if(!extname(p))p=resolve(dist,'index.html');const data=await readFile(p);res.writeHead(200,{'Content-Type':mime[extname(p)]||'application/octet-stream'});res.end(data);
 }catch{res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;
let browser;const report={status:'FAIL',scenarios:[],externalRequests:0,configRequests:0,errors:[]};
function fail(s){report.errors.push(s);console.error(s);}
async function open(width,height){
 const context=await browser.newContext({viewport:{width,height},reducedMotion:'reduce'});
 await context.addInitScript(({key,journal,origin})=>{if(location.origin!==origin)return;try{if(!localStorage.getItem(key))localStorage.setItem(key,JSON.stringify(journal));}catch{}window.print=()=>document.documentElement.setAttribute('data-mj-print-invoked','true');},{key,journal,origin});
 const page=await context.newPage();
 page.on('pageerror',e=>fail(e.message));page.on('console',m=>{if(m.type()==='error'&&/Content Security Policy|Refused to|Failed to load resource/i.test(m.text()))fail(m.text());});
 page.on('response',r=>{if(r.status()>=400)fail('HTTP '+r.status()+' '+r.url());});
 await page.route('**/*',async route=>{const url=route.request().url();if(!url.startsWith(origin+'/')){report.externalRequests++;return route.abort();}if(url===origin+'/runtime-config.json')report.configRequests++;return route.continue();});
 await page.goto(origin+'/games/mahjong/play');await page.locator('[data-mj-tabletop][data-bound="true"]').waitFor();
 return {page,context};
}
async function reveal(p){const b=p.locator('[data-mj-reveal]');await b.waitFor();assert.equal(await p.locator('[data-mj-tile]').count(),0);await b.click();await p.locator('[data-mj-tile]').first().waitFor();}
async function status(p,pattern){await p.locator('[data-mj-status]').filter({hasText:pattern}).waitFor();}
try{
 browser=await chromium.launch({headless:true});
 const {page:p,context:c}=await open(1440,900);
 await status(p,/Pass to Player 1/);assert.equal(await p.locator('[data-mj-seat]').count(),4);assert.equal(await p.locator('[data-mj-wall]').count(),4);
 await reveal(p);assert.equal(await p.locator('[data-mj-tile]').count(),14);assert.ok(await p.locator('[data-mj-action="discard"]').isDisabled());
 await p.locator('[data-mj-tile^="circle-1#"]').first().click();await p.locator('[data-mj-action="discard"]').click();await status(p,/Pass to Player 2/);
 for(let seat=2;seat<=4;seat++){await status(p,new RegExp('Pass to Player '+seat));await reveal(p);await p.locator('[data-mj-action="pass"]').click();}
 await status(p,/Pass to Player 2/);await reveal(p);await p.locator('[data-mj-action="draw"]').click();await p.locator('.mj-drawn').waitFor();assert.equal(await p.locator('[data-mj-tile]').count(),14);
 await p.screenshot({path:resolve(out,'local-draw.png'),fullPage:true});
 await p.locator('[data-mj-action="mahjong"]').click();await p.locator('.mj-local-panel').filter({hasText:'13 faan'}).waitFor();assert.match(await p.locator('.mj-local-panel').innerText(),/5760|5,760/);assert.equal(await p.locator('[data-mj-action]:not([disabled])').count(),0);
 await p.screenshot({path:resolve(out,'local-result.png'),fullPage:true});
 await p.reload();await p.locator('.mj-local-panel').filter({hasText:'Local match recovered'}).waitFor();assert.match(await p.locator('.mj-local-panel').innerText(),/13 faan/);
 await p.locator('[data-mj-next]').click();await p.locator('.mj-local-panel').filter({hasText:'Hand 2'}).waitFor();
 await p.locator('[data-mj-restart]').click();await p.locator('[data-mj-confirm-restart]').click();await p.locator('.mj-local-panel').filter({hasText:'Hand 1'}).waitFor();
 await p.locator('[data-mj-dialog-open="rules"]').click();await p.locator('dialog[open] [data-mj-rulebook]').waitFor();await p.locator('dialog[open] [data-mj-print]').click();await p.locator('html[data-mj-print-invoked="true"]').waitFor();
 await p.goto(origin+'/games/mahjong/rules');await p.locator('[data-mj-rulebook]').waitFor();assert.match(await p.locator('[data-mj-rulebook]').innerText(),/Green Goddess/);assert.match(await p.locator('[data-mj-rulebook]').innerText(),/Thirteen Orphans/);await p.locator('[data-mj-print]').click();await p.locator('html[data-mj-print-invoked="true"]').waitFor();await c.close();
 report.scenarios.push('actual four-seat handoff, discard, claims, draw, self-draw win, score ledger, reload recovery, next hand, restart, illustrated dialog and printable route');
 const {page:m,context:mc}=await open(390,844);await reveal(m);await m.locator('[data-mj-tile]').first().click();await m.locator('[data-mj-action="discard"]').click();await status(m,/Pass to Player 2/);await mc.close();report.scenarios.push('mobile local route and manual claim handoff');
 assert.equal(report.configRequests,0);assert.equal(report.externalRequests,0);assert.deepEqual(report.errors,[]);report.status='PASS';
}finally{await writeFile(resolve(out,'BROWSER.json'),JSON.stringify(report,null,2)+'\n');await browser?.close();await new Promise(r=>server.close(r));}
