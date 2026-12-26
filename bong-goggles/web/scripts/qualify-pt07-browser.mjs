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
 const canvas=page.locator('#pt-cash-canvas'),pay=page.locator('#pt-cash-pay'),collect=page.locator('#pt-cash-collect');
 await page.waitForFunction(()=>!document.querySelector('#pt-cash-pay').disabled,null,{timeout:15000});
 async function check(total,bills){assert.equal(await canvas.getAttribute('data-total'),String(total));assert.equal(await canvas.getAttribute('data-inventory'),bills.join(','));assert.equal(await canvas.getAttribute('data-notes'),String(bills.reduce((a,b)=>a+b,0)));assert.equal(await page.locator('#pt-cash-total').textContent(),'$'+total.toLocaleString('en-CA'));assert.deepEqual(await page.locator('#pt-cash-inventory span').evaluateAll(es=>es.map(e=>Number(e.dataset.count))),bills);assert.ok(Number(await canvas.getAttribute('data-stacks'))<=48);}
 await check(0,[0,0,0,0,0,0]);
 await pay.click();await check(150,[0,1,2,0,0,0]);await page.waitForFunction(()=>document.querySelector('#pt-cash-canvas').dataset.animating==='false',null,{timeout:3000});
 assert.equal(await canvas.getAttribute('data-animations'),motion==='reduce'?'0':'1');
 await pay.click();await check(300,[0,2,4,0,0,0]);await page.reload();await page.waitForFunction(()=>!document.querySelector('#pt-cash-pay').disabled,null,{timeout:15000});await check(300,[0,2,4,0,0,0]);assert.equal(await canvas.getAttribute('data-animations'),'0');
 await collect.click();await check(0,[0,0,0,0,0,0]);await page.waitForFunction(()=>document.querySelector('#pt-cash-canvas').dataset.animating==='false',null,{timeout:3000});assert.equal(await canvas.getAttribute('data-animations'),motion==='reduce'?'0':'1');
 // Seed a validated historical snapshot into the isolated preview session, then reload actual route.
 const large=await page.evaluate(async()=>{const {newGame,denominations,restoreGame}=await import('/core/potopoly-engine.js');const s=newGame(3,420,'cash-preview');for(let i=0;i<2000;i++){const amount=[150,149,1,36][i%4],seq=++s.seq,bills=denominations(amount);s.pot+=amount;s.potBills=s.potBills.map((n,j)=>n+bills[j]);s.ledger.push({id:s.matchId+':'+seq+':licensing:2',seq,origin:seq,actor:0,reason:'licensing',source:2,amount,due:150,writeOff:150-amount,balance:s.pot,bills,status:amount===150?'paid':'bankrupt'});}restoreGame(s);sessionStorage.setItem('potopoly-pt07-preview-v1',JSON.stringify(s));return {total:s.pot,bills:s.potBills};});
 await page.reload();await page.waitForFunction(()=>!document.querySelector('#pt-cash-pay').disabled,null,{timeout:15000});await check(large.total,large.bills);assert.equal(await canvas.getAttribute('data-animations'),'0');
 const pixelCount=await canvas.evaluate(c=>{const data=c.getContext('2d').getImageData(0,0,c.width,c.height).data;let n=0;for(let i=3;i<data.length;i+=4)if(data[i])n++;return n;});assert.ok(pixelCount>0);
 const box=await canvas.boundingBox(),board=await page.locator('#pt-board').boundingBox(),dice=await page.locator('#pt-dice-canvas').boundingBox();assert.ok(box.width>0&&box.height>0&&box.x>=board.x&&box.y>=board.y&&box.x+box.width<=board.x+board.width&&box.y+box.height<=board.y+board.height);assert.ok(dice.y+dice.height<=box.y,'dice/cash overlap');
 assert.equal(await canvas.evaluate(e=>getComputedStyle(e).pointerEvents),'none');assert.equal(await page.locator('#pt-actions button:disabled').count(),10);
 for(const rect of await page.locator('button,input,select').evaluateAll(es=>es.map(e=>{const r=e.getBoundingClientRect();return {x:r.x+scrollX,y:r.y+scrollY,width:r.width,height:r.height};}))){const b=await canvas.evaluate(e=>{const r=e.getBoundingClientRect();return {x:r.x+scrollX,y:r.y+scrollY,width:r.width,height:r.height};});assert.ok(b.x+b.width<=rect.x||rect.x+rect.width<=b.x||b.y+b.height<=rect.y||rect.y+rect.height<=b.y,'control overlap');}
 // PT-06 directly affected tabletop layout smoke: one roll, no full trajectory rerun.
 await page.locator('#pt-dice-demo').click();await page.waitForFunction(()=>document.querySelector('#pt-dice-canvas').dataset.rolling==='false'&&!!document.querySelector('#pt-dice-canvas').dataset.faces,null,{timeout:5000});
 await page.locator('#pt-cash-reset').click();await check(0,[0,0,0,0,0,0]);assert.deepEqual(errors,[]);results.push({width,height,motion,large,restoredWithoutReplay:true,pixelCount,controlOverlap:false,diceOverlap:false,errors:0});await page.close();
 }const result={status:'PASS',results};console.log(JSON.stringify(result));if(process.env.PT07_EVIDENCE)await writeFile(resolve(process.env.PT07_EVIDENCE,'BROWSER.json'),JSON.stringify(result,null,2)+'\n');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
