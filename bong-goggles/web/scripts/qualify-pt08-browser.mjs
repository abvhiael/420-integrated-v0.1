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
 const page=await browser.newPage({viewport:{width,height},reducedMotion:motion}),errors=[];page.on('pageerror',e=>errors.push(e.message));page.on('console',m=>{if(m.type()==='error')errors.push(m.text());});
 const response=await page.goto(origin+(width===1440?'/games/potopoly/':'/games/potopoly/table/'));assert.equal(response.headers()['content-security-policy'],publicationCsp);
 const canvas=page.locator('#pt-token-canvas');await page.waitForFunction(()=>!document.querySelector('#pt-board-demo').disabled,null,{timeout:20000});
 const action=async(kind,expected,trace)=>{await page.locator('#pt-board-kind').selectOption(kind);await page.locator('#pt-board-demo').click();await page.waitForFunction(()=>document.querySelector('#pt-token-canvas').dataset.moving==='false',null,{timeout:8000});assert.equal((await canvas.getAttribute('data-positions')).split(',')[0],String(expected));if(trace)assert.equal(await canvas.getAttribute('data-trace'),motion==='reduce'?'':trace);};
 await page.locator('#pt-count').selectOption('6');assert.equal(await canvas.getAttribute('data-positions'),'0,0,0,0,0,0');assert.equal(await page.locator('#pt-board-seats li').count(),6);
 const token=page.getByLabel('Player 1 token');assert.equal(await token.locator('option').count(),16);for(const i of [6,7,8,9,10,11,12,13,14,15,0])await token.selectOption(String(i));
 await action('move',3,'1,2,3');await action('wrap',1,'39,0,1');await action('lock',30,'8,9,10,30');assert.equal((await canvas.getAttribute('data-locked')).split(',')[0],'1');await action('release',32,'31,32');assert.equal((await canvas.getAttribute('data-locked')).split(',')[0],'0');
 await action('own',1);assert.match(await page.locator('#pt-property-info').textContent(),/P1/);await action('grow',1);assert.match(await page.locator('#pt-property-info').textContent(),/1 Grow Room/);await action('complex',1);assert.match(await page.locator('#pt-property-info').textContent(),/Cannabis Complex/);await action('mortgage',1);assert.match(await page.locator('#pt-property-info').textContent(),/Mortgaged/);await action('unmortgage',1);assert.doesNotMatch(await page.locator('#pt-property-info').textContent(),/Mortgaged/);
 assert.equal(await page.locator('#pt-property-select option').count(),29);assert.equal(await page.locator('#pt-board-seats li').count(),6);assert.equal(await page.locator('#pt-players img.pt-token').evaluateAll(es=>es.every(e=>e.complete&&e.naturalWidth>0)),true);assert.equal(await page.locator('#pt-board-seats li').evaluateAll(es=>new Set(es.map(e=>getComputedStyle(e).borderLeftColor)).size),6);assert.equal(await canvas.evaluate(e=>getComputedStyle(e).pointerEvents),'none');
 const pixels=await canvas.evaluate(e=>{const a=e.getContext('2d').getImageData(0,0,e.width,e.height).data;let n=0;for(let i=3;i<a.length;i+=4)if(a[i])n++;return n;});assert.ok(pixels>0);const clear=await canvas.evaluate(e=>{const c=e.getContext('2d');return [[627,627],[834,1166],[235,94],[87,369],[1165,351]].every(([x,y])=>c.getImageData(x,y,1,1).data[3]===0);});assert.equal(clear,true,'printed property centres must remain clear');
 assert.equal(await page.locator('#pt-actions button:disabled').count(),10);await page.waitForFunction(()=>!document.querySelector('#pt-cash-pay').disabled,null,{timeout:15000});await page.locator('#pt-cash-pay').click();assert.equal(await page.locator('#pt-cash-total').textContent(),'$150');
 await page.locator('#pt-dice-demo').click();await page.waitForFunction(()=>document.querySelector('#pt-dice-canvas').dataset.rolling==='false'&&!!document.querySelector('#pt-dice-canvas').dataset.faces,null,{timeout:5000});
 await page.locator('#pt-board-reset').click();assert.equal(await canvas.getAttribute('data-positions'),'0,0,0,0,0,0');assert.deepEqual(errors,[]);results.push({width,height,motion,tokenOptions:16,seats:6,properties:29,pixels,errors:0});await page.close();
 }const result={status:'PASS',results};console.log(JSON.stringify(result));if(process.env.PT08_EVIDENCE)await writeFile(resolve(process.env.PT08_EVIDENCE,'BROWSER.json'),JSON.stringify(result,null,2)+'\n');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
