import assert from 'node:assert/strict';
import {chromium,firefox,webkit} from 'playwright';
import {createServer} from 'node:http';
import {readFile,writeFile,mkdir,mkdtemp,cp,rm,readdir} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {tmpdir} from 'node:os';
import {createHash} from 'node:crypto';
import {manifest} from './potopoly-art-publish.mjs';
const root=resolve(import.meta.dirname,'..'),out=await mkdtemp(resolve(tmpdir(),'pt14-pub-')),evidence=process.env.PT14_EVIDENCE;
assert.ok(evidence);
// Retain prior artwork qualification; stage exactly the unchanged runtime allowlist.
await mkdir(resolve(out,'core'),{recursive:true});
for(const p of (await readdir(resolve(root,'core'))).filter(p=>p.startsWith('potopoly-')))await cp(resolve(root,'core',p),resolve(out,'core',p));
for(const [dir,source] of [['games/potopoly','potopoly-table.html'],['games/potopoly/table','potopoly-table.html']]){await mkdir(resolve(out,dir),{recursive:true});await cp(resolve(root,'core',source),resolve(out,dir,'index.html'));}
await cp(resolve(root,'_headers'),resolve(out,'_headers'));
for(const [name,x] of Object.entries(manifest.assets).filter(([,x])=>x.runtime)){const f=resolve(out,manifest.root,name);await mkdir(resolve(f,'..'),{recursive:true});await cp(resolve(root,manifest.root,name),f);}
const headers=Object.fromEntries((await readFile(resolve(out,'_headers'),'utf8')).split('\n\n')[0].split('\n').slice(1).filter(l=>l.trim()).map(l=>{const i=l.indexOf(':');return [l.slice(0,i).trim(),l.slice(i+1).trim()];}));
const mime={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json'};
const server=createServer(async(req,res)=>{try{let p=new URL(req.url,'http://localhost').pathname;if(p==='/favicon.ico'){res.writeHead(204);res.end();return;}if(p.endsWith('/'))p+='index.html';const f=resolve(out,'.'+p);if(!f.startsWith(out+sep))throw Error('path');const bytes=await readFile(f);res.writeHead(200,{...headers,'Content-Type':mime[extname(f)]||'application/octet-stream'});res.end(bytes);}catch{if(!res.headersSent)res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;
const results=[];
async function setup(browser,width,height,reducedMotion='no-preference'){
 const page=await browser.newPage({viewport:{width,height},reducedMotion}),errors=[],missing=[],external=[];
 page.on('pageerror',e=>errors.push(e.message));page.on('console',m=>{if(m.type()==='error')errors.push(m.text());});page.on('request',r=>{if(!r.url().startsWith(origin+'/'))external.push(r.url());});page.on('requestfailed',r=>missing.push(r.url()));page.on('response',r=>{if(r.status()>=400)missing.push(r.url());});
 await page.addInitScript(()=>{let seq=[197,0,1,123],seed=279;const real=crypto.getRandomValues.bind(crypto);crypto.getRandomValues=a=>{if(a instanceof Uint32Array&&a.length===1){if(seq.length)a[0]=seq.shift();else{seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;a[0]=seed>>>0;}return a;}return real(a);};});
 page.on('dialog',d=>d.accept());
 await page.goto(origin+(width===1440?'/games/potopoly/':'/games/potopoly/table/'));
 await page.waitForFunction(()=>!document.querySelector('#pt-start').disabled,null,{timeout:30000});
 return {page,errors,missing,external};
}
const action=(p,k)=>p.locator('#pt-actions button[data-kind="'+k+'"]');
async function layout(p){
 const x=await p.evaluate(()=>{const v=document.querySelector('.pt-board-viewport'),b=v.querySelector('.pt-board'),r=b.getBoundingClientRect(),q=v.getBoundingClientRect();return {page:document.documentElement.scrollWidth,window:innerWidth,board:r.width,boardHeight:r.height,viewport:q.width,viewportHeight:q.height,scrollWidth:v.scrollWidth,clientWidth:v.clientWidth};});
 assert.ok(x.page<=x.window+2,JSON.stringify(x));assert.ok(Math.abs(x.board-x.boardHeight)<2,JSON.stringify(x));assert.ok(x.board<=x.viewport+2,JSON.stringify(x));return x;
}
async function zoom(p){
 const z=p.locator('#pt-board-zoom');await z.focus();await z.press('End');await z.press('Enter').catch(()=>{});
 if(await z.inputValue()!=='2')await z.selectOption('2'); // native select keyboard semantics vary by engine
 const view=p.locator('.pt-board-viewport');assert.ok(await view.evaluate(v=>v.scrollWidth>v.clientWidth*1.8));
 await view.focus();await view.press('ArrowRight');await view.evaluate(v=>{v.scrollLeft=v.clientWidth;v.scrollTop=v.clientHeight/2;});assert.ok(await view.evaluate(v=>v.scrollLeft>0));assert.ok(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2));
 await z.selectOption('1');await layout(p);
}
async function workerSmoke(p){
 const result=await p.evaluate(async()=>{
  const {createWorkerPolicy}=await import('/core/potopoly-worker-client.js'),{newEnvelope,createLocalSession}=await import('/core/potopoly-local.js'),{createPotopolyPolicy}=await import('/core/potopoly-bot.js');
  const seats=[{name:'A',token:0,level:'Hard'},{name:'B',token:1,level:'Medium'}],e=newEnvelope({mode:'Quick Hit',seats},{seed:1234,matchId:'pt14-compat-worker'}),rollDice=()=>[1,2],storage={setItem(){}};
  const session=createLocalSession(e,{rollDice,storage}),sync=createLocalSession(e,{rollDice,storage}),client=createWorkerPolicy(window);
  let count=0;try{for(;count<40&&!session.value.result;count++){const ob=session.computerObservation(),intent=await client.decide(ob.view,ob.level),a=session.computerFromIntent(ob,intent),b=sync.computer();if(JSON.stringify(a.command)!==JSON.stringify(b.command)||JSON.stringify(a.state)!==JSON.stringify(b.state))throw Error('WORKER_PARITY '+count);if(a.reveal){session.acknowledge();sync.acknowledge();}}return count;}finally{client.close();}
 });assert.ok(result>=20);return result;
}
async function verifyAssets(c){assert.deepEqual(c.errors,[]);assert.deepEqual(c.missing,[]);assert.deepEqual(c.external,[]);}
async function humanScenario(browser,width,height,reduced,engine){
 const c=await setup(browser,width,height,reduced),p=c.page;
 try{
  await p.locator('#pt-count').selectOption('2');await p.getByLabel('Player 2 controller').selectOption('Human');await p.locator('#pt-speed').selectOption('step');await p.locator('#pt-start').click();
  await p.locator('#pt-render-quality').selectOption(width===320?'low':'full');
  const fit=await layout(p);await zoom(p);const decisions=await workerSmoke(p);
  const canvas=p.locator('#pt-token-canvas'),cash=p.locator('#pt-cash-canvas');
  assert.equal(await canvas.getAttribute('width'),width===320?'627':'1254');
  assert.ok(Number(await canvas.getAttribute('data-texture-pixels'))<=18*128*128);
  assert.ok(Number(await cash.getAttribute('data-texture-pixels'))<=6*128*128);
  const roll=action(p,'roll');await roll.focus();await roll.press('Space');
  let fps=null,baseline=null;
  if(width===1440&&engine==='chromium'){
   const frames=await p.evaluate(async()=>{const canvas=document.querySelector('#pt-dice-canvas'),times=[];let start=performance.now();while(canvas.dataset.rolling!=='true'&&performance.now()-start<1000)await new Promise(requestAnimationFrame);while(canvas.dataset.rolling==='true'&&performance.now()-start<3500){times.push(await new Promise(requestAnimationFrame));}return times;});
   assert.ok(frames.length>=12,JSON.stringify(frames));fps=1000*(frames.length-1)/(frames.at(-1)-frames[0]);
   const idle=await p.evaluate(async()=>{const a=[];for(let i=0;i<30;i++)a.push(await new Promise(requestAnimationFrame));return a;});
   baseline=1000*(idle.length-1)/(idle.at(-1)-idle[0]);
   assert.ok(fps>=Math.min(45,baseline*.72),'dice frame rate '+fps+' baseline '+baseline);
  }
  await p.waitForFunction(()=>document.querySelector('#pt-dice-canvas').dataset.faces==='1,2'&&document.querySelector('#pt-dice-canvas').dataset.rolling==='false');
  await action(p,'buy').waitFor();await p.waitForFunction(()=>!document.querySelector('#pt-actions button[data-kind=buy]').disabled);
  if(width===320)assert.equal(await cash.getAttribute('width'),'320');
  await verifyAssets(c);results.push({engine,width,height,reduced,fit,fps,baseline,worker:true,decisions,zeroMissing:true});
 }finally{await p.close();}
}
try{
 const b=await chromium.launch();try{const c=await setup(b,390,844,'reduce');try{const decisions=await workerSmoke(c.page);await verifyAssets(c);results.push({engine:'chromium',workerOnly:true,decisions});}finally{await c.page.close();}}finally{await b.close();}
 for(const [name,type] of [['firefox',firefox],['webkit',webkit]]){const b=await type.launch();try{await humanScenario(b,390,844,'reduce',name);}finally{await b.close();}}
 await writeFile(resolve(evidence,'COMPATIBILITY.json'),JSON.stringify(results,null,2)+'\n');console.log(JSON.stringify({status:'PASS',results},null,2));
}finally{await new Promise(r=>server.close(r));await rm(out,{recursive:true,force:true});}
