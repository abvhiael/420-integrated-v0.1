import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
const root=resolve(import.meta.dirname,'..');
// The production build copies _headers and core/ verbatim and maps both tabletop aliases.
const publicationHeaders=await readFile(resolve(root,'_headers'),'utf8');
const build=await readFile(resolve(root,'scripts/build.mjs'),'utf8');
assert.ok(build.includes("'core','_headers'")&&build.includes("['games/potopoly','games/potopoly/table']")&&build.includes("await cp(resolve(root,'core/potopoly-table.html'),resolve(out,dir,'index.html'));"),'publication route/header copy contract');
const globalHeaders=Object.fromEntries(publicationHeaders.split('\n\n')[0].split('\n').slice(1).filter(l=>l.trim()).map(l=>{const i=l.indexOf(':');return [l.slice(0,i).trim(),l.slice(i+1).trim()];}));
const publicationCsp=globalHeaders['Content-Security-Policy'];
assert.ok(publicationCsp.includes("connect-src 'self' https:")&&publicationCsp.includes("script-src 'self'")&&publicationCsp.includes("object-src 'none'")&&publicationCsp.includes("frame-ancestors 'none'"));
const mime={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json'};
const server=createServer(async(req,res)=>{try{let p=new URL(req.url,'http://localhost').pathname;if(['/games/potopoly/','/games/potopoly/table/'].includes(p))p='/core/potopoly-table.html';const f=resolve(root,'.'+p);if(!f.startsWith(root+sep))throw Error('path');if(p==='/favicon.ico'){res.writeHead(204);res.end();return;}const data=await readFile(f);res.writeHead(200,{...globalHeaders,'Content-Type':mime[extname(f)]||'application/octet-stream'});res.end(data);}catch{res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;let browser;const results=[];
try{browser=await chromium.launch();for(const [width,height,motion] of [[1440,900,'no-preference'],[768,1024,'no-preference'],[390,844,'no-preference'],[320,640,'reduce']]){
 const page=await browser.newPage({viewport:{width,height},reducedMotion:motion}),errors=[],outside=[];page.on('pageerror',e=>errors.push(e.message));page.on('console',m=>{if(m.type()==='error')errors.push(m.text());});page.on('request',r=>{if(!r.url().startsWith(origin))outside.push(r.url());});
 // Controlled test randomness; the actual UI and trusted random callback are exercised.
 await page.addInitScript(()=>{let seq=[197,0,1,123,0,0,123,0,1,123],seed=279;const real=crypto.getRandomValues.bind(crypto);crypto.getRandomValues=a=>{if(a instanceof Uint32Array&&a.length===1){if(seq.length)a[0]=seq.shift();else{seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;a[0]=seed>>>0;}return a;}return real(a);};});
 const route=width===1440?'/games/potopoly/':'/games/potopoly/table/';const response=await page.goto(origin+route);assert.equal(response.headers()['content-security-policy'],publicationCsp);
 const start=page.locator('#pt-start');await start.waitFor();await page.waitForFunction(()=>!document.querySelector('#pt-start').disabled,null,{timeout:20000});
 await page.locator('#pt-count').selectOption('2');await page.getByLabel('Player 2 controller').selectOption('Human');await page.locator('#pt-motion').selectOption('reduce');await page.locator('#pt-speed').selectOption('step');assert.equal(await page.getByLabel('Player 1 token').locator('option').count(),16);
 await start.click();const action=kind=>page.locator('#pt-actions button[data-kind="'+kind+'"]');await action('roll').click();await action('buy').waitFor();await action('buy').click();await action('end').waitFor();assert.equal(await page.locator('#pt-token-canvas').getAttribute('data-positions'),'3,0');assert.equal(await page.locator('#pt-dice-canvas').getAttribute('data-faces'),'1,2');
 await page.locator('#pt-back').click();await page.reload();await page.waitForFunction(()=>!document.querySelector('#pt-resume').disabled,null,{timeout:20000});await page.locator('#pt-resume').click();await action('end').waitFor();assert.equal(await page.locator('#pt-token-canvas').getAttribute('data-positions'),'3,0');assert.match(await page.locator('#pt-players').textContent(),/1,220/);assert.equal(await page.locator('#pt-cash-canvas').getAttribute('data-animations'),'0');
 await action('end').click();await action('roll').waitFor();await page.locator('#pt-take').selectOption('3');await page.locator('#pt-give-cash').fill('350');await page.locator('#pt-offer').click();await action('accept-trade').waitFor();await action('accept-trade').click();await action('roll').waitFor();assert.match(await page.locator('#pt-token-canvas').getAttribute('data-properties'),/"space":3,"owner":1/);
 // Resume, mode/settings, actual artwork and local navigation are tested on every viewport.
 assert.equal(await page.locator('#pt-game').isVisible(),true);assert.equal(await page.locator('#pt-token-canvas').evaluate(e=>getComputedStyle(e).pointerEvents),'none');assert.ok(await page.locator('#pt-deed').evaluate(e=>e.complete&&e.naturalWidth>0));assert.equal(await page.locator('#pt-board-seats li').count(),2);
 assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2),true);
 await page.locator('#pt-back').click();page.on('dialog',d=>d.accept());let complete=null;
 if(width===1440||width===390){
  const mode=width===1440?'Classic':'Quick Hit';await page.locator('#pt-mode').selectOption(mode);await page.getByLabel('Player 1 controller').selectOption('Easy');await page.getByLabel('Player 2 controller').selectOption('Medium');await page.locator('#pt-speed').selectOption('fast');await start.click();
  await page.locator('#pt-victory[open]').waitFor({timeout:150000});complete=await page.evaluate(()=>{const e=JSON.parse(localStorage.getItem('bonggoggles.potopoly.local.v1'));return {mode:e.mode,commands:e.state.seq,rounds:e.rounds,result:e.result,stats:e.stats};});assert.equal(complete.mode,mode);assert.ok(complete.result.winners.length);assert.equal(complete.stats.completed,1);if(mode==='Classic')assert.equal(complete.result.reason,'last-solvent');if(complete.result.reason==='round-limit')assert.equal(complete.rounds,20);await page.locator('#pt-victory-close').click();await page.reload();await page.waitForFunction(()=>!document.querySelector('#pt-resume').disabled,null,{timeout:20000});await page.locator('#pt-resume').click();await page.locator('#pt-victory[open]').waitFor();assert.match(await page.locator('#pt-stats').textContent(),/1 completed/);
 }
 assert.deepEqual(errors,[]);assert.deepEqual(outside,[]);results.push({width,height,motion,humanPurchase:true,humanTrade:true,resume:true,complete,errors:0,externalRequests:0});await page.close();
 }const result={status:'PASS',results};console.log(JSON.stringify(result));if(process.env.PT10_EVIDENCE)await writeFile(resolve(process.env.PT10_EVIDENCE,'BROWSER.json'),JSON.stringify(result,null,2)+'\n');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
