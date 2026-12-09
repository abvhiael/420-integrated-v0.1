import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {chromium} from 'playwright';
const root=resolve(import.meta.dirname,'..','dist');
const server=createServer(async(req,res)=>{
 try{
 const p=new URL(req.url,'http://localhost').pathname;
 if(p==='/games/checkers'){res.writeHead(200,{'Content-Type':'text/html'});return res.end('<!doctype html><html lang="en"><meta name="viewport" content="width=device-width,initial-scale=1"><link rel="stylesheet" href="/checkers.css"><main id="app"></main></html>');}
 const f=resolve(root,'.'+p);if(!f.startsWith(root+sep))throw Error('path');
 const data=await readFile(f);res.writeHead(200,{'Content-Type':({'.js':'text/javascript','.css':'text/css','.webp':'image/webp','.png':'image/png'})[extname(f)]??'application/octet-stream'});res.end(data);
 }catch{res.writeHead(404);res.end();}
});
let browser;
try{
 await new Promise(r=>server.listen(0,'127.0.0.1',r));
 browser=await chromium.launch({headless:true,args:['--no-sandbox']});
 for(const width of [390,768,1366]){
 const page=await browser.newPage({viewport:{width,height:1000},hasTouch:width<500,reducedMotion:'reduce'});
 const errors=[],requests=[];page.on('pageerror',e=>errors.push(e.message));page.on('request',r=>{if(r.url().includes('/social-api/'))requests.push(r.url());});
 await page.goto('http://127.0.0.1:'+server.address().port+'/games/checkers');
 const boot=()=>page.evaluate(async()=>{
 const {renderCheckersFoundation}=await import('/core/checkers-ui.js');
 const {createCheckersRuntime}=await import('/core/checkers-runtime.js');
 const root=document.querySelector('#app');
 window.render=()=>{root.innerHTML=renderCheckersFoundation();window.runtime.bind(root);};
 window.runtime=createCheckersRuntime({enabled:false});window.render();
 });
 await boot();
 const form=page.locator('[data-ck-setup]'),status=page.locator('[data-ck-practice-status]');
 const square=i=>page.locator('[data-ck-local-board] [data-ck-square="'+i+'"]');
 const pieces=()=>page.locator('[data-ck-local-board] [data-ck-piece-square]').evaluateAll(nodes=>nodes.map(n=>n.getAttribute('data-ck-piece-square')+':'+n.getAttribute('data-piece')).sort());
 const click=async i=>{if(width<500)await square(i).tap();else await square(i).click();};
 const move=async(from,to)=>{await click(from);await click(to);};
 const confirm=async(label,accept=true)=>{page.once('dialog',d=>accept?d.accept():d.dismiss());await page.getByRole('button',{name:label,exact:true}).click();};
 await form.locator('[name=mode]').selectOption('local');
 assert.equal(await form.locator('[name=difficulty]').isDisabled(),true);
 await form.locator('[name=color]').selectOption('black');
 await page.getByRole('button',{name:'Start local game'}).click();
 await status.getByText('black to move',{exact:true}).waitFor();
 const initial=await pieces();assert.equal(initial.length,24);assert.equal(initial.filter(p=>/[BR]$/.test(p)).length,0);
 await move(17,24);await status.getByText('red to move',{exact:true}).waitFor();
 await move(40,33);await status.getByText('black to move',{exact:true}).waitFor();
 const played=await pieces();assert.notDeepEqual(played,initial);
 await page.reload();await boot();assert.deepEqual(await pieces(),played);
 await page.evaluate(()=>{window.runtime.destroy();});await boot();assert.deepEqual(await pieces(),played);
 await confirm('Restart game',false);assert.deepEqual(await pieces(),played);
 await page.evaluate(()=>window.render());assert.deepEqual(await pieces(),played);
 await confirm('Restart game');assert.deepEqual(await pieces(),initial);
 await page.locator('[data-ck-sound]').check();assert.equal(await page.locator('[data-ck-sound]').isChecked(),true);
 await move(17,24);await status.getByText('red to move',{exact:true}).waitFor();
 await page.locator('[data-ck-sound]').uncheck();assert.equal(await page.locator('[data-ck-sound]').isChecked(),false);
 await confirm('New game');
 await page.reload();await boot();assert.equal(await form.locator('[name=mode]').inputValue(),'local');assert.equal(await form.locator('[name=color]').inputValue(),'black');
 for(const difficulty of ['easy','medium','hard']){
 await form.locator('[name=mode]').selectOption('computer');
 await form.locator('[name=difficulty]').selectOption(difficulty);
 await form.locator('[name=color]').selectOption('red');
 await page.getByRole('button',{name:'Start local game'}).click();
 await page.reload();await boot();
 await status.getByText('red to move',{exact:true}).waitFor({timeout:15000});
 assert.notDeepEqual(await pieces(),initial);
 assert.match(await page.locator('[data-ck-local-players] [data-ck-color=black]').innerText(),new RegExp(difficulty,'i'));
 assert.equal(await page.locator('[data-ck-local-players] [data-ck-color=red] h3').innerText(),'You');
 await confirm('New game');
 }
 await form.locator('[name=mode]').selectOption('computer');await form.locator('[name=color]').selectOption('black');
 await page.getByRole('button',{name:'Start local game'}).click();
 await move(17,24);await status.getByText('black to move',{exact:true}).waitFor({timeout:15000});
 assert.notDeepEqual(await pieces(),initial);
 await confirm('Resign');await page.locator('[data-ck-reverse]').check();await page.getByRole('button',{name:'Rematch',exact:true}).click();await status.getByText('red to move',{exact:true}).waitFor({timeout:15000});assert.equal(await page.locator('[data-ck-local-players] [data-ck-color=red] h3').innerText(),'You');
 await confirm('New game');
 await form.locator('[name=color]').selectOption('random');await page.getByRole('button',{name:'Start local game'}).click();
 await status.getByText(/(black|red) to move/).waitFor({timeout:15000});
 assert.equal(await page.getByRole('heading',{name:'You',exact:true}).count(),1);
 assert.ok(await page.locator('[data-ck-local-board] .ck-board-svg').evaluate(n=>n.getBoundingClientRect().right<=innerWidth));
 assert.equal(await page.getByRole('button',{name:/submit move/i}).count(),0);
 assert.deepEqual(requests,[]);assert.deepEqual(errors,[]);
 await page.screenshot({path:'ck51-'+width+'.png',fullPage:true});await page.evaluate(()=>window.runtime.destroy());await page.close();
 }
 console.log('CK-5.1 Chromium: actual landing renderer and runtime, local hotseat, all difficulties, colour choice, random assignment, reset, re-render continuity, optional audio, no online requests; three viewports');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
