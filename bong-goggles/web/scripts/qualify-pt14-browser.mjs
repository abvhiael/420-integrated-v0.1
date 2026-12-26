import assert from 'node:assert/strict';
import {chromium,firefox,webkit} from 'playwright';
import {createServer} from 'node:http';
import {readFile,writeFile,mkdir,mkdtemp,cp,rm,readdir} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {tmpdir} from 'node:os';
import {createHash} from 'node:crypto';
import {publishPotopolyArt} from './potopoly-art-publish.mjs';
const root=resolve(import.meta.dirname,'..'),out=await mkdtemp(resolve(tmpdir(),'pt14-pub-')),evidence=process.env.PT14_EVIDENCE;
assert.ok(evidence);
const build=await readFile(resolve(root,'scripts/build.mjs'),'utf8');
assert.ok(build.includes("'core','_headers'")&&build.includes('await publishPotopolyArt(root,out)')&&build.includes("['games/potopoly','games/potopoly/table']"));
const budget=await readFile(resolve(root,'scripts/qualify-web.mjs'),'utf8');
const modules=new Map([...budget.matchAll(/\['(core\/potopoly-[^']+|games\/potopoly\/[^']*)',(\d+)\*1024\]/g)].map(m=>[m[1],Number(m[2])*1024]));
const sha=b=>createHash('sha256').update(b).digest('hex');
const inventory=await publishPotopolyArt(root,out);
await mkdir(resolve(out,'core'),{recursive:true});
for(const p of (await readdir(resolve(root,'core'))).filter(p=>p.startsWith('potopoly-')))await cp(resolve(root,'core',p),resolve(out,'core',p));
for(const [dir,source] of [['games/potopoly','potopoly-table.html'],['games/potopoly/table','potopoly-table.html'],['games/potopoly/online','potopoly-online.html']]){await mkdir(resolve(out,dir),{recursive:true});await cp(resolve(root,'core',source),resolve(out,dir,'index.html'));}
await cp(resolve(root,'_headers'),resolve(out,'_headers'));
for(const x of inventory.filter(x=>x.runtime))assert.equal(sha(await readFile(resolve(out,'assets/games/potopoly',x.name))),x.sha256,x.name);
for(const [p,cap] of modules){const bytes=await readFile(resolve(out,p));assert.ok(bytes.length>0&&bytes.length<=cap,p);const source=p.startsWith('games/')?'core/'+(p.includes('/online/')?'potopoly-online.html':'potopoly-table.html'):p;assert.deepEqual(bytes,await readFile(resolve(root,source)),p);}
const publication={artwork:inventory.filter(x=>x.runtime).length,bytes:inventory.filter(x=>x.runtime).reduce((n,x)=>n+x.bytes,0),modules:modules.size};
await writeFile(resolve(evidence,'PUBLICATION.json'),JSON.stringify(publication,null,2)+'\n');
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
  const {createWorkerPolicy}=await import('/core/potopoly-worker-client.js'),{createPotopolyPolicy,publicBotView}=await import('/core/potopoly-bot.js'),{newGame}=await import('/core/potopoly-engine.js');
  const client=createWorkerPolicy(window);try{const view=publicBotView(newGame(2,123,'pt14-browser-worker'),0),expected=createPotopolyPolicy('Hard').decide(view),actual=await client.decide(view,'Hard');return {actual,expected};}finally{client.close();}
 });assert.deepEqual(result.actual,result.expected);
}
async function verifyAssets(c){assert.deepEqual(c.errors,[]);assert.deepEqual(c.missing,[]);assert.deepEqual(c.external,[]);}
async function humanScenario(browser,width,height,reduced,engine){
 const c=await setup(browser,width,height,reduced),p=c.page;
 try{
  await p.locator('#pt-count').selectOption('2');await p.getByLabel('Player 2 controller').selectOption('Human');await p.locator('#pt-speed').selectOption('step');await p.locator('#pt-start').click();
  await p.locator('#pt-render-quality').selectOption(width===320?'low':'full');
  const fit=await layout(p);await zoom(p);await workerSmoke(p);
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
  await verifyAssets(c);results.push({engine,width,height,reduced,fit,fps,baseline,worker:true,zeroMissing:true});
 }finally{await p.close();}
}
async function largeJackpot(browser){
 const c=await setup(browser,390,844,'reduce'),p=c.page;
 try{
  const expected=await p.evaluate(async()=>{const {newEnvelope,LOCAL_KEY}=await import('/core/potopoly-local.js'),{denominations,restoreGame}=await import('/core/potopoly-engine.js');const e=newEnvelope({mode:'Classic',seats:[{name:'A',token:0,level:null},{name:'B',token:1,level:null}]},{seed:420,matchId:'pt14-large-jackpot'}),s=e.state;
   for(let i=0;i<2000;i++){const amount=[150,149,1,36][i%4],seq=++s.seq,bills=denominations(amount);s.pot+=amount;s.potBills=s.potBills.map((n,j)=>n+bills[j]);s.ledger.push({id:s.matchId+':'+seq+':licensing:2',seq,origin:seq,actor:0,reason:'licensing',source:2,amount,due:150,writeOff:150-amount,balance:s.pot,bills,status:amount===150?'paid':'bankrupt'});}
   e.state=restoreGame(s);localStorage.setItem(LOCAL_KEY,JSON.stringify(e));return {total:s.pot,bills:s.potBills};});
  await p.reload();await p.waitForFunction(()=>!document.querySelector('#pt-resume').disabled,null,{timeout:30000});await p.locator('#pt-resume').click();
  const canvas=p.locator('#pt-cash-canvas');const measurements=[];
  for(const quality of ['full','low']){await p.locator('#pt-render-quality').selectOption(quality);const result=await canvas.evaluate(e=>({total:Number(e.dataset.total),bills:e.dataset.inventory.split(',').map(Number),stacks:Number(e.dataset.stacks),texturePixels:Number(e.dataset.texturePixels),width:e.width,height:e.height,animations:Number(e.dataset.animations)}));assert.equal(result.total,expected.total);assert.deepEqual(result.bills,expected.bills);assert.ok(result.stacks<=48&&result.texturePixels<=6*128*128);assert.equal(result.width,quality==='full'?640:320);assert.equal(result.animations,0);measurements.push({quality,...result});}
  await verifyAssets(c);await writeFile(resolve(evidence,'JACKPOT.json'),JSON.stringify(measurements,null,2)+'\n');
 }finally{await p.close();}
}
async function endurance(browser){
 const c=await setup(browser,390,844,'reduce'),p=c.page,cdp=await p.context().newCDPSession(p),samples=[];
 async function measure(){await cdp.send('HeapProfiler.collectGarbage');const heap=await cdp.send('Runtime.getHeapUsage'),dom=await cdp.send('Memory.getDOMCounters');return {heap:heap.usedSize,nodes:dom.nodes,listeners:dom.jsEventListeners,workers:p.workers().length};}
 try{
  await p.locator('#pt-count').selectOption('6');for(let i=1;i<=6;i++)await p.getByLabel('Player '+i+' controller').selectOption(i%2?'Hard':'Medium');
  await p.locator('#pt-mode').selectOption('Quick Hit');await p.locator('#pt-speed').selectOption('fast');
  for(let run=0;run<3;run++){
   await p.locator('#pt-start').click();await p.locator('#pt-render-quality').selectOption('low');
   await p.waitForFunction(()=>Number(document.querySelector('#pt-shell').dataset.seq)>=150||document.querySelector('#pt-shell').dataset.phase==='complete',null,{timeout:90000});
   assert.ok(p.workers().length<=1);
   const {seq,state,stacks}=await p.evaluate(()=>{const seq=Number(document.querySelector('#pt-shell').dataset.seq),state=JSON.parse(localStorage.getItem('bonggoggles.potopoly.local.v1')).state,stacks=Number(document.querySelector('#pt-cash-canvas').dataset.stacks);document.querySelector('#pt-back').click();return {seq,state,stacks};});
   assert.ok(seq>=100);assert.equal(state.seq,seq);assert.ok(stacks<=48);
   await p.waitForFunction(()=>!document.querySelector('#pt-setup').hidden);
   await p.waitForTimeout(150);const sample=await measure();assert.equal(sample.workers,0);samples.push({...sample,seq,ledger:state.ledger.length,stacks});
  }
  assert.ok(samples[2].heap-samples[0].heap<16*1024*1024,JSON.stringify(samples));
  assert.ok(samples[2].nodes-samples[0].nodes<150,JSON.stringify(samples));
  assert.ok(samples[2].listeners-samples[0].listeners<150,JSON.stringify(samples));
  await verifyAssets(c);await writeFile(resolve(evidence,'ENDURANCE.json'),JSON.stringify(samples,null,2)+'\n');
 }finally{await p.close();}
}
try{
 const b=await chromium.launch();try{for(const [w,h,m] of [[1440,900,'no-preference'],[768,1024,'no-preference'],[390,844,'no-preference'],[320,640,'reduce']])await humanScenario(b,w,h,m,'chromium');await largeJackpot(b);await endurance(b);}finally{await b.close();}
 // Narrow final compatibility smoke: same production files, one actual worker and roll per engine.
 for(const [name,type] of [['firefox',firefox],['webkit',webkit]]){const b=await type.launch();try{await humanScenario(b,390,844,'reduce',name);}finally{await b.close();}}
 await writeFile(resolve(evidence,'BROWSERS.json'),JSON.stringify(results,null,2)+'\n');console.log(JSON.stringify({status:'PASS',publication,browsers:results},null,2));
}finally{await new Promise(r=>server.close(r));await rm(out,{recursive:true,force:true});}
