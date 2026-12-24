import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
const root=resolve(import.meta.dirname,'..'),dist=resolve(root,'dist'),out=resolve(root,'../../qualification/sp5-current');
await mkdir(out,{recursive:true});
const mime={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json'};
const unexpected=[],requests=[],results=[];
const server=createServer(async(req,res)=>{try{
 const path=decodeURIComponent(new URL(req.url,'http://localhost').pathname);requests.push(path);
 if(path==='/favicon.ico'){res.writeHead(204);res.end();return;}
 if(req.method!=='GET'||!(/^\/core\/spades-[a-z0-9.-]+$/.test(path)||path==='/core/spades.css'||path.startsWith('/assets/games/spades/')||path==='/games/spades/play/'||path==='/games/spades/play/sw.js'||/^\/games\/spades\/play\/ai\/spades-[a-z-]+\.js$/.test(path))){unexpected.push(path);res.writeHead(403);res.end();return;}
 const p=path==='/games/spades/play/'?resolve(dist,'games/spades/play/index.html'):resolve(dist,'.'+path);if(!p.startsWith(dist+sep))throw Error('invalid path');
 const body=await readFile(p);res.writeHead(200,{'Content-Type':mime[extname(p)]||'application/octet-stream','Cache-Control':'no-store','Content-Security-Policy':"default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; worker-src 'self'; object-src 'none'; base-uri 'self'"});res.end(body);
}catch{res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;
let browser,page,context;
const board='[data-sp-tabletop][data-bound=true]',host='[data-sp-local-host]',dialog='[data-sp-dialog]',save='bonggoggles.spades.local.v1',prefs='bonggoggles.spades.preferences.v1';
const btn=(p,a)=>p.locator('[data-sp-action="'+a+'"]');
const raw=p=>p.evaluate(k=>localStorage.getItem(k),save);
const waitHuman=async p=>p.waitForFunction(b=>{const e=document.querySelector(b);return e&&(e.dataset.spTurn==='0'||['hand-complete','match-complete'].includes(e.dataset.spPhase));},board,{timeout:30000});
const fit=async p=>assert.equal(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true);
const readState=p=>p.evaluate(async k=>(await import('/core/spades-local.js')).restoreSpadesLocal(localStorage.getItem(k)).match.project(0),save);
async function doBid(p){await btn(p,'bid').click();await p.locator('[data-sp-bid="3"]').click();await btn(p,'confirm-bid').click();await waitHuman(p);}
async function doPlay(p){const legal=p.locator('[data-sp-card].sp-legal');assert.ok(await legal.count());await legal.first().click();await btn(p,'play').click();await waitHuman(p);}
try{
 browser=await chromium.launch();
 for(const [level,width,height,seed] of [['easy',1440,900,0x5151],['medium',320,640,0x6161],['hard',390,844,0x7171]]){
  context=await browser.newContext({viewport:{width,height},hasTouch:width<=600,reducedMotion:'reduce',serviceWorkers:'allow'});
  await context.addInitScript(({seed,prefs})=>{
   let x=Number(sessionStorage.getItem('sp5-entropy'))||seed;
   Object.defineProperty(crypto,'getRandomValues',{value(array){for(let i=0;i<array.length;i++){x^=x<<13;x^=x>>>17;x^=x<<5;x>>>=0;array[i]=x;}sessionStorage.setItem('sp5-entropy',String(x));return array;}});
   if(!localStorage.getItem(prefs))localStorage.setItem(prefs,JSON.stringify({avatar:'player-default',sort:'suit',manual:null,reduced:true,difficulty:'medium'}));
   window.sp5Requests=[];window.sp5Responses=[];window.sp5WorkerErrors=[];window.sp5Heartbeat=0;setInterval(()=>window.sp5Heartbeat++,16);
   const Native=window.Worker;
   window.Worker=class extends Native{
    constructor(url,options){if(!String(url).includes('/games/spades/play/ai/'))throw Error('Worker must use scoped offline module graph');super(url,options);this.addEventListener('error',e=>window.sp5WorkerErrors.push(e.message||'module load failed'));this.addEventListener('message',e=>{if(e.data?.result)window.sp5Responses.push(e.data.result.diagnostics);});}
    postMessage(data,...args){const allowed=['bags','bids','broken','counts','current','firstSeat','hand','legal','phase','scores','seat','taken','tricks'];
     if(JSON.stringify(Object.keys(data.input).sort())!==JSON.stringify(allowed))throw Error('Worker boundary exposed non-whitelisted fields');
     window.sp5Requests.push({level:data.level,seat:data.input.seat,phase:data.input.phase,keys:Object.keys(data.input)});return super.postMessage(data,...args);}
   };
  },{seed,prefs});
  page=await context.newPage();const p=page,errors=[];p.on('pageerror',e=>errors.push(e.message));
  await p.goto(origin+'/games/spades/play/');await p.locator(board).waitFor();await waitHuman(p);await fit(p);
  await p.waitForFunction(()=>navigator.serviceWorker.controller&&document.querySelector('[data-sp-offline-status]')?.textContent.includes('Offline assets ready'),null,{timeout:90000});
  await context.setOffline(true);const staticCount=requests.length,before=await raw(p);
  await btn(p,'settings').click();await p.locator('[data-sp-difficulty]').selectOption(level);await p.locator(dialog).getByRole('button',{name:'Close',exact:true}).click();
  assert.equal(await raw(p),before,'difficulty must not change saved commands');
  assert.equal(await p.evaluate(k=>JSON.parse(localStorage.getItem(k)).difficulty,prefs),level);
  await p.reload({waitUntil:'domcontentloaded'});await p.locator(board).waitFor();await waitHuman(p);assert.equal(await raw(p),before);
  await btn(p,'settings').click();assert.equal(await p.locator('[data-sp-difficulty]').inputValue(),level);await p.locator(dialog).getByRole('button',{name:'Close',exact:true}).click();
  const heartbeat=await p.evaluate(()=>window.sp5Heartbeat);
  await doBid(p);
  const count=level==='hard'?13:3;
  for(let i=0;i<count&&await p.locator(board).getAttribute('data-sp-phase')==='playing';i++)await doPlay(p);
  const data=await p.evaluate(()=>({requests:window.sp5Requests,responses:window.sp5Responses,heartbeat:window.sp5Heartbeat,workerErrors:window.sp5WorkerErrors}));
  assert.deepEqual(data.workerErrors,[]);assert.ok(data.requests.length>=3);assert.ok(data.responses.length>=3);assert.ok(data.requests.every(r=>r.level===level&&r.seat!==0));assert.ok(data.responses.every(r=>r.level===level&&r.rolloutPlays<=4368&&r.worlds<=6));
  assert.ok(data.heartbeat>heartbeat,'browser event loop made no progress');
  if(level==='hard'){assert.ok(data.responses.some(r=>r.worlds>0&&r.rolloutPlays>0));assert.equal(await p.locator(board).getAttribute('data-sp-phase'),'hand-complete');await p.locator(dialog).waitFor();assert.equal((await readState(p)).lastReview.tricks.length,13);}
  assert.equal(await p.locator(host).getAttribute('data-sp-ai-level'),level);assert.equal(requests.length,staticCount,'offline play reached server');assert.deepEqual(errors,[]);await fit(p);
  const v=await readState(p);await p.screenshot({path:resolve(out,level+'-'+width+'x'+height+'.png')});
  results.push({level,width,height,phase:v.phase,version:v.version,workerRequests:data.requests.length,workerResponses:data.responses.length,maxWorlds:Math.max(...data.responses.map(r=>r.worlds)),maxRolloutPlays:Math.max(...data.responses.map(r=>r.rolloutPlays)),heartbeatTicks:data.heartbeat-heartbeat,status:'PASS'});
  await context.close();page=null;
 }
 assert.deepEqual(unexpected,[]);await writeFile(resolve(out,'browser-report.json'),JSON.stringify({commit:process.env.SP5_SHA,chromium:browser.version(),results,unexpectedBackendRequests:unexpected},null,2)+'\n');
}catch(e){const diagnostic=page&&!page.isClosed()?await page.evaluate(()=>({status:document.querySelector('[data-sp-save-status]')?.textContent,requests:window.sp5Requests,responses:window.sp5Responses,errors:window.sp5WorkerErrors})).catch(()=>null):null;await writeFile(resolve(out,'partial-browser-report.json'),JSON.stringify({results,unexpected,diagnostic,error:String(e),stack:e.stack},null,2));if(page&&!page.isClosed())await page.screenshot({path:resolve(out,'failure.png'),fullPage:true}).catch(()=>{});throw e;}finally{await browser?.close();await new Promise(r=>server.close(r));}
