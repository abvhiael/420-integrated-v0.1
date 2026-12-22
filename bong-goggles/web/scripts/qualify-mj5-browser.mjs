import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {seededWall,RULESET_BLOB} from '../core/mahjong-wall.js';
import {computerSaveKey} from '../core/mahjong-computer-session.js';
const root=resolve(import.meta.dirname,'..'),dist=resolve(root,'dist'),out=resolve(root,'../../qualification/mj5');
await mkdir(out,{recursive:true});
const mime={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json','.webp':'image/webp','.svg':'image/svg+xml','.ico':'image/x-icon'};
const server=createServer(async(req,res)=>{try{const path=decodeURIComponent(new URL(req.url,'http://localhost').pathname);if(path==='/runtime-config.json'){res.writeHead(503);res.end();return;}let p=resolve(dist,'.'+path);if(p!==dist&&!p.startsWith(dist+sep))throw Error('path');if(!extname(p))p=resolve(dist,'index.html');res.writeHead(200,{'Content-Type':mime[extname(p)]||'application/octet-stream'});res.end(await readFile(p));}catch{if(!res.headersSent)res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;
let browser;const report={status:'FAIL',scenarios:[],externalRequests:0,configRequests:0,errors:[],workers:0};
function fail(s){report.errors.push(s);console.error(s);}
async function open(difficulty,broken=false){
 const ctx=await browser.newContext({viewport:{width:broken?390:1440,height:broken?844:900},reducedMotion:'reduce'});
 const journal={schema:1,ruleset:RULESET_BLOB,dealer:0,walls:[seededWall(91827)],ops:[]},key=computerSaveKey(difficulty);
 await ctx.addInitScript(({origin,key,journal,broken})=>{if(location.origin!==origin)return;if(!localStorage.getItem(key))localStorage.setItem(key,JSON.stringify(journal));if(broken)window.Worker=class{constructor(){document.documentElement.setAttribute('data-mj-worker-failed','true');throw Error('qualification worker constructor failure');}};},{origin,key,journal,broken});
 const p=await ctx.newPage();p.on('worker',()=>report.workers++);p.on('pageerror',e=>fail(e.message));p.on('console',m=>{if(m.type()==='error'&&/Content Security Policy|Refused to|Failed to load resource/i.test(m.text()))fail(m.text());});p.on('response',r=>{if(r.status()>=400)fail('HTTP '+r.status()+' '+r.url());});
 await p.route('**/*',async route=>{const url=route.request().url();if(!url.startsWith(origin+'/')){report.externalRequests++;return route.abort();}if(url===origin+'/runtime-config.json')report.configRequests++;return route.continue();});
 await p.goto(origin+'/games/mahjong/play?difficulty='+difficulty);await p.locator('[data-mj-tabletop][data-bound="true"]').waitFor();
 return {p,ctx};
}
async function humanAction(p){
 const status=p.locator('[data-mj-status]');await status.filter({hasText:/You —|Hand complete|Match complete/}).waitFor({timeout:30000});
 if(await p.locator('[data-mj-next]').count())return;
 const draw=p.locator('[data-mj-action="draw"]'),discard=p.locator('[data-mj-action="discard"]'),pass=p.locator('[data-mj-action="pass"]'),win=p.locator('[data-mj-action="mahjong"]');
 if(await win.isEnabled())await win.click();else if(await draw.isEnabled())await draw.click();else if(await pass.isEnabled())await pass.click();else{await p.locator('[data-mj-tile]').first().click();await discard.click();}
}
try{
 browser=await chromium.launch({headless:true});
 for(const d of ['easy','medium','hard']){
  const {p,ctx}=await open(d);const before=report.workers;
  await p.locator('[data-mj-mode]').filter({hasText:'human vs three computers'}).waitFor();assert.equal(await p.locator('[data-mj-seat]').count(),4);assert.equal(await p.locator('[data-mj-reveal]').count(),0);assert.match(await p.locator('.mj-local-panel').innerText(),new RegExp(d+' computer opponents'));
  await humanAction(p);await p.locator('[data-mj-computer-thinking]').waitFor({timeout:10000}).catch(()=>{});await p.locator('[data-mj-status]').filter({hasText:/You —|Hand complete|Match complete/}).waitFor({timeout:30000});assert.ok(report.workers>before,'actual module worker was not launched');
  await p.screenshot({path:resolve(out,d+'-game.png'),fullPage:true});
  await p.reload();await p.locator('.mj-local-panel').filter({hasText:'Local match recovered'}).waitFor();
  assert.equal(await p.locator('[data-mj-reveal]').count(),0);await ctx.close();report.scenarios.push(d+' actual human vs three computers, worker, recovery');
 }
 const {p,ctx}=await open('hard',true);await humanAction(p);await p.locator('html[data-mj-worker-failed="true"]').waitFor();await p.locator('[data-mj-status]').filter({hasText:/You —|Hand complete|Match complete/}).waitFor({timeout:30000});report.scenarios.push('mobile worker constructor failure and legal fallback');await p.screenshot({path:resolve(out,'worker-fallback.png'),fullPage:true});
 await p.goto(origin+'/games/mahjong/play?mode=human');await p.locator('[data-mj-reveal]').waitFor();assert.equal(await p.locator('[data-mj-tile]').count(),0);await ctx.close();report.scenarios.push('four-human mode preserved');
 assert.equal(report.externalRequests,0);assert.equal(report.configRequests,0);assert.deepEqual(report.errors,[]);report.status='PASS';
}finally{await writeFile(resolve(out,'BROWSER.json'),JSON.stringify(report,null,2)+'\n');await browser?.close();await new Promise(r=>server.close(r));}
