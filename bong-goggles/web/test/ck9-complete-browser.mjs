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
 for(const [mode,seed] of [['easy',901],['medium',902],['hard',903],['local',904]]){
 const context=await browser.newContext({viewport:{width:1366,height:1000},reducedMotion:'reduce'});
 await context.addInitScript(seed=>{let n=seed;Math.random=()=>{n=(Math.imul(n,1664525)+1013904223)>>>0;return n/4294967296;};},seed);
 const page=await context.newPage(),errors=[],requests=[];
 page.on('pageerror',e=>errors.push(e.message));page.on('request',r=>{if(r.url().includes('/social-api/'))requests.push(r.url());});
 const boot=()=>page.evaluate(async()=>{
 const {renderCheckersFoundation}=await import('/core/checkers-ui.js');
 const {createCheckersRuntime}=await import('/core/checkers-runtime.js');
 const root=document.querySelector('#app');root.innerHTML=renderCheckersFoundation();
 window.runtime=createCheckersRuntime({enabled:false});window.runtime.bind(root);
 });
 await page.goto('http://127.0.0.1:'+server.address().port+'/games/checkers');await boot();
 const form=page.locator('[data-ck-setup]'),status=page.locator('[data-ck-practice-status]');
 await form.locator('[name=mode]').selectOption(mode==='local'?'local':'computer');
 if(mode!=='local')await form.locator('[name=difficulty]').selectOption(mode);
 await form.locator('[name=color]').selectOption('black');
 await page.getByRole('button',{name:'Start local game'}).click();
 const saved=()=>page.evaluate(()=>JSON.parse(localStorage.getItem('bg.checkers.practice.v1')).game);
 let steps=0,game=await saved();
 while(game.state.phase==='active'&&steps<2000){
  await status.getByText(/to move|wins|Draw/).waitFor({timeout:15000});
  game=await saved();if(game.state.phase==='finished')break;
  const before=game.state.revision;
  if(mode!=='local'&&game.state.turn==='red')continue;
  const a=await page.evaluate(async()=>{const {localActions}=await import('/core/checkers-local.js');const g=JSON.parse(localStorage.getItem('bg.checkers.practice.v1')).game;const a=localActions(g);return a[Math.floor(Math.random()*a.length)];});
  assert.ok(a);
  await page.locator('[data-ck-local-board] [data-ck-square="'+a.from+'"]').click();
  await page.locator('[data-ck-local-board] [data-ck-square="'+a.to+'"]').click();
  await page.waitForFunction(rev=>JSON.parse(localStorage.getItem('bg.checkers.practice.v1')).game.state.revision>rev,before);
  game=await saved();steps++;
  if(steps===1&&game.state.phase==='active'){
   await context.setOffline(true);
   await page.waitForFunction(()=>navigator.onLine===false);
   await page.screenshot({path:'ck9-'+mode+'-offline.png'});
   await context.setOffline(false);await page.waitForFunction(()=>navigator.onLine===true);
   game=await saved();
  }
  if(steps===2&&game.state.phase==='active'&&(mode==='local'||game.state.turn==='black')){
   const checkpoint=game;await page.reload();await boot();assert.deepEqual(await saved(),checkpoint);
  }
 }
 assert.equal(game.state.phase,'finished');assert.ok(['no-legal-moves','threefold','quiet-limit'].includes(game.reason));
 await status.getByText(/wins|Draw/).waitFor();assert.deepEqual(errors,[]);assert.deepEqual(requests,[]);
 await page.screenshot({path:'ck9-'+mode+'-terminal.png',fullPage:true});
 console.log(JSON.stringify({mode,seed,revision:game.state.revision,reason:game.reason,winner:game.state.winner}));
 await context.close();
 }
}finally{await browser?.close();await new Promise(r=>server.close(r));}
