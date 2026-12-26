import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
const root=resolve(import.meta.dirname,'..');
const mime={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json'};
const server=createServer(async(req,res)=>{try{let p=new URL(req.url,'http://localhost').pathname;if(['/games/potopoly/','/games/potopoly/table/'].includes(p))p='/core/potopoly-table.html';const f=resolve(root,'.'+p);if(!f.startsWith(root+sep))throw Error('path');if(p==='/favicon.ico'){res.writeHead(204);res.end();return;}const data=await readFile(f);res.writeHead(200,{'Content-Type':mime[extname(f)]||'application/octet-stream'});res.end(data);}catch{res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;let browser;const results=[];
try{browser=await chromium.launch();for(const [width,height,motion] of [[1440,900,'no-preference'],[768,1024,'no-preference'],[390,844,'no-preference'],[320,640,'reduce']]){
 const page=await browser.newPage({viewport:{width,height},reducedMotion:motion}),errors=[];page.on('pageerror',e=>errors.push(e.message));page.on('console',m=>{if(m.type()==='error')errors.push(m.text());});
 await page.goto(origin+'/games/potopoly/table/');const canvas=page.locator('#pt-dice-canvas'),demo=page.locator('#pt-dice-demo');
 // Static preview markup is not a readiness signal: await actual module-generated controls.
 try{await page.waitForFunction(()=>document.querySelectorAll('#pt-actions button:disabled').length===10&&document.querySelectorAll('#pt-players .pt-player').length===4,null,{timeout:10000});}catch(e){throw Error('Potopoly initialization failed: '+JSON.stringify({errors,controls:await page.locator('#pt-actions button').count(),players:await page.locator('#pt-players .pt-player').count()}),{cause:e});}
 await page.evaluate(async()=>{await Promise.all([...document.querySelectorAll('#pt-shell img')].map(i=>i.decode()));});
 assert.equal(await page.locator('#pt-actions button:disabled').count(),10);
 const box=await canvas.boundingBox(),board=await page.locator('#pt-board').boundingBox();assert.ok(box.x>board.x&&box.y>board.y&&box.x+box.width<board.x+board.width&&box.y+box.height<board.y+board.height);
 assert.equal(await canvas.evaluate(e=>getComputedStyle(e).pointerEvents),'none');
 for(const rect of await page.locator('button,input,select').evaluateAll(es=>es.map(e=>{const r=e.getBoundingClientRect();return {x:r.x+scrollX,y:r.y+scrollY,width:r.width,height:r.height};}))){const b=await canvas.evaluate(e=>{const r=e.getBoundingClientRect();return {x:r.x+scrollX,y:r.y+scrollY,width:r.width,height:r.height};});assert.ok(b.x+b.width<=rect.x||rect.x+rect.width<=b.x||b.y+b.height<=rect.y||rect.y+rect.height<=b.y,'control overlap');}
 for(let i=0;i<3;i++){await demo.click();await page.waitForFunction(()=>document.querySelector('#pt-dice-canvas').dataset.rolling==='false'&&!!document.querySelector('#pt-dice-canvas').dataset.faces,null,{timeout:5000});const faces=(await canvas.getAttribute('data-faces')).split(',').map(Number);assert.ok(faces.every(v=>v>=1&&v<=6));assert.equal(await page.locator('#pt-dice-result').textContent(),'Dice: '+faces.join(' + ')+' = '+(faces[0]+faces[1]));}
 await demo.click();await demo.click();await page.waitForFunction(()=>document.querySelector('#pt-dice-canvas').dataset.rolling==='false',null,{timeout:5000});
 await page.locator('#pt-dice-sound').click();assert.equal(await page.locator('#pt-dice-sound').getAttribute('aria-pressed'),'true');await page.locator('#pt-dice-sound').click();assert.equal(await page.locator('#pt-dice-sound').getAttribute('aria-pressed'),'false');
 assert.deepEqual(errors,[]);assert.equal(await page.locator('#pt-actions button:disabled').count(),10);results.push({width,height,motion,rolls:5,controlsOverlap:false,errors:0});await page.close();
 }const result={status:'PASS',results};console.log(JSON.stringify(result));if(process.env.PT06_EVIDENCE)await writeFile(resolve(process.env.PT06_EVIDENCE,'BROWSER.json'),JSON.stringify(result,null,2)+'\n');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
